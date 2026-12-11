package cmd

import (
	"errors"

	"bwsenv/internal/config"

	"github.com/spf13/cobra"
)

type projectRecord struct {
	Alias      string `json:"alias"`
	ID         string `json:"id"`
	Credential string `json:"credential"`
	Default    bool   `json:"default"`
}

func newProjectCommand(d dependencies) *cobra.Command {
	parent := &cobra.Command{Use: "project", Short: "Manage local project mappings"}
	var jsonOutput bool
	list := action("list", "List local project mappings", cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		g, err := d.global()
		if err != nil {
			return err
		}
		records := make([]projectRecord, 0, len(g.Projects))
		for _, alias := range g.ProjectAliases() {
			p := g.Projects[alias]
			records = append(records, projectRecord{alias, p.ID, p.Credential, alias == g.DefaultProject})
		}
		if jsonOutput {
			return printJSON(c.OutOrStdout(), records)
		}
		for _, p := range records {
			if err := printText(c.OutOrStdout(), "%s\t%s\t%s\tdefault=%t\n", p.Alias, p.ID, p.Credential, p.Default); err != nil {
				return err
			}
		}
		return nil
	})
	list.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON")

	var id, alias string
	var makeDefault bool
	add := action("add ALIAS", "Add a local project UUID mapping", cobra.ExactArgs(1), func(c *cobra.Command, args []string) error {
		if !config.ValidAlias(args[0]) || !config.ValidUUID(id) || !config.ValidAlias(alias) {
			return errors.New("provide a valid project alias, --id UUID and --credential alias")
		}
		store, err := d.store()
		if err != nil {
			return err
		}
		if err := store.Update(func(g *config.Global) error {
			if _, found := g.Projects[args[0]]; found {
				return errors.New("project alias already exists")
			}
			if _, found := g.Credentials[alias]; !found {
				return errors.New("credential alias is not configured. Use bwsenv auth add or setup")
			}
			g.Projects[args[0]] = config.Project{ID: id, Credential: alias}
			if makeDefault || g.DefaultProject == "" {
				g.DefaultProject = args[0]
			}
			return nil
		}); err != nil {
			return err
		}
		return printText(c.OutOrStdout(), "Local project mapping added.\n")
	})
	add.Flags().StringVar(&id, "id", "", "Physical project UUID")
	add.Flags().StringVar(&alias, "credential", "", "Configured credential alias")
	add.Flags().BoolVar(&makeDefault, "default", false, "Select this mapping as the default")
	remove := action("remove ALIAS", "Remove a local project mapping", cobra.ExactArgs(1), func(c *cobra.Command, args []string) error {
		store, err := d.store()
		if err != nil {
			return err
		}
		if err := store.Update(func(g *config.Global) error {
			if _, found := g.Projects[args[0]]; !found {
				return errors.New("project alias is not configured")
			}
			delete(g.Projects, args[0])
			if g.DefaultProject == args[0] {
				g.DefaultProject = ""
			}
			return nil
		}); err != nil {
			return err
		}
		return printText(c.OutOrStdout(), "Local project mapping removed.\n")
	})
	parent.AddCommand(list, add, remove)
	return parent
}
