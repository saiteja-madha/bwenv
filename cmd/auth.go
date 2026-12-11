package cmd

import (
	"errors"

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
	parent.AddCommand(add, list, remove, newAuthStatusCommand(d))
	return parent
}
