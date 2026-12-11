package cmd

import (
	"errors"
	"os"

	"bwsenv/internal/environment"
	"bwsenv/internal/process"

	"github.com/spf13/cobra"
)

func newRunCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	var only, exclude, shell, requirements string
	var clean, validateSelected bool
	command := action("run -- COMMAND [ARG...]", "Run a command with an injected application environment", cobra.ArbitraryArgs,
		func(c *cobra.Command, args []string) error {
			if c.ArgsLenAtDash() != 0 || len(args) == 0 {
				return errors.New("provide a command after --")
			}
			if c.Flags().Changed("shell") && shell == "" {
				return errors.New("--shell requires a shell executable")
			}
			if (c.Flags().Changed("only") && only == "") || (c.Flags().Changed("exclude") && exclude == "") {
				return errors.New("provide a key name for --only or --exclude")
			}
			filter, err := process.ParseFilter(only, exclude)
			if err != nil {
				return err
			}
			child, err := process.Prepare(c.Context(), args, shell)
			if err != nil {
				return err
			}
			selected, err := selection.resolve(c, d)
			if err != nil {
				return err
			}
			if selected.App == "" {
				return errors.New("no application selected. Use --app or initialize local configuration")
			}
			if validateSelected && only == "" && exclude == "" {
				return errors.New("--validate-selected requires --only or --exclude")
			}
			rules, err := loadRequirements(c, selected.Validation, requirements, false)
			if err != nil {
				return err
			}
			client, token, err := d.secretsFor(c, selected)
			if err != nil {
				return err
			}
			secrets, err := readProject(c.Context(), client, selected)
			if err != nil {
				return err
			}
			entries, err := environment.Merge(secrets, selected.App, selected.IncludeShared)
			if err != nil {
				return err
			}
			env, err := process.Environment(os.Environ(), entries, filter, clean, token)
			if err != nil {
				return err
			}
			if validateSelected {
				rules = rules.selected(filter)
			}
			if err := rules.check(env); err != nil {
				return err
			}
			return process.Execute(child, env, c.InOrStdin(), c.OutOrStdout(), c.ErrOrStderr())
		})
	selection.bind(command)
	command.Flags().StringVar(&only, "only", "", "Inject only these comma-separated keys")
	command.Flags().StringVar(&exclude, "exclude", "", "Do not inject these comma-separated keys")
	command.Flags().BoolVar(&clean, "clean", false, "Start with a clean environment")
	command.Flags().StringVar(&shell, "shell", "", "Execute one command string with this shell")
	command.Flags().StringVar(&requirements, "requirements", "", "Read required names from this dotenv template")
	command.Flags().BoolVar(&validateSelected, "validate-selected", false, "Limit validation to keys selected by the injection filters")
	return command
}
