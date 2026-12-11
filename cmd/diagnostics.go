package cmd

import (
	"errors"
	"strconv"
	"strings"

	"bwsenv/internal/bws"
	"bwsenv/internal/config"

	"github.com/spf13/cobra"
)

func newStatusCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	var jsonOutput bool
	command := action("status", "Show the selected configuration and its sources", cobra.NoArgs,
		func(c *cobra.Command, _ []string) error {
			selected, err := selection.resolve(c, d)
			if err != nil {
				return err
			}
			switch {
			case d.env("BWS_ACCESS_TOKEN") != "":
				selected.Source["token"] = "environment"
			case selected.Credential != "":
				selected.Source["token"] = "keychain"
			}
			if jsonOutput {
				return printJSON(c.OutOrStdout(), selected)
			}
			return printContext(c, selected)
		})
	selection.bind(command)
	command.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON")
	return command
}

func printContext(c *cobra.Command, selected config.Context) error {
	for _, field := range []struct{ label, key, value string }{
		{"Project alias", "project", selected.Project},
		{"Project UUID", "project", selected.ProjectID},
		{"Application", "app", selected.App},
		{"Credential alias", "credential", selected.Credential},
		{"Region", "region", selected.Region},
		{"Include shared", "include_shared", strconv.FormatBool(selected.IncludeShared)},
		{"Dotenv path", "dotenv", selected.Dotenv},
	} {
		if field.value == "" {
			if err := printText(c.OutOrStdout(), "%s: (unset)\n", field.label); err != nil {
				return err
			}
			continue
		}
		if err := printText(c.OutOrStdout(), "%s: %s (%s)\n", field.label, field.value, selected.Source[field.key]); err != nil {
			return err
		}
	}
	if source := selected.Source["token"]; source != "" {
		return printText(c.OutOrStdout(), "Token source: %s\n", source)
	}
	return nil
}

func newAuthStatusCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	command := action("status", "Verify the selected machine credential", cobra.NoArgs,
		func(c *cobra.Command, _ []string) error {
			selected, err := selection.resolve(c, d)
			if err != nil {
				return err
			}
			_, source, err := checkAuthentication(c, d, selected)
			if err != nil {
				return err
			}
			return printText(c.OutOrStdout(), "Authentication succeeded using %s in the %s region.\n", source, selected.Region)
		})
	selection.bind(command)
	return command
}

func newDoctorCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	command := action("doctor", "Check configuration, BWS, authentication and project access", cobra.NoArgs,
		func(c *cobra.Command, _ []string) error {
			selected, err := selection.resolve(c, d)
			if err != nil {
				return err
			}
			if selected.ProjectID == "" {
				return errors.New("no project selected. Configure an alias or supply BWS_PROJECT_ID")
			}
			projects, source, err := checkAuthentication(c, d, selected)
			if err != nil {
				return err
			}
			for _, project := range projects {
				if strings.EqualFold(project.ID, selected.ProjectID) {
					return printText(c.OutOrStdout(), "BWS, configuration, %s credential and project access checks passed.\n", source)
				}
			}
			return errors.New("the machine account cannot access the selected Bitwarden project")
		})
	selection.bind(command)
	return command
}

func checkAuthentication(c *cobra.Command, d dependencies, selected config.Context) ([]bws.Project, string, error) {
	if err := d.checkBWS(c.Context()); err != nil {
		return nil, "", err
	}
	token, source, err := d.token(selected.Credential)
	if err != nil {
		return nil, "", err
	}
	projects, err := d.discover(c.Context(), selected.Region, token)
	if err != nil {
		return nil, "", err
	}
	return projects, source, nil
}
