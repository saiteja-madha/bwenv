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
	return action("setup", "Connect Bitwarden projects to this device", cobra.NoArgs,
		func(c *cobra.Command, _ []string) error {
			store, err := d.store()
			if err != nil {
				return err
			}
			g, err := store.Load()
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
			source, err := setupAccessToken(c, d, p, g)
			if err != nil {
				return err
			}
			projects, err := d.discover(c.Context(), source.region, source.token)
			if err != nil {
				return err
			}
			selected, err := selectProjects(c, p, projects, g, source.region)
			if err != nil {
				return err
			}
			label := source.label
			if source.entered {
				label, err = setupTokenLabel(p, g, selected[0].alias)
				if err != nil {
					return err
				}
			}
			var saved bool
			var defaultProject string
			err = store.UpdateWithRollback(func(g *config.Global) error {
				if source.label != "" {
					current, err := d.keychain.Get(source.label)
					if err != nil {
						return err
					}
					if current != source.token || g.Credentials[source.label].Region != source.region {
						return errors.New("the selected access token changed. Run setup again")
					}
				}
				connected := connectedProjects(*g, source.region)
				for _, project := range selected {
					if _, exists := g.Projects[project.alias]; exists {
						return errors.New("a selected project alias already exists")
					}
					if len(connected[strings.ToLower(project.id)]) != 0 {
						return errors.New("a selected project is already connected. Run setup again")
					}
					mapping := config.Project{ID: project.id, Credential: label}
					if label == "" {
						mapping.Region = source.region
					}
					g.Projects[project.alias] = mapping
				}
				if source.entered && label != "" {
					if _, exists := g.Credentials[label]; exists {
						return errors.New("access token label already exists")
					}
					if err := saveNewToken(d.keychain, label, source.token); err != nil {
						return err
					}
					saved = true
					g.Credentials[label] = config.Credential{Region: source.region}
				}
				if g.DefaultProject == "" {
					g.DefaultProject = selected[0].alias
					defaultProject = g.DefaultProject
				}
				return nil
			}, func() error {
				if saved {
					return d.keychain.Delete(label)
				}
				return nil
			})
			if err != nil {
				return err
			}
			return printSetupResult(c, d, selected, label, saved, defaultProject)
		})
}

type setupToken struct {
	label, region, token string
	entered              bool
}

func setupAccessToken(c *cobra.Command, d dependencies, p prompter, g config.Global) (setupToken, error) {
	var choices []setupToken
	out := c.ErrOrStderr()
	for _, label := range g.CredentialAliases() {
		token, err := d.keychain.Get(label)
		if errors.Is(err, credential.ErrMissing) {
			continue
		}
		if err != nil {
			if err := printText(out, "Could not read the saved access token labeled %s from the OS keychain.\n", label); err != nil {
				return setupToken{}, err
			}
			continue
		}
		choices = append(choices, setupToken{label: label, region: g.Credentials[label].Region, token: token})
	}
	if token := d.env("BWS_ACCESS_TOKEN"); token != "" {
		choices = append(choices, setupToken{token: token})
	}
	source := setupToken{entered: true}
	if len(choices) > 0 {
		if err := printText(out, "Which access token do you want to use?\n"); err != nil {
			return setupToken{}, err
		}
		for i, choice := range choices {
			description := choice.label + " (OS keychain)"
			if choice.label == "" {
				description = "Use BWS_ACCESS_TOKEN from the environment"
			}
			if err := printText(out, "  %d. %s\n", i+1, description); err != nil {
				return setupToken{}, err
			}
		}
		if err := printText(out, "  %d. Enter another access token\n", len(choices)+1); err != nil {
			return setupToken{}, err
		}
		answer, err := p.line("Choice")
		if err != nil {
			return setupToken{}, err
		}
		i, err := strconv.Atoi(answer)
		if err != nil || i < 1 || i > len(choices)+1 {
			return setupToken{}, errors.New("invalid access token selection")
		}
		if i <= len(choices) {
			source = choices[i-1]
		}
	}
	if source.region == "" {
		fallback := "us"
		if !source.entered && config.ValidRegion(d.env("BWSENV_REGION")) {
			fallback = d.env("BWSENV_REGION")
		}
		region, err := promptDefault(p, fmt.Sprintf("Bitwarden cloud region (us/eu) [%s]", fallback), fallback)
		if err != nil {
			return setupToken{}, err
		}
		if !config.ValidRegion(region) {
			return setupToken{}, errors.New("region must be us or eu")
		}
		source.region = region
	}
	if source.entered {
		token, err := p.password()
		if err != nil {
			return setupToken{}, err
		}
		source.token = token
	}
	return source, credential.ValidateToken(source.token)
}

