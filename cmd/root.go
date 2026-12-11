// Package cmd defines the bwsenv command-line interface.
package cmd

import (
	"bwsenv/internal/process"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Version is the release version populated with linker flags.
	Version = "dev"
	// Commit is the source revision populated with linker flags.
	Commit = "none"
	// Date is the build timestamp populated with linker flags.
	Date = "unknown"
)

func newRootCommand() *cobra.Command { return rootCommand(defaultDependencies()) }

func rootCommand(d dependencies) *cobra.Command {
	root := &cobra.Command{
		Use:           "bwsenv",
		Short:         "App-scoped environments backed by Bitwarden Secrets Manager",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
	}
	root.InitDefaultVersionFlag()
	root.Flags().Lookup("version").Shorthand = "V"
	const setupGroup, appGroup, utilitiesGroup = "setup", "applications", "utilities"
	root.AddGroup(
		&cobra.Group{ID: setupGroup, Title: "Setup and configuration:"},
		&cobra.Group{ID: appGroup, Title: "Application environments:"},
		&cobra.Group{ID: utilitiesGroup, Title: "CLI utilities:"},
	)
	addGroup := func(group string, commands ...*cobra.Command) {
		for _, command := range commands {
			command.GroupID = group
		}
		root.AddCommand(commands...)
	}
	addGroup(setupGroup, newSetupCommand(d), newInitCommand(d), newTrustCommand(d),
		newProjectCommand(d), newAuthCommand(d), newStatusCommand(d), newDoctorCommand(d))
	addGroup(appGroup, newAppCommand(d), newRunCommand(d), newSyncCommand(d, false), newSyncCommand(d, true),
		newPullCommand(d), newExportCommand(d), newValidateCommand(d), newTemplateCommand(d))
	addGroup(appGroup, newSecretCommands(d)...)
	addGroup(utilitiesGroup, newVersionCommand())
	root.SetHelpCommandGroupID(utilitiesGroup)
	root.SetCompletionCommandGroupID(utilitiesGroup)
	return root
}

// Execute runs the CLI and returns a process exit code.
func Execute() int {
	if err := newRootCommand().Execute(); err != nil {
		var exit process.ExitError
		if errors.As(err, &exit) {
			return exit.Code
		}
		var safe diagnosticError
		if errors.As(err, &safe) {
			fmt.Fprintln(os.Stderr, safe.Error())
		} else {
			fmt.Fprintln(os.Stderr, "Invalid command or command failed. See bwsenv --help.")
		}
		return 1
	}
	return 0
}
