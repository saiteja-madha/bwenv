package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"bwsenv/internal/bws"
	"bwsenv/internal/config"
	"bwsenv/internal/environment"

	"github.com/spf13/cobra"
)

type secretClient interface {
	ListSecrets(context.Context, string) ([]bws.Secret, error)
	CreateSecret(context.Context, string, string, string, string) (bws.Secret, error)
	EditSecret(context.Context, string, bws.EditRequest) (bws.Secret, error)
	DeleteSecrets(context.Context, []string) error
}

func (d dependencies) secretsFor(c *cobra.Command, selected config.Context) (secretClient, string, error) {
	if selected.ProjectID == "" {
		return nil, "", errors.New("no project selected. Configure a project or supply BWS_PROJECT_ID")
	}
	if err := d.checkBWS(c.Context()); err != nil {
		return nil, "", err
	}
	token, _, err := d.token(selected.Credential)
	if err != nil {
		return nil, "", err
	}
	return d.secrets(bws.Options{AccessToken: token, Region: selected.Region}), token, nil
}

func readProject(ctx context.Context, client secretClient, selected config.Context) ([]bws.Secret, error) {
	secrets, err := client.ListSecrets(ctx, selected.ProjectID)
	if errors.Is(err, bws.ErrProjectAccess) {
		return nil, bws.ErrProjectAccess
	}
	if err != nil {
		return nil, errors.New("cannot read project secrets. Check project access, authentication and the network")
	}
	if err := environment.ValidateStoredKeys(secrets); err != nil {
		return nil, err
	}
	return secrets, nil
}

func newAppCommand(d dependencies) *cobra.Command {
	parent := &cobra.Command{Use: "app", Short: "List apps in the selected Bitwarden project"}
	var selection selectionFlags
	var jsonOutput bool
	list := action("list", "List application namespaces in the selected project", cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		selected, err := selection.resolve(c, d)
		if err != nil {
			return err
		}
		client, _, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		secrets, err := readProject(c.Context(), client, selected)
		if err != nil {
			return err
		}
		apps, err := environment.CollectApps(secrets, false)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(c.OutOrStdout(), apps)
		}
		for _, app := range apps {
			if err := printText(c.OutOrStdout(), "%s\t%d\n", app.App, app.Keys); err != nil {
				return err
			}
		}
		return nil
	})
	selection.bind(list)
	list.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON")
	parent.AddCommand(list)
	return parent
}

type secretScope struct {
	selectionFlags
	shared bool
}

func (s *secretScope) bind(c *cobra.Command) {
	s.selectionFlags.bind(c)
	c.Flags().BoolVar(&s.shared, "shared", false, "Target the shared namespace explicitly")
}

func (s secretScope) resolve(c *cobra.Command, d dependencies) (config.Context, error) {
	if s.shared && (c.Flags().Changed("app") || c.Flags().Changed("include-shared")) {
		return config.Context{}, errors.New("--shared targets its own namespace. Omit --app and --include-shared")
	}
	selected, err := s.selectionFlags.resolve(c, d)
	if err == nil && !s.shared && selected.App == "" {
		return config.Context{}, errors.New("no application selected. Use --app or initialize local configuration")
	}
	return selected, err
}

func (s secretScope) entries(secrets []bws.Secret, selected config.Context, effective bool) ([]environment.Entry, error) {
	if s.shared {
		return environment.Shared(secrets)
	}
	return environment.Merge(secrets, selected.App, effective && selected.IncludeShared)
}

type secretRecord struct {
	Key    string `json:"key"`
	Source string `json:"source"`
}

func newSecretCommands(d dependencies) []*cobra.Command {
	return []*cobra.Command{
		newReadSecretsCommand(d, false), newReadSecretsCommand(d, true),
		newWriteSecretCommand(d, false), newWriteSecretCommand(d, true),
	}
}

