package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestFoundationCommands(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("BWS_ACCESS_TOKEN", "")
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"--help"}, "bwsenv"},
		{[]string{"--version"}, "bwsenv version "},
		{[]string{"version"}, "bwsenv " + Version},
		{[]string{"completion", "bash"}, "__start_bwsenv"},
	} {
		var output bytes.Buffer
		root := newRootCommand()
		root.SetOut(&output)
		root.SetArgs(test.args)
		if err := root.Execute(); err != nil || !strings.Contains(output.String(), test.want) {
			t.Fatalf("%v = %q, %v", test.args, output.String(), err)
		}
	}
}

func TestLegacySurfaceIsUnavailable(t *testing.T) {
	for _, args := range [][]string{
		{"apps"}, {"list", "--all"}, {"import"}, {"run"}, {"create"}, {"--access-token"},
	} {
		root := newRootCommand()
		root.SetArgs(args)
		if err := root.Execute(); err == nil {
			t.Errorf("%v unexpectedly accepted", args)
		}
	}
}

func TestTopLevelHelpGroups(t *testing.T) {
	h := newHarness(t)
	help, err := h.run(t, "--help")
	if err != nil {
		t.Fatal(err)
	}
	sections := []struct {
		heading  string
		commands []string
	}{
		{"Setup and configuration:", []string{"auth", "doctor", "init", "project", "setup", "status", "trust"}},
		{"Application environments:", []string{"app", "diff", "export", "get", "list", "pull", "push", "run", "set", "template", "unset", "validate"}},
		{"CLI utilities:", []string{"completion", "help", "version"}},
	}
	if strings.Contains(help, "Additional Commands:") {
		t.Fatalf("ungrouped commands in help:\n%s", help)
	}
	for _, section := range sections {
		_, after, found := strings.Cut(help, section.heading+"\n")
		if !found {
			t.Fatalf("missing help heading %q", section.heading)
		}
		block, _, _ := strings.Cut(after, "\n\n")
		for _, name := range section.commands {
			if !strings.Contains("\n"+block, "\n  "+name+" ") {
				t.Errorf("missing %q under %q", name, section.heading)
			}
		}
		help = after
	}
}
