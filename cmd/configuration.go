package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"bwsenv/internal/bws"
	"bwsenv/internal/config"
	"bwsenv/internal/credential"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type dependencies struct {
	store      func() (config.Store, error)
	cwd        func() (string, error)
	env        func(string) string
	keychain   credential.Store
	checkBWS   func(context.Context) error
	projects   func(context.Context, bws.Options) ([]bws.Project, error)
	prompt     func(*cobra.Command) (prompter, error)
	secrets    func(bws.Options) secretClient
	readSecret func(*cobra.Command) (string, error)
}

func defaultDependencies() dependencies {
	return dependencies{
		store: config.DefaultStore, cwd: os.Getwd, env: os.Getenv, keychain: credential.Native{},
		checkBWS: bws.CheckDependency,
		projects: func(ctx context.Context, options bws.Options) ([]bws.Project, error) {
			return bws.NewClient(options, nil).ListProjects(ctx)
		},
		prompt:     terminalPrompter,
		secrets:    func(options bws.Options) secretClient { return bws.NewClient(options, nil) },
		readSecret: func(c *cobra.Command) (string, error) { return maskedInput(c, "Secret value") },
	}
}

type diagnosticError struct{ error }

func (e diagnosticError) Unwrap() error { return e.error }

func action(use, short string, args cobra.PositionalArgs, run func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{
		Use: use, Short: short, Args: args,
		RunE: func(c *cobra.Command, argv []string) error {
			if err := run(c, argv); err != nil {
				return diagnosticError{err}
			}
			return nil
		},
	}
}

func printText(w io.Writer, format string, args ...any) error {
	if _, err := fmt.Fprintf(w, format, args...); err != nil {
		return errors.New("cannot write command output")
	}
	return nil
}

func printJSON(w io.Writer, value any) error {
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return errors.New("cannot write JSON output")
	}
	return nil
}

func (d dependencies) global() (config.Global, error) {
	store, err := d.store()
	if err != nil {
		return config.Global{}, err
	}
	return store.Load()
}

func (d dependencies) local() (*config.LocalFile, error) {
	dir, err := d.cwd()
	if err != nil {
		return nil, errors.New("cannot locate the application directory")
	}
	return config.ReadLocal(dir)
}

type selectionFlags struct {
	input         config.Selection
	includeShared bool
	noLocal       bool
}

func (s *selectionFlags) bind(c *cobra.Command) {
	f := c.Flags()
	f.StringVar(&s.input.Project, "project", "", "Global project alias")
	f.StringVar(&s.input.ProjectID, "project-id", "", "Physical project UUID")
	f.StringVar(&s.input.App, "app", "", "Application namespace")
	f.StringVar(&s.input.Region, "region", "", "Bitwarden cloud region (us or eu)")
	f.BoolVar(&s.includeShared, "include-shared", false, "Select shared variables as well")
	f.BoolVar(&s.noLocal, "no-local", false, "Ignore repository configuration")
}

func (s selectionFlags) resolve(c *cobra.Command, d dependencies) (config.Context, error) {
	for name, value := range map[string]string{
		"project": s.input.Project, "project-id": s.input.ProjectID, "app": s.input.App, "region": s.input.Region,
	} {
		if c.Flags().Changed(name) && value == "" {
			return config.Context{}, fmt.Errorf("--%s cannot be empty", name)
		}
	}
	env := config.Selection{
		Project: d.env("BWSENV_PROJECT"), ProjectID: d.env("BWS_PROJECT_ID"),
		App: d.env("BWSENV_APP"), Region: d.env("BWSENV_REGION"),
	}
	if c.Flags().Changed("include-shared") {
		s.input.IncludeShared = &s.includeShared
	} else if raw := d.env("BWSENV_INCLUDE_SHARED"); raw != "" {
		switch raw {
		case "true", "false":
			value := raw == "true"
			env.IncludeShared = &value
		default:
			return config.Context{}, errors.New("BWSENV_INCLUDE_SHARED must be true or false")
		}
	}
	store, err := d.store()
	g := config.Global{Version: config.Version}
	if err == nil {
		g, err = store.Load()
		if err != nil {
			return config.Context{}, err
		}
	} else if s.input.ProjectID == "" && env.ProjectID == "" {
		return config.Context{}, err
	}
	var local *config.LocalFile
	if !s.noLocal {
		local, err = d.local()
		if err != nil {
			return config.Context{}, err
		}
	}
	return config.Resolve(g, local, s.input, env)
}

func (d dependencies) token(alias string) (string, string, error) {
	if token := d.env("BWS_ACCESS_TOKEN"); token != "" {
		return token, "environment", credential.ValidateToken(token)
	}
	if alias == "" {
		return "", "", errors.New("supply BWS_ACCESS_TOKEN or select a project with a saved credential")
	}
	token, err := d.keychain.Get(alias)
	return token, "keychain", err
}

func (d dependencies) discover(ctx context.Context, region, token string) ([]bws.Project, error) {
	projects, err := d.projects(ctx, bws.Options{Region: region, AccessToken: token})
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			return nil, errors.New("project discovery timed out. Check the network and retry")
		case errors.Is(err, context.Canceled):
			return nil, errors.New("project discovery was canceled")
		default:
			return nil, errors.New("cannot authenticate or discover projects. Check the machine token, region and network")
		}
	}
	return projects, nil
}

type prompter interface {
	line(string) (string, error)
	password() (string, error)
}

type terminalPrompt struct {
	reader *bufio.Reader
	input  *os.File
	out    io.Writer
}

func terminalPrompter(c *cobra.Command) (prompter, error) {
	input, ok := c.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(int(input.Fd())) {
		return nil, errors.New("interactive terminal required. For automation supply BWS_ACCESS_TOKEN and BWS_PROJECT_ID")
	}
	return terminalPrompt{bufio.NewReader(input), input, c.ErrOrStderr()}, nil
}

func (p terminalPrompt) line(label string) (string, error) {
	if err := printText(p.out, "%s: ", label); err != nil {
		return "", err
	}
	line, err := p.reader.ReadSlice('\n')
	if err != nil {
		return "", errors.New("cannot read interactive response")
	}
	return strings.TrimSpace(string(line)), nil
}

func (p terminalPrompt) password() (string, error) {
	token, err := readMasked(p.input, p.out, "Bitwarden machine access token")
	if err != nil {
		return "", err
	}
	return token, credential.ValidateToken(token)
}

func maskedInput(c *cobra.Command, label string) (string, error) {
	input, ok := c.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(int(input.Fd())) {
		return "", errors.New("interactive terminal required. Use --stdin to read a secret from standard input")
	}
	return readMasked(input, c.ErrOrStderr(), label)
}

func readMasked(input *os.File, out io.Writer, label string) (string, error) {
	if err := printText(out, "%s: ", label); err != nil {
		return "", err
	}
	value, err := term.ReadPassword(int(input.Fd()))
	defer clear(value)
	lineErr := printText(out, "\n")
	if err != nil || lineErr != nil {
		return "", errors.New("cannot securely read terminal input")
	}
	return string(value), nil
}

func promptDefault(p prompter, label, fallback string) (string, error) {
	value, err := p.line(label)
	if value == "" {
		value = fallback
	}
	return value, err
}

func promptYes(p prompter, label string) (bool, error) {
	value, err := p.line(label + " [y/N]")
	if err != nil {
		return false, err
	}
	switch strings.ToLower(value) {
	case "y", "yes":
		return true, nil
	case "", "n", "no":
		return false, nil
	default:
		return false, errors.New("expected yes or no")
	}
}
