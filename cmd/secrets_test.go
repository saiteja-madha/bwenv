package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bwsenv/internal/bws"
	"bwsenv/internal/process"

	"github.com/spf13/cobra"
)

const fixtureSecret = "fixture-secret-value"

type secretFixture struct {
	records                                    []bws.Secret
	listID, editID, deleteID, createKey, value string
	err                                        error
}

func (f *secretFixture) ListSecrets(_ context.Context, id string) ([]bws.Secret, error) {
	f.listID = id
	return f.records, nil
}

func (f *secretFixture) CreateSecret(_ context.Context, key, value, project, _ string) (bws.Secret, error) {
	f.createKey, f.value = key, value
	return bws.Secret{Key: key, Value: value, ProjectID: project}, f.err
}

func (f *secretFixture) EditSecret(_ context.Context, id string, req bws.EditRequest) (bws.Secret, error) {
	f.editID, f.value = id, *req.Value
	for _, record := range f.records {
		if record.ID == id {
			record.ProjectID, record.Value = fixtureID, f.value
			return record, f.err
		}
	}
	return bws.Secret{}, errors.New("fixture record missing")
}

func (f *secretFixture) DeleteSecrets(_ context.Context, ids []string) error {
	f.deleteID = ids[0]
	return f.err
}

func secretHarness(t *testing.T) (*harness, *secretFixture) {
	t.Helper()
	h := newHarness(t)
	f := &secretFixture{records: []bws.Secret{
		{ID: "one", Key: "site__APP", Value: fixtureSecret, Note: "private-note"},
		{ID: "two", Key: "shared__APP", Value: "shared-value"},
		{ID: "three", Key: "shared__TZ", Value: "UTC"},
		{ID: "four", Key: "other__SERVICE", Value: "other-value"},
		{ID: "five", Key: "unmanaged", Value: "unmanaged-value"},
		{ID: "six", Key: "site__bws_access_token", Value: "sensitive-alias"},
	}}
	h.env["BWS_ACCESS_TOKEN"] = testToken
	h.env["BWS_PROJECT_ID"] = fixtureID
	h.env["BWSENV_APP"] = "site"
	h.deps.secrets = func(options bws.Options) secretClient {
		if options.AccessToken != testToken || options.Region != "us" {
			t.Fatal("wrong resolved credential context")
		}
		return f
	}
	h.deps.readSecret = func(*cobra.Command) (string, error) { return fixtureSecret, nil }
	return h, f
}

func TestSecretReadVisibilityAndSharedPrecedence(t *testing.T) {
	h, f := secretHarness(t)
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"app", "list", "--json"}, `[{"app":"other","keys":1},{"app":"site","keys":2}]`},
		{[]string{"list", "--json", "--include-shared"}, `[{"key":"APP","source":"app"},{"key":"TZ","source":"shared"},{"key":"bws_access_token","source":"app"}]`},
		{[]string{"get", "APP", "--include-shared"}, fixtureSecret},
		{[]string{"get", "APP", "--shared", "--json"}, `{"key":"APP","source":"shared","value":"shared-value"}`},
		{[]string{"get", "TZ", "--include-shared"}, "UTC"},
	} {
		got, err := h.run(t, test.args...)
		if err != nil || strings.TrimSuffix(got, "\n") != test.want || f.listID != fixtureID {
			t.Fatalf("%v = %q, %v", test.args, got, err)
		}
	}
	if _, err := h.run(t, "get", "TZ"); err == nil {
		t.Fatal("shared value was included by default")
	}
	f.records = append(f.records, bws.Secret{ID: "duplicate", Key: "shared__APP", Value: "must-not-leak"})
	if _, err := h.run(t, "get", "APP", "--include-shared"); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate key was accepted: %v", err)
	}
}

func invokeWithInput(h *harness, input string, args ...string) (string, error) {
	root := rootCommand(h.deps)
	var output, diagnostics bytes.Buffer
	root.SetOut(&output)
	root.SetErr(&diagnostics)
	root.SetIn(strings.NewReader(input))
	root.SetArgs(args)
	err := root.Execute()
	return diagnostics.String() + output.String(), err
}

func TestSecretWritesAreExplicitAndSanitized(t *testing.T) {
	h, f := secretHarness(t)
	value := "--fixture\nline two\n"
	if _, err := invokeWithInput(h, value, "set", "TZ", "--stdin"); err != nil || f.createKey != "site__TZ" || f.value != value {
		t.Fatalf("application create: %v", err)
	}
	if _, err := h.run(t, "set", "APP", "--shared"); err != nil || f.editID != "two" || f.value != fixtureSecret {
		t.Fatalf("explicit shared edit: %v", err)
	}
	f.err = errors.New("unsafe upstream " + fixtureSecret)
	if _, err := invokeWithInput(h, "", "set", "APP", "--stdin"); err == nil || strings.Contains(err.Error(), fixtureSecret) || f.editID != "one" || f.value != "" {
		t.Fatalf("edit error or empty value handling: %v", err)
	}
	f.err = nil
	if _, err := invokeWithInput(h, "bad\x00value", "set", "APP", "--stdin"); err == nil {
		t.Fatal("NUL accepted")
	}
	h.prompt("no")
	if _, err := h.run(t, "unset", "APP"); err == nil || f.deleteID != "" {
		t.Fatal("delete without approval")
	}
	if _, err := h.run(t, "unset", "TZ", "--yes"); err == nil || f.deleteID != "" {
		t.Fatal("ordinary delete targeted shared")
	}
	if _, err := h.run(t, "unset", "TZ", "--shared", "--yes"); err != nil || f.deleteID != "three" {
		t.Fatalf("approved shared delete: %v", err)
	}
}

func TestRunDirectChild(t *testing.T) {
	h, f := secretHarness(t)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("BWS_ACCESS_TOKEN", testToken)
	t.Setenv("INHERITED_FIXTURE", "must-not-inherit")
	t.Setenv("TZ", "parent-value")
	args := []string{"run", "--include-shared", "--only", "APP", "--exclude", "TZ", "--clean",
		"--", os.Args[0], "-test.run=^TestAlphaThreeChild$", "--", "with spaces", "*;$X", wd}
	got, err := invokeWithInput(h, "from stdin", args...)
	var exit process.ExitError
	if !errors.As(err, &exit) || exit.Code != 27 || got != "child stderr\nfixture-secret-value:from stdin\n" {
		t.Fatalf("child result = %q, %v", got, err)
	}
	f.listID = ""
	if _, err := h.run(t, "run", "--", filepath.Join(t.TempDir(), "missing-command")); err == nil || f.listID != "" {
		t.Fatal("unresolvable command reached Bitwarden")
	}
	args[3] = "MISSING"
	if _, err := h.run(t, args...); err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("missing selection accepted: %v", err)
	}
}

func TestAlphaThreeChild(_ *testing.T) {
	separator := slices.Index(os.Args, "--")
	if separator < 0 {
		return
	}
	args := os.Args[separator+1:]
	if len(args) != 3 {
		os.Exit(99)
	}
	wd, _ := os.Getwd()
	data, _ := io.ReadAll(os.Stdin)
	if !slices.Equal(args[:2], []string{"with spaces", "*;$X"}) || wd != args[2] ||
		os.Getenv("BWS_ACCESS_TOKEN") != "" || os.Getenv("TZ") != "" ||
		os.Getenv("INHERITED_FIXTURE") != "" || os.Getenv("APP") != fixtureSecret {
		os.Exit(99)
	}
	fmt.Fprintln(os.Stderr, "child stderr")
	fmt.Printf("%s:%s\n", os.Getenv("APP"), data)
	os.Exit(27)
}
