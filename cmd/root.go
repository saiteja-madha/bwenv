// Package cmd defines the bwsenv command-line interface.
package cmd

import (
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

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "bwsenv",
		Short:         "App-scoped environments backed by Bitwarden Secrets Manager",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
	}
	root.InitDefaultVersionFlag()
	root.Flags().Lookup("version").Shorthand = "V"
	root.AddCommand(newVersionCommand())
	return root
}

// Execute runs the CLI and returns a process exit code.
func Execute() int {
	if err := newRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Invalid command or command failed. See bwsenv --help.")
		return 1
	}
	return 0
}
