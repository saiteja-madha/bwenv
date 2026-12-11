package cmd

import (
	"errors"
	"fmt"
	"os"

	"bwsenv/internal/config"
	"bwsenv/internal/dotenv"
	"bwsenv/internal/environment"

	"github.com/spf13/cobra"
)

func appSelection(c *cobra.Command, d dependencies, flags selectionFlags) (config.Context, error) {
	selected, err := flags.resolve(c, d)
	if err == nil && selected.App == "" {
		err = errors.New("no application selected. Use --app or initialize local configuration")
	}
	return selected, err
}

func appEntries(c *cobra.Command, client secretClient, selected config.Context, shared bool) ([]environment.Entry, error) {
	secrets, err := readProject(c.Context(), client, selected)
	if err != nil {
		return nil, err
	}
	return environment.Merge(secrets, selected.App, shared && selected.IncludeShared)
}

func newSyncCommand(d dependencies, push bool) *cobra.Command {
	var selection selectionFlags
	var file string
	var dry, prune, jsonOutput bool
	use, description := "diff", "Compare local and remote keys without revealing values"
	if push {
		use, description = "push", "Upsert application secrets from dotenv input"
	}
	command := action(use, description, cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		if c.Flags().Changed("include-shared") {
			return errors.New("synchronization uses application-owned secrets. Use export for a shared environment")
		}
		selected, err := appSelection(c, d, selection)
		if err != nil {
			return err
		}
		input := file
		if input == "" {
			input = selected.Dotenv
		}
		if input == "" {
			input = ".env"
		}
		local, err := readDotenv(c, input)
		if err != nil {
			return err
		}
		client, _, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		remote, err := appEntries(c, client, selected, false)
		if err != nil {
			return err
		}
		changes := dotenv.Compare(local, remote)
		if !push {
			if jsonOutput {
				return printJSON(c.OutOrStdout(), changes)
			}
			for _, change := range changes {
				if err := printText(c.OutOrStdout(), "%s\t%s\n", change.State, change.Key); err != nil {
					return err
				}
			}
			return nil
		}
		return applyDotenv(c, client, selected, local, remote, changes, dry, prune)
	})
	selection.bind(command)
	command.Flags().StringVar(&file, "file", "", "Dotenv input path or - for stdin")
	if push {
		command.Flags().BoolVar(&dry, "dry-run", false, "Preview changes without making writes")
		command.Flags().BoolVar(&prune, "prune", false, "Delete remote-only application secrets")
	} else {
		command.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON")
	}
	return command
}

func readDotenv(c *cobra.Command, path string) (map[string]string, error) {
	if path == "-" {
		return dotenv.Parse(c.InOrStdin())
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("dotenv input must be an existing regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open dotenv input")
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, errors.New("dotenv input changed while opening")
	}
	return dotenv.Parse(file)
}

func applyDotenv(c *cobra.Command, client secretClient, selected config.Context, local map[string]string, remote []environment.Entry, changes []dotenv.Change, dry, prune bool) error {
	ids := make(map[string]string, len(remote))
	for _, entry := range remote {
		ids[entry.Key] = entry.ID
	}
	// Schedule deletions after upserts so failed writes cannot start pruning.
	for _, state := range []string{dotenv.LocalOnly, dotenv.Changed, dotenv.Unchanged, dotenv.RemoteOnly} {
		for _, change := range changes {
			if change.State != state {
				continue
			}
			label := pushLabel(state, prune)
			if dry || label == "unchanged" || label == "preserve" {
				if err := printText(c.OutOrStdout(), "%s\t%s\n", label, change.Key); err != nil {
					return err
				}
			}
		}
	}
	if dry {
		return nil
	}
	completed := 0
	for _, deleting := range []bool{false, true} {
		for _, change := range changes {
			label := pushLabel(change.State, prune)
			if (deleting && label != "delete") || (!deleting && label != "create" && label != "update") {
				continue
			}
			var err error
			if deleting {
				err = client.DeleteSecrets(c.Context(), []string{ids[change.Key]})
			} else {
				fullKey := selected.App + environment.Separator + change.Key
				err = writeSecret(c.Context(), client, selected.ProjectID, fullKey, ids[change.Key], local[change.Key])
			}
			if err != nil {
				return fmt.Errorf("push stopped after %d confirmed mutations. Could not confirm %s for %s. Check project state before retrying", completed, label, change.Key)
			}
			completed++
			if err := printText(c.OutOrStdout(), "%s\t%s\n", label, change.Key); err != nil {
				return fmt.Errorf("push stopped after %d confirmed mutations because output could not be written", completed)
			}
		}
	}
	return nil
}

func pushLabel(state string, prune bool) string {
	switch state {
	case dotenv.LocalOnly:
		return "create"
	case dotenv.Changed:
		return "update"
	case dotenv.RemoteOnly:
		if prune {
			return "delete"
		}
		return "preserve"
	default:
		return "unchanged"
	}
}

func newPullCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	var file string
	var overwrite bool
	command := action("pull", "Write application-owned secrets to a dotenv file", cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		if c.Flags().Changed("include-shared") {
			return errors.New("pull uses application-owned secrets. Use export for a shared environment")
		}
		selected, err := appSelection(c, d, selection)
		if err != nil {
			return err
		}
		target := file
		if target == "" {
			target = selected.Dotenv
		}
		if target == "" || target == "-" {
			return errors.New("pull requires --file or a configured dotenv destination. Use export for stdout")
		}
		dest, err := dotenv.OpenDestination(target)
		if err != nil {
			return err
		}
		defer func() { _ = dest.Close() }()
		if dest.Exists() && !overwrite {
			prompt, err := d.prompt(c)
			if err != nil {
				return errors.New("overwriting a dotenv file requires confirmation or --overwrite")
			}
			yes, err := promptYes(prompt, "Replace the existing dotenv destination")
			if err != nil {
				return err
			}
			if !yes {
				return errors.New("dotenv overwrite canceled")
			}
		}
		client, _, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		entries, err := appEntries(c, client, selected, false)
		if err != nil {
			return err
		}
		data, err := renderDotenv(entries)
		if err != nil {
			return err
		}
		defer clear(data)
		return dest.Write(data)
	})
	selection.bind(command)
	command.Flags().StringVar(&file, "file", "", "Dotenv destination")
	command.Flags().BoolVar(&overwrite, "overwrite", false, "Authorize replacing an existing file")
	return command
}

func newExportCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	command := action("export", "Reveal the selected environment in dotenv format on stdout", cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		selected, err := appSelection(c, d, selection)
		if err != nil {
			return err
		}
		client, _, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		entries, err := appEntries(c, client, selected, true)
		if err != nil {
			return err
		}
		data, err := renderDotenv(entries)
		if err != nil {
			return err
		}
		defer clear(data)
		return printText(c.OutOrStdout(), "%s", data)
	})
	selection.bind(command)
	return command
}

func renderDotenv(entries []environment.Entry) ([]byte, error) {
	values := make(map[string]string, len(entries))
	for _, entry := range entries {
		values[entry.Key] = entry.Value
	}
	return dotenv.Render(values)
}