func setupTokenLabel(p prompter, g config.Global, fallback string) (string, error) {
	save, err := promptYes(p, "Save this access token in your OS keychain?")
	if err != nil || !save {
		return "", err
	}
	prompt := "Local label for this access token"
	if _, exists := g.Credentials[fallback]; exists {
		fallback = ""
	} else {
		prompt += " [" + fallback + "]"
	}
	label, err := promptDefault(p, prompt, fallback)
	if err != nil {
		return "", err
	}
	if !config.ValidAlias(label) {
		return "", errors.New("invalid access token label. Use lowercase letters, digits and hyphens")
	}
	if _, exists := g.Credentials[label]; exists {
		return "", errors.New("access token label already exists")
	}
	return label, nil
}

func printSetupResult(c *cobra.Command, d dependencies, projects []selectedProject, label string, saved bool, defaultProject string) error {
	out := c.OutOrStdout()
	for _, project := range projects {
		if err := printText(out, "Connected %q as %s.\n", project.name, project.alias); err != nil {
			return err
		}
	}
	switch {
	case saved:
		if err := printText(out, "Access token saved in your OS keychain as %s.\n", label); err != nil {
			return err
		}
	case label != "":
		if err := printText(out, "Using the saved access token labeled %s.\n", label); err != nil {
			return err
		}
	default:
		if err := printText(out, "Supply BWS_ACCESS_TOKEN when using these projects.\n"); err != nil {
			return err
		}
	}
	if label != "" && d.env("BWS_ACCESS_TOKEN") != "" {
		if err := printText(out, "BWS_ACCESS_TOKEN is set and overrides the saved access token in subsequent commands.\n"); err != nil {
			return err
		}
	}
	if defaultProject != "" {
		return printText(out, "Default project: %s\nRun bwsenv init from your application directory.\n", defaultProject)
	}
	return printText(out, "Use --project %s to select %s.\n", projects[0].alias, projects[0].alias)
}

type selectedProject struct{ alias, id, name string }

func connectedProjects(g config.Global, region string) map[string][]string {
	connected := make(map[string][]string)
	for _, alias := range g.ProjectAliases() {
		mapping := g.Projects[alias]
		projectRegion := mapping.Region
		if mapping.Credential != "" {
			projectRegion = g.Credentials[mapping.Credential].Region
		}
		if projectRegion == region {
			id := strings.ToLower(mapping.ID)
			connected[id] = append(connected[id], alias)
		}
	}
	return connected
}

func selectProjects(c *cobra.Command, p prompter, projects []bws.Project, g config.Global, region string) ([]selectedProject, error) {
	if len(projects) == 0 {
		return nil, errors.New("this access token cannot access any Bitwarden projects")
	}
	out := c.ErrOrStderr()
	if err := printText(out, "Projects this access token can access:\n"); err != nil {
		return nil, err
	}
	connected := connectedProjects(g, region)
	var available []bws.Project
	for _, project := range projects {
		if aliases := connected[strings.ToLower(project.ID)]; len(aliases) > 0 {
			if err := printText(out, "     %q (already connected as %s)\n", project.Name, strings.Join(aliases, ", ")); err != nil {
				return nil, err
			}
			continue
		}
		available = append(available, project)
		if err := printText(out, "  %d. %q\n", len(available), project.Name); err != nil {
			return nil, err
		}
	}
	if len(available) == 0 {
		return nil, errors.New("all projects accessible with this access token are already connected")
	}
	input, err := p.line("Projects to connect (comma-separated numbers)")
	if err != nil {
		return nil, err
	}
	var selected []selectedProject
	indexes := make(map[int]bool)
	aliases := make(map[string]bool)
	for _, entry := range strings.Split(input, ",") {
		i, err := strconv.Atoi(strings.TrimSpace(entry))
		if err != nil || i < 1 || i > len(available) || indexes[i] {
			return nil, errors.New("invalid or duplicate project selection")
		}
		indexes[i] = true
		project := available[i-1]
		fallback := strings.Join(strings.FieldsFunc(strings.ToLower(project.Name), func(r rune) bool {
			return (r < 'a' || r > 'z') && (r < '0' || r > '9')
		}), "-")
		prompt := fmt.Sprintf("Project alias for %q", project.Name)
		if _, exists := g.Projects[fallback]; !exists && !aliases[fallback] && config.ValidAlias(fallback) {
			prompt += " [" + fallback + "]"
		} else {
			fallback = ""
		}
		alias, err := promptDefault(p, prompt, fallback)
		if err != nil {
			return nil, err
		}
		if !config.ValidAlias(alias) {
			return nil, errors.New("invalid project alias. Use lowercase letters, digits and hyphens")
		}
		if _, exists := g.Projects[alias]; exists || aliases[alias] {
			return nil, errors.New("project alias already exists")
		}
		aliases[alias] = true
		selected = append(selected, selectedProject{alias, project.ID, project.Name})
	}
	return selected, nil
}

func saveNewToken(store credential.Store, alias, token string) error {
	_, err := store.Get(alias)
	switch {
	case err == nil:
		return errors.New("an access token is already saved under this label. Use bwsenv auth replace")
	case !errors.Is(err, credential.ErrMissing):
		return err
	default:
		return store.Set(alias, token)
	}
}