func newReadSecretsCommand(d dependencies, reveal bool) *cobra.Command {
	var scope secretScope
	var jsonOutput bool
	use, description, args := "list", "List secret names without values", cobra.NoArgs
	if reveal {
		use, description, args = "get KEY", "Reveal one secret value", cobra.ExactArgs(1)
	}
	command := action(use, description, args, func(c *cobra.Command, argv []string) error {
		if reveal {
			if err := environment.ValidateKey(argv[0]); err != nil {
				return err
			}
		}
		selected, err := scope.resolve(c, d)
		if err != nil {
			return err
		}
		client, _, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		secrets, err := readProject(c.Context(), client, selected)
		if err != nil {
			return err
		}
		entries, err := scope.entries(secrets, selected, true)
		if err != nil {
			return err
		}
		if reveal {
			for _, entry := range entries {
				if entry.Key == argv[0] {
					if jsonOutput {
						return printJSON(c.OutOrStdout(), struct {
							secretRecord
							Value string `json:"value"`
						}{secretRecord{entry.Key, entry.Source}, entry.Value})
					}
					return printText(c.OutOrStdout(), "%s", entry.Value)
				}
			}
			return errors.New("secret key not found")
		}
		records := make([]secretRecord, 0, len(entries))
		for _, entry := range entries {
			records = append(records, secretRecord{entry.Key, entry.Source})
		}
		if jsonOutput {
			return printJSON(c.OutOrStdout(), records)
		}
		for _, record := range records {
			if err := printText(c.OutOrStdout(), "%s\t%s\n", record.Key, record.Source); err != nil {
				return err
			}
		}
		return nil
	})
	scope.bind(command)
	command.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON")
	return command
}

func newWriteSecretCommand(d dependencies, remove bool) *cobra.Command {
	var scope secretScope
	var stdin, yes bool
	use, description := "set KEY", "Create or update one secret using masked input"
	if remove {
		use, description = "unset KEY", "Delete one secret after confirmation"
	}
	command := action(use, description, cobra.ExactArgs(1), func(c *cobra.Command, argv []string) error {
		key := argv[0]
		if c.Flags().Changed("include-shared") {
			return errors.New("shared inclusion applies to reads. Use --shared for an explicit shared write")
		}
		if err := environment.ValidateKey(key); err != nil {
			return err
		}
		selected, err := scope.resolve(c, d)
		if err != nil {
			return err
		}
		var value string
		if !remove {
			value, err = secretInput(c, d, stdin)
			if err != nil {
				return err
			}
		}
		client, _, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		secrets, err := readProject(c.Context(), client, selected)
		if err != nil {
			return err
		}
		entries, err := scope.entries(secrets, selected, false)
		if err != nil {
			return err
		}
		var id string
		for _, entry := range entries {
			if entry.Key == key {
				id = entry.ID
				break
			}
		}
		fullKey := selected.App + environment.Separator + key
		if scope.shared {
			fullKey, err = environment.FullSharedKey(key)
			if err != nil {
				return err
			}
		}
		if remove {
			if id == "" {
				return errors.New("secret key not found in the selected namespace")
			}
			if !yes {
				prompt, err := d.prompt(c)
				if err != nil {
					return errors.New("deletion requires an interactive confirmation or --yes")
				}
				confirmed, err := promptYes(prompt, fmt.Sprintf("Delete %s", fullKey))
				if err != nil {
					return err
				}
				if !confirmed {
					return errors.New("deletion canceled")
				}
			}
			if err := client.DeleteSecrets(c.Context(), []string{id}); err != nil {
				return errors.New("could not confirm secret deletion. Check project state before retrying")
			}
			return nil
		}
		return writeSecret(c.Context(), client, selected.ProjectID, fullKey, id, value)
	})
	scope.bind(command)
	if remove {
		command.Flags().BoolVar(&yes, "yes", false, "Confirm deletion without a prompt")
	} else {
		command.Flags().BoolVar(&stdin, "stdin", false, "Read the exact secret value from standard input")
	}
	return command
}

func writeSecret(ctx context.Context, client secretClient, projectID, key, id, value string) error {
	var stored bws.Secret
	var err error
	if id == "" {
		stored, err = client.CreateSecret(ctx, key, value, projectID, "")
	} else {
		stored, err = client.EditSecret(ctx, id, bws.EditRequest{Value: &value})
	}
	if err != nil || stored.Value != value || stored.Key != key ||
		!strings.EqualFold(stored.ProjectID, projectID) || (id != "" && !strings.EqualFold(stored.ID, id)) {
		return errors.New("could not confirm secret write. Check project state before retrying")
	}
	return nil
}

const maxSecretInput = 1 << 20

func secretInput(c *cobra.Command, d dependencies, stdin bool) (string, error) {
	var value string
	if stdin {
		data, err := io.ReadAll(io.LimitReader(c.InOrStdin(), maxSecretInput+1))
		defer clear(data)
		if err != nil || len(data) > maxSecretInput {
			return "", errors.New("cannot read secret from standard input or value is too large")
		}
		value = string(data)
	} else {
		var err error
		value, err = d.readSecret(c)
		if err != nil {
			return "", err
		}
	}
	return value, bws.ValidateValue(value)
}
