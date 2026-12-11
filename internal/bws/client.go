// Package bws contains the subprocess boundary to the official bws CLI.
package bws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Options supplies a machine token and a trusted cloud region.
type Options struct {
	AccessToken string
	Region      string
}

// Secret is the JSON shape returned by bws secret commands.
type Secret struct {
	Object         string `json:"object,omitempty" yaml:"object,omitempty"`
	ID             string `json:"id" yaml:"id"`
	OrganizationID string `json:"organizationId,omitempty" yaml:"organizationId,omitempty"`
	ProjectID      string `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Key            string `json:"key" yaml:"key"`
	Value          string `json:"value" yaml:"value"`
	Note           string `json:"note,omitempty" yaml:"note,omitempty"`
	CreationDate   string `json:"creationDate,omitempty" yaml:"creationDate,omitempty"`
	RevisionDate   string `json:"revisionDate,omitempty" yaml:"revisionDate,omitempty"`
}

// EditRequest contains only fields explicitly changed by the user.
type EditRequest struct {
	Key   *string
	Value *string
	Note  *string
}

// CommandError reports the exit status without retaining upstream output.
type CommandError struct {
	operation string
	Code      int
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("bws %s failed (exit status %d)", e.operation, e.Code)
}

// Client shells out to the official bws binary.
type Client struct {
	options Options
	trace   io.Writer
	command func(context.Context, string, ...string) *exec.Cmd
	timeout time.Duration
}

// NewClient constructs a client using the official bws binary on an absolute PATH entry.
// If trace is supplied, it receives only fixed operation names.
func NewClient(options Options, trace io.Writer) *Client {
	return &Client{
		options: options,
		trace:   trace,
		timeout: 30 * time.Second,
	}
}

func (c *Client) run(ctx context.Context, operation string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	binary := "bws"
	command := c.command
	if command == nil {
		var err error
		binary, err = findExecutable()
		if err != nil {
			return nil, err
		}
		command = exec.CommandContext
	}

	region := c.options.Region
	switch region {
	case "", "us":
		region = "com"
	case "eu":
		region = "eu"
	default:
		return nil, errors.New("unsupported Bitwarden region: expected us or eu")
	}

	dir, err := os.MkdirTemp("", "bwsenv-bws-*")
	if err != nil {
		return nil, errors.New("create temporary bws profile directory")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	profile := filepath.Join(dir, "config.toml")
	config := fmt.Sprintf(`[profiles.bwsenv]
server_api = "https://api.bitwarden.%s"
server_identity = "https://identity.bitwarden.%s"
state_opt_out = "true"
`, region, region)
	if err := os.WriteFile(profile, []byte(config), 0o600); err != nil {
		return nil, errors.New("write temporary bws profile")
	}

	if c.trace != nil {
		if _, err := fmt.Fprintf(c.trace, "[bws] %s\n", operation); err != nil {
			return nil, errors.New("write bws trace")
		}
	}
	fullArgs := append([]string{"--config-file", profile, "--profile", "bwsenv", "--output", "json", "--color", "no"}, args...)
	cmd := command(ctx, binary, fullArgs...)
	token := c.options.AccessToken
	if token == "" {
		token = os.Getenv("BWS_ACCESS_TOKEN")
	}
	cmd.Env = subprocessEnv(os.Environ(), token)
	cmd.Stderr = io.Discard
	cmd.WaitDelay = time.Second
	output, err := cmd.Output()
	if err == nil {
		return output, nil
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("bws %s: %w", operation, ctx.Err())
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return nil, &CommandError{operation: operation, Code: exitErr.ExitCode()}
	}
	return nil, fmt.Errorf("bws %s could not complete", operation)
}

func subprocessEnv(base []string, token string) []string {
	env := make([]string, 0, len(base)+1)
	for _, pair := range base {
		name, _, _ := strings.Cut(pair, "=")
		name = strings.ToUpper(name)
		if strings.HasPrefix(name, "BWS_") || name == "RUST_LOG" || strings.HasPrefix(name, "RUST_BACKTRACE") || name == "SSLKEYLOGFILE" ||
			name == "NODE_OPTIONS" || name == "BASH_ENV" || name == "ENV" || strings.HasPrefix(name, "LD_") || strings.HasPrefix(name, "DYLD_") {
			continue
		}
		env = append(env, pair)
	}
	if token != "" {
		env = append(env, "BWS_ACCESS_TOKEN="+token)
	}
	return env
}

// ErrProjectAccess indicates that the selected project is not visible to the machine account.
var ErrProjectAccess = errors.New("the machine account cannot access the selected Bitwarden project")

// ListSecrets returns every secret in one project.
func (c *Client) ListSecrets(ctx context.Context, projectID string) ([]Secret, error) {
	output, err := c.run(ctx, "secret list", "secret", "list", "--", projectID)
	if err != nil {
		return nil, err
	}
	var secrets []Secret
	if err := json.Unmarshal(output, &secrets); err != nil || secrets == nil {
		return nil, errors.New("invalid bws secret list response")
	}
	seen := make(map[string]bool, len(secrets))
	for _, secret := range secrets {
		id := strings.ToLower(secret.ID)
		if !projectUUID.MatchString(id) || seen[id] || !strings.EqualFold(secret.ProjectID, projectID) {
			return nil, errors.New("invalid or out-of-project record in bws secret list response")
		}
		seen[id] = true
	}

	// BWS can return [] with exit status zero for an inaccessible project.
	// Only accept an empty result after checking the project discovery response.
	if len(secrets) == 0 {
		projects, err := c.ListProjects(ctx)
		if err != nil {
			return nil, err
		}
		for _, project := range projects {
			if strings.EqualFold(project.ID, projectID) {
				return secrets, nil
			}
		}
		return nil, ErrProjectAccess
	}

	return secrets, nil
}

// CreateSecret creates one secret and returns the official response.
func (c *Client) CreateSecret(ctx context.Context, key, value, projectID, note string) (Secret, error) {
	if err := ValidateValue(value); err != nil {
		return Secret{}, err
	}
	args := []string{"secret", "create"}
	if err := ValidateValue(note); err != nil {
		return Secret{}, err
	}
	if note != "" {
		args = append(args, "--note="+note)
	}
	// The separator prevents values beginning with '-' from being parsed as flags.
	args = append(args, "--", key, value, projectID)
	output, err := c.run(ctx, "secret create", args...)
	if err != nil {
		return Secret{}, err
	}
	return decodeSecret(output, "create")
}

// EditSecret applies the explicitly supplied fields to one secret.
func (c *Client) EditSecret(ctx context.Context, id string, request EditRequest) (Secret, error) {
	args := []string{"secret", "edit"}
	if request.Key != nil {
		args = append(args, "--key="+*request.Key)
	}
	if request.Value != nil {
		if err := ValidateValue(*request.Value); err != nil {
			return Secret{}, err
		}
		args = append(args, "--value="+*request.Value)
	}
	if request.Note != nil {
		if err := ValidateValue(*request.Note); err != nil {
			return Secret{}, err
		}
		args = append(args, "--note="+*request.Note)
	}
	args = append(args, "--", id)
	output, err := c.run(ctx, "secret edit", args...)
	if err != nil {
		return Secret{}, err
	}
	return decodeSecret(output, "edit")
}

// DeleteSecrets deletes one or more secrets by UUID.
func (c *Client) DeleteSecrets(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return errors.New("no secret IDs specified")
	}
	args := append([]string{"secret", "delete", "--"}, ids...)
	_, err := c.run(ctx, "secret delete", args...)
	return err
}

func decodeSecret(output []byte, operation string) (Secret, error) {
	var secret Secret
	if err := json.Unmarshal(output, &secret); err != nil || secret.ID == "" {
		return Secret{}, fmt.Errorf("invalid bws secret %s response", operation)
	}
	return secret, nil
}

// ValidateValue rejects values that cannot be represented in process arguments
// or environments.
func ValidateValue(value string) error {
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("secret value contains a null byte")
	}
	return nil
}
