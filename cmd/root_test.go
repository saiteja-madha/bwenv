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
