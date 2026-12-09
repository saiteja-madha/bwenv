package cmd

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"

	"bwsenv/internal/config"
	"bwsenv/internal/dotenv"
	"bwsenv/internal/process"

	"github.com/spf13/cobra"
)

type requirements struct {
	required []string
	nonEmpty []string
}

func loadRequirements(c *cobra.Command, configured config.Validation, file string, discover bool) (requirements, error) {
	rules := requirements{slices.Clone(configured.Required), slices.Clone(configured.NonEmpty)}
	if file == "" && discover && len(rules.required)+len(rules.nonEmpty) == 0 {
		_, err := os.Stat(".env.example")
		switch {
		case err == nil:
			file = ".env.example"
		case !errors.Is(err, os.ErrNotExist):
			return requirements{}, errors.New("cannot inspect .env.example")
		}
	}
	if file != "" {
		names, err := readDotenv(c, file)
		if err != nil {
			return requirements{}, err
		}
		for key := range names {
			rules.required = append(rules.required, key)
		}
		slices.Sort(rules.required)
		rules.required = slices.Compact(rules.required)
	}
	return rules, nil
}

func (r requirements) selected(filter process.Filter) requirements {
	omitted := func(key string) bool {
		return (len(filter.Only) != 0 && !filter.Only[key]) || filter.Exclude[key]
	}
	return requirements{slices.DeleteFunc(r.required, omitted), slices.DeleteFunc(r.nonEmpty, omitted)}
}

func (r requirements) check(assignments []string) error {
	if len(r.required)+len(r.nonEmpty) == 0 {
		return nil
	}
	canonical := func(key string) string {
		if runtime.GOOS == "windows" {
			return strings.ToUpper(key)
		}
		return key
	}
	actual := make(map[string]string, len(assignments))
	for _, pair := range assignments {
		key, value, ok := strings.Cut(pair, "=")
		if ok {
			actual[canonical(key)] = value
		}
	}
	missing := make(map[string]bool)
	for _, key := range r.required {
		if _, ok := actual[canonical(key)]; !ok {
			missing[key] = true
		}
	}
	var empty []string
	for _, key := range r.nonEmpty {
		value, ok := actual[canonical(key)]
		if !ok {
			missing[key] = true
		} else if value == "" {
			empty = append(empty, key)
		}
	}
	var missingKeys []string
	for key := range missing {
		missingKeys = append(missingKeys, key)
	}
	slices.Sort(missingKeys)
	slices.Sort(empty)
	var failures []string
	if len(missingKeys) > 0 {
		failures = append(failures, fmt.Sprintf("missing keys (%s)", strings.Join(missingKeys, ", ")))
	}
	if len(empty) > 0 {
		failures = append(failures, fmt.Sprintf("empty keys (%s)", strings.Join(empty, ", ")))
	}
	if len(failures) > 0 {
		return fmt.Errorf("validation failed. %s", strings.Join(failures, ", "))
	}
	return nil
}

func newValidateCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	var source string
	command := action("validate", "Check required variables in the selected remote environment", cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		selected, err := appSelection(c, d, selection)
		if err != nil {
			return err
		}
		rules, err := loadRequirements(c, selected.Validation, source, !selection.noLocal)
		if err != nil {
			return err
		}
		if len(rules.required)+len(rules.nonEmpty) == 0 {
			return errors.New("no validation rules found. Configure validation or provide --requirements")
		}
		client, token, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		entries, err := appEntries(c, client, selected, true)
		if err != nil {
			return err
		}
		env, err := process.Environment(nil, entries, process.Filter{}, true, token)
		if err != nil {
			return err
		}
		if err := rules.check(env); err != nil {
			return err
		}
		return printText(c.OutOrStdout(), "Validation passed.\n")
	})
	selection.bind(command)
	command.Flags().StringVar(&source, "requirements", "", "Read required names from this dotenv template")
	return command
}

func newTemplateCommand(d dependencies) *cobra.Command {
	var selection selectionFlags
	var file string
	command := action("template", "Generate a dotenv template with names and empty values", cobra.NoArgs, func(c *cobra.Command, _ []string) error {
		selected, err := appSelection(c, d, selection)
		if err != nil {
			return err
		}
		client, _, err := d.secretsFor(c, selected)
		if err != nil {
			return err
		}
		entries, err := appEntries(c, client, selected, true)
		if err != nil {
			return err
		}
		names := make(map[string]string, len(entries))
		for _, entry := range entries {
			names[entry.Key] = ""
		}
		for _, keys := range [][]string{selected.Validation.Required, selected.Validation.NonEmpty} {
			for _, key := range keys {
				names[key] = ""
			}
		}
		data, err := dotenv.Render(names)
		if err != nil {
			return err
		}
		if file == "" || file == "-" {
			return printText(c.OutOrStdout(), "%s", data)
		}
		dest, err := dotenv.OpenDestination(file)
		if err != nil {
			return err
		}
		defer func() { _ = dest.Close() }()
		if dest.Exists() {
			return errors.New("template destination already exists")
		}
		return dest.Write(data)
	})
	selection.bind(command)
	command.Flags().StringVar(&file, "file", "", "Create a template file without overwriting")
	return command
}
