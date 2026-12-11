package cmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"bwsenv/internal/bws"
	"bwsenv/internal/config"
	"bwsenv/internal/credential"

	"github.com/spf13/cobra"
)

func newSetupCommand(d dependencies) *cobra.Command {
	return action("setup", "Discover Bitwarden projects and configure local mappings", cobra.NoArgs,
		func(c *cobra.Command, _ []string) error {
			store, err := d.store()
			if err != nil {
				return err
			}
			if _, err := store.Load(); err != nil {
				return err
			}
			if err := d.checkBWS(c.Context()); err != nil {
				return err
			}
			p, err := d.prompt(c)
			if err != nil {
				return err
			}
			region, err := promptDefault(p, "Cloud region (us/eu) [us]", "us")
			if err != nil {
				return err
			}
			if !config.ValidRegion(region) {
				return errors.New("region must be us or eu")
			}
			token, err := p.password()
			if err != nil {
				return err
			}
			projects, err := d.discover(c.Context(), region, token)
			if err != nil {
				return err
			}
			selected, err := selectProjects(c, p, projects)
			if err != nil {
				return err
			}
			alias, err := p.line("Credential alias")
			if err != nil {
				return err
			}
			if !config.ValidAlias(alias) {
				return errors.New("invalid credential alias. Use lowercase letters, digits and hyphens")
			}
			save, err := promptYes(p, "Save the token in the OS keychain")
			if err != nil {
				return err
			}
			var rollback bool
			err = store.UpdateWithRollback(func(g *config.Global) error {
				if _, exists := g.Credentials[alias]; exists {
					return errors.New("credential alias already exists. Choose a new alias or use bwsenv project add")
				}
				for _, project := range selected {
					if _, exists := g.Projects[project.alias]; exists {
						return errors.New("a selected project alias already exists")
					}
					g.Projects[project.alias] = config.Project{ID: project.id, Credential: alias}
				}
				g.Credentials[alias] = config.Credential{Region: region}
				if g.DefaultProject == "" {
					g.DefaultProject = selected[0].alias
				}
				if save {
					if err := saveNewToken(d.keychain, alias, token); err != nil {
						return err
					}
					rollback = true
				}
				return nil
			}, func() error {
				if rollback {
					return d.keychain.Delete(alias)
				}
				return nil
			})
			if err != nil {
				return err
			}
			if !save {
				return printText(c.OutOrStdout(), "Project mappings saved. Supply BWS_ACCESS_TOKEN when using them.\n")
			}
			return printText(c.OutOrStdout(), "Project mappings and keychain token saved.\n")
		})
}

type selectedProject struct{ alias, id string }

func selectProjects(c *cobra.Command, p prompter, projects []bws.Project) ([]selectedProject, error) {
	if len(projects) == 0 {
		return nil, errors.New("the machine account has access to no Bitwarden projects")
	}
	for i, project := range projects {
		if err := printText(c.ErrOrStderr(), "%d. %q (%s)\n", i+1, project.Name, project.ID); err != nil {
			return nil, err
		}
	}
	input, err := p.line("Project numbers (comma-separated)")
	if err != nil {
		return nil, err
	}
	var selected []selectedProject
	indexes := make(map[int]bool)
	aliases := make(map[string]bool)
	for _, entry := range strings.Split(input, ",") {
		i, err := strconv.Atoi(strings.TrimSpace(entry))
		if err != nil || i < 1 || i > len(projects) || indexes[i] {
			return nil, errors.New("invalid or duplicate project selection")
		}
		indexes[i] = true
		project := projects[i-1]
		alias, err := p.line(fmt.Sprintf("Alias for %q", project.Name))
		if err != nil {
			return nil, err
		}
		if !config.ValidAlias(alias) || aliases[alias] {
			return nil, errors.New("invalid or duplicate project alias. Use lowercase letters, digits and hyphens")
		}
		aliases[alias] = true
		selected = append(selected, selectedProject{alias, project.ID})
	}
	return selected, nil
}

func saveNewToken(store credential.Store, alias, token string) error {
	_, err := store.Get(alias)
	switch {
	case err == nil:
		return errors.New("a token is already saved for this alias. Remove it before saving a replacement")
	case !errors.Is(err, credential.ErrMissing):
		return err
	default:
		return store.Set(alias, token)
	}
}
