package cmd

import (
	"errors"
	"maps"
	"strings"

	"bwsenv/internal/config"

	"github.com/spf13/cobra"
)

type credentialRecord struct {
	Alias  string `json:"alias"`
	Region string `json:"region"`
}

func newAuthCommand(d dependencies) *cobra.Command {
	parent := &cobra.Command{Use: "auth", Short: "Manage machine access tokens"}
	var region string
	add := action("add ALIAS", "Validate and save a machine token in the OS keychain", cobra.ExactArgs(1),
		func(c *cobra.Command, args []string) error {
			alias := args[0]
			if !config.ValidAlias(alias) || !config.ValidRegion(region) {
				return errors.New("provide a valid credential alias and US or EU region")
			}
			store, err := d.store()
			if err != nil {
				return err
			}
			g, err := store.Load()
			if err != nil {
				return err
			}
			if previous, ok := g.Credentials[alias]; ok {
				if c.Flags().Changed("region") && previous.Region != region {
					return errors.New("credential alias is already configured for another region")
				}
				region = previous.Region
			}
			if err := d.checkBWS(c.Context()); err != nil {
				return err
			}
			p, err := d.prompt(c)
			if err != nil {
				return err
			}
			token, err := p.password()
			if err != nil {
				return err
			}
			if _, err := d.discover(c.Context(), region, token); err != nil {
				return err
			}
			var saved bool
			err = store.UpdateWithRollback(func(g *config.Global) error {
				if existing, ok := g.Credentials[alias]; ok && existing.Region != region {
					return errors.New("credential alias is already configured for another region")
				}
				if err := saveNewToken(d.keychain, alias, token); err != nil {
					return err
				}
				saved = true
				g.Credentials[alias] = config.Credential{Region: region}
				return nil
			}, func() error {
				if saved {
					return d.keychain.Delete(alias)
				}
				return nil
			})
			if err != nil {
				return err
			}
			return printText(c.OutOrStdout(), "Machine token saved in the OS keychain.\n")
		})
	add.Flags().StringVar(&region, "region", "us", "Bitwarden cloud region (us or eu)")

	var jsonOutput bool
	list := action("list", "List local credential references", cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		g, err := d.global()
		if err != nil {
			return err
		}
		records := make([]credentialRecord, 0, len(g.Credentials))
		for _, alias := range g.CredentialAliases() {
			records = append(records, credentialRecord{alias, g.Credentials[alias].Region})
		}
		if jsonOutput {
			return printJSON(c.OutOrStdout(), records)
		}
		for _, record := range records {
			if err := printText(c.OutOrStdout(), "%s\t%s\n", record.Alias, record.Region); err != nil {
				return err
			}
		}
		return nil
	})
	list.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON")

	remove := action("remove ALIAS", "Remove a locally saved token", cobra.ExactArgs(1), func(c *cobra.Command, args []string) error {
		if !config.ValidAlias(args[0]) {
			return errors.New("invalid credential alias")
		}
		store, err := d.store()
		if err != nil {
			return err
		}
		if err := store.WithLock(func() error { return d.keychain.Delete(args[0]) }); err != nil {
			return err
		}
		return printText(c.OutOrStdout(), "Local keychain token removed. Revoke the machine access token in Bitwarden if needed.\n")
	})
	parent.AddCommand(add, list, remove, newAuthReplaceCommand(d), newAuthStatusCommand(d))
	return parent
}

func newAuthReplaceCommand(d dependencies) *cobra.Command {
	return action("replace LABEL", "Replace a saved Bitwarden access token", cobra.ExactArgs(1),
		func(c *cobra.Command, args []string) error {
			label := args[0]
			if !config.ValidAlias(label) {
				return errors.New("invalid access token label")
			}
			store, err := d.store()
			if err != nil {
				return err
			}
			g, err := store.Load()
			if err != nil {
				return err
			}
			saved, ok := g.Credentials[label]
			if !ok {
				return errors.New("access token label is not configured. Use bwsenv auth list")
			}
			current, err := d.keychain.Get(label)
			if err != nil {
				return err
			}
			if err := d.checkBWS(c.Context()); err != nil {
				return err
			}
			p, err := d.prompt(c)
			if err != nil {
				return err
			}
			linked := projectsUsingCredential(g, label)
			var aliases []string
			for _, alias := range g.ProjectAliases() {
				if _, ok := linked[alias]; ok {
					aliases = append(aliases, alias)
				}
			}
			out := c.ErrOrStderr()
			if len(aliases) > 0 {
				if err := printText(out, "Projects using the saved access token labeled %s: %s\n", label, strings.Join(aliases, ", ")); err != nil {
					return err
				}
			}
			token, err := p.password()
			if err != nil {
				return err
			}
			projects, err := d.discover(c.Context(), saved.Region, token)
			if err != nil {
				return err
			}
			visible := make(map[string]bool, len(projects))
			for _, project := range projects {
				visible[strings.ToLower(project.ID)] = true
			}
			var missing []string
			for _, alias := range aliases {
				if !visible[strings.ToLower(linked[alias])] {
					missing = append(missing, alias)
				}
			}
			if len(missing) > 0 {
				return errors.New("the replacement access token could not discover these linked projects: " + strings.Join(missing, ", "))
			}
			if len(aliases) > 0 {
				if err := printText(out, "The replacement access token can see: %s.\n", strings.Join(aliases, ", ")); err != nil {
					return err
				}
			}
			confirmed, err := promptYes(p, "Replace the saved access token labeled "+label+"?")
			if err != nil {
				return err
			}
			if !confirmed {
				return printText(c.OutOrStdout(), "Kept the current access token.\n")
			}
			if err := store.WithLock(func() error {
				latest, err := store.Load()
				if err != nil {
					return err
				}
				if latest.Credentials[label] != saved || !maps.Equal(projectsUsingCredential(latest, label), linked) {
					return errors.New("the linked configuration changed. Run auth replace again")
				}
				value, err := d.keychain.Get(label)
				if err != nil {
					return err
				}
				if value != current {
					return errors.New("the saved access token changed. Run auth replace again")
				}
				return d.keychain.Set(label, token)
			}); err != nil {
				return err
			}
			return printText(c.OutOrStdout(), "Replaced the saved access token labeled %s.\n", label)
		})
}

func projectsUsingCredential(g config.Global, label string) map[string]string {
	linked := make(map[string]string)
	for alias, project := range g.Projects {
		if project.Credential == label {
			linked[alias] = project.ID
		}
	}
	return linked
}
