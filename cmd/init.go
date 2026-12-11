package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"bwsenv/internal/config"
	"bwsenv/internal/environment"

	"github.com/spf13/cobra"
)

var appSuggestion = regexp.MustCompile(`[^a-z0-9-]+`)

func newInitCommand(d dependencies) *cobra.Command {
	return action("init", "Create local application configuration", cobra.NoArgs,
		func(c *cobra.Command, _ []string) error {
			dir, err := d.cwd()
			if err != nil {
				return errors.New("cannot locate the application directory")
			}
			if _, err := os.Lstat(filepath.Join(dir, config.LocalName)); !errors.Is(err, os.ErrNotExist) {
				return errors.New("local configuration already exists or cannot be checked")
			}
			store, err := d.store()
			if err != nil {
				return err
			}
			global, err := store.Load()
			if err != nil {
				return err
			}
			if len(global.Projects) == 0 {
				return errors.New("configure a project with bwsenv setup or bwsenv project add first")
			}
			p, err := d.prompt(c)
			if err != nil {
				return err
			}
			if err := printText(c.ErrOrStderr(), "Project aliases: %s\n", strings.Join(global.ProjectAliases(), ", ")); err != nil {
				return err
			}
			project, err := promptDefault(p, "Project alias ["+global.DefaultProject+"]", global.DefaultProject)
			if err != nil {
				return err
			}
			if _, ok := global.Projects[project]; !ok {
				return errors.New("project alias is not configured")
			}
			suggested := strings.Trim(appSuggestion.ReplaceAllString(strings.ToLower(filepath.Base(dir)), "-"), "-")
			if environment.ValidateApp(suggested) != nil {
				suggested = "app"
			}
			app, err := promptDefault(p, "Application namespace ["+suggested+"]", suggested)
			if err != nil {
				return err
			}
			shared, err := promptYes(p, "Include shared variables")
			if err != nil {
				return err
			}
			if err := showDotenvCandidates(c, dir); err != nil {
				return err
			}
			dotenv, err := p.line("Optional dotenv path (leave blank to skip)")
			if err != nil {
				return err
			}
			local := config.Local{
				Version: config.Version, Project: project, App: app, IncludeShared: shared,
				Dotenv: config.Dotenv{File: dotenv},
			}
			snapshot, err := config.CreateLocal(dir, local)
			if err != nil {
				return err
			}
			if err := saveTrust(store, snapshot); err != nil {
				return errors.New("local configuration was created. To finish approving it, review it and run bwsenv trust")
			}
			return printText(c.OutOrStdout(), "Created and trusted %s.\n", config.LocalName)
		})
}

func showDotenvCandidates(c *cobra.Command, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return errors.New("cannot discover dotenv filenames")
	}
	names := make([]string, 0)
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type().IsRegular() && (name == ".env" || strings.HasPrefix(name, ".env.")) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		return nil
	}
	return printText(c.ErrOrStderr(), "Dotenv candidates: %q\n", names)
}

func newTrustCommand(d dependencies) *cobra.Command {
	return action("trust", "Trust the current .bwsenv.toml after reviewing it", cobra.NoArgs,
		func(c *cobra.Command, _ []string) error {
			local, err := d.local()
			if err != nil {
				return err
			}
			if local == nil {
				return errors.New("no .bwsenv.toml in the current directory")
			}
			store, err := d.store()
			if err != nil {
				return err
			}
			if err := saveTrust(store, local); err != nil {
				return err
			}
			return printText(c.OutOrStdout(), "Trusted the current version of %s.\n", config.LocalName)
		})
}

func saveTrust(store config.Store, local *config.LocalFile) error {
	return store.Update(func(g *config.Global) error {
		if _, ok := g.Projects[local.Config.Project]; !ok {
			return errors.New("local project alias is not configured")
		}
		g.Trust[local.Location] = local.Digest
		return nil
	})
}
