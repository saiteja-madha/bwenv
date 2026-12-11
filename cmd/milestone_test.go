package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bwsenv/internal/bws"
	"bwsenv/internal/config"
	"bwsenv/internal/credential"

	"github.com/spf13/cobra"
)

const (
	fixtureID = "e325ea69-a3ab-4dff-836f-b02e013fe530"
	secondID  = "e325ea69-a3ab-4dff-836f-b02e013fe531"
	testToken = "fixture-machine-token"
)

type fakeKeychain struct {
	values              map[string]string
	read, write, remove int
	failure             error
}

func (f *fakeKeychain) Get(alias string) (string, error) {
	f.read++
	if f.failure != nil {
		return "", f.failure
	}
	if value, ok := f.values[alias]; ok {
		return value, nil
	}
	return "", credential.ErrMissing
}

func (f *fakeKeychain) Set(alias, token string) error {
	f.write++
	if f.failure != nil {
		return f.failure
	}
	f.values[alias] = token
	return nil
}

func (f *fakeKeychain) Delete(alias string) error {
	f.remove++
	delete(f.values, alias)
	return f.failure
}

type fakePrompt struct{ answers []string }

func (f *fakePrompt) line(string) (string, error) {
	if len(f.answers) == 0 {
		return "", errors.New("fixture ran out of responses")
	}
	answer := f.answers[0]
	f.answers = f.answers[1:]
	return answer, nil
}

func (*fakePrompt) password() (string, error) { return testToken, nil }

type harness struct {
	deps     dependencies
	dir      string
	store    config.Store
	keychain *fakeKeychain
	env      map[string]string
	calls    []bws.Options
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{
		dir: t.TempDir(), store: config.Store{Path: filepath.Join(t.TempDir(), "config.toml")},
		keychain: &fakeKeychain{values: make(map[string]string)}, env: make(map[string]string),
	}
	h.deps = dependencies{
		store:    func() (config.Store, error) { return h.store, nil },
		cwd:      func() (string, error) { return h.dir, nil },
		env:      func(key string) string { return h.env[key] },
		keychain: h.keychain,
		checkBWS: func(context.Context) error { return nil },
		projects: func(_ context.Context, options bws.Options) ([]bws.Project, error) {
			h.calls = append(h.calls, options)
			return []bws.Project{{ID: fixtureID, Name: "Development"}, {ID: secondID, Name: "Homelab"}}, nil
		},
	}
	return h
}

func (h *harness) prompt(answers ...string) {
	h.deps.prompt = func(*cobra.Command) (prompter, error) { return &fakePrompt{answers}, nil }
}

func (h *harness) run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := rootCommand(h.deps)
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetErr(&output)
	root.SetArgs(args)
	err := root.Execute()
	if strings.Contains(output.String(), testToken) || (err != nil && strings.Contains(err.Error(), testToken)) {
		t.Fatal("machine token retained in output or error")
	}
	return output.String(), err
}

func TestSetupInitAndTrust(t *testing.T) {
	h := newHarness(t)
	h.prompt("eu", "1,2", "dev", "lab", "yes", "machine")
	if out, err := h.run(t, "setup"); err != nil || !strings.Contains(out, "Development") || h.keychain.values["machine"] != testToken {
		t.Fatalf("setup: %q, %v", out, err)
	}
	data, err := os.ReadFile(h.store.Path)
	if err != nil || bytes.Contains(data, []byte(testToken)) {
		t.Fatal("setup failed to save non-secret metadata")
	}
	if len(h.calls) != 1 || h.calls[0].Region != "eu" {
		t.Fatalf("unexpected discovery call count or region")
	}

	dotenv := filepath.Join(h.dir, ".env.local")
	if err := os.WriteFile(dotenv, []byte("FROM_FIXTURE=untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.prompt("lab", "example", "", ".env.local")
	if out, err := h.run(t, "init"); err != nil || !strings.Contains(out, "Created and trusted") {
		t.Fatalf("init: %q, %v", out, err)
	}
	if out, err := h.run(t, "status", "--json"); err != nil {
		t.Fatal(err)
	} else {
		var got config.Context
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.ProjectID != secondID || got.App != "example" ||
			got.IncludeShared || got.Dotenv != ".env.local" || got.Source["project"] != "local" {
			t.Fatalf("wrong status: %q, %v", out, err)
		}
	}
	path := filepath.Join(h.dir, config.LocalName)
	local, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(t, "init"); err == nil {
		t.Fatal("init overwrote an existing file")
	}
	if data, err := os.ReadFile(dotenv); err != nil || string(data) != "FROM_FIXTURE=untouched" {
		t.Fatal("init touched dotenv contents")
	}
	if err := os.WriteFile(path, append(local, []byte("\n# configuration changed\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(t, "doctor"); err == nil || !strings.Contains(err.Error(), "untrusted") ||
		len(h.calls) != 1 || h.keychain.read != 1 {
		t.Fatalf("untrusted config reached authentication: %v", err)
	}
	if _, err := h.run(t, "trust"); err != nil {
		t.Fatal(err)
	}
	if out, err := h.run(t, "doctor"); err != nil || !strings.Contains(out, "checks passed") || len(h.calls) != 2 {
		t.Fatalf("doctor trusted config: %q, %v", out, err)
	}
}

func TestHeadlessAuthenticationAndProjectAccess(t *testing.T) {
	h := newHarness(t)
	h.env["BWS_ACCESS_TOKEN"] = testToken
	h.env["BWS_PROJECT_ID"] = fixtureID
	h.env["BWSENV_REGION"] = "eu"
	h.keychain.failure = credential.ErrUnavailable
	if out, err := h.run(t, "doctor", "--no-local"); err != nil || !strings.Contains(out, "environment credential") {
		t.Fatalf("headless doctor: %q, %v", out, err)
	}
	if h.keychain.read != 0 || len(h.calls) != 1 || h.calls[0].AccessToken != testToken || h.calls[0].Region != "eu" {
		t.Fatal("headless credential path was not isolated from keychain")
	}
	if _, err := h.run(t, "doctor", "--no-local", "--project-id", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"); err == nil || !strings.Contains(err.Error(), "cannot access") {
		t.Fatalf("missing project access: %v", err)
	}
	if _, err := os.Stat(h.store.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("diagnostic wrote global config: %v", err)
	}
}

func TestKeychainUnavailableAndLocalMappings(t *testing.T) {
	h := newHarness(t)
	h.keychain.failure = credential.ErrUnavailable
	h.prompt("us", "1", "dev", "yes", "machine")
	if _, err := h.run(t, "setup"); err == nil || !strings.Contains(err.Error(), "BWS_ACCESS_TOKEN") {
		t.Fatalf("setup keychain failure: %v", err)
	}
	if _, err := os.Stat(h.store.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed setup persisted metadata: %v", err)
	}
	h.prompt("us", "1", "dev", "no")
	if _, err := h.run(t, "setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(t, "doctor"); err == nil || !strings.Contains(err.Error(), "BWS_ACCESS_TOKEN") {
		t.Fatalf("doctor keychain failure: %v", err)
	}
	h.keychain.failure = nil
	h.prompt()
	if _, err := h.run(t, "auth", "add", "machine"); err != nil || h.keychain.write != 1 {
		t.Fatalf("auth add: %v", err)
	}
	if _, err := h.run(t, "project", "add", "lab", "--id", secondID, "--credential", "machine", "--default"); err != nil {
		t.Fatal(err)
	}
	if out, err := h.run(t, "project", "list", "--json"); err != nil || !strings.Contains(out, secondID) {
		t.Fatalf("project list: %q, %v", out, err)
	}
	if _, err := h.run(t, "auth", "remove", "machine"); err != nil || h.keychain.remove != 1 {
		t.Fatalf("auth remove: %v", err)
	}
	if _, err := h.run(t, "project", "remove", "lab"); err != nil {
		t.Fatal(err)
	}
	if g, err := h.store.Load(); err != nil || len(g.Projects) != 1 || g.DefaultProject != "" || len(h.calls) != 3 {
		t.Fatalf("local changes modified remote state: %#v, %v", g, err)
	}
}

func TestOnlyValidatedContextReachesDiscovery(t *testing.T) {
	h := newHarness(t)
	h.env["BWS_ACCESS_TOKEN"] = testToken
	h.env["BWS_PROJECT_ID"] = fixtureID
	h.deps.projects = func(context.Context, bws.Options) ([]bws.Project, error) {
		return nil, errors.New("unsafe upstream response " + testToken)
	}
	if _, err := h.run(t, "doctor", "--no-local"); err == nil || !strings.Contains(err.Error(), "cannot authenticate") {
		t.Fatalf("unexpected discovery failure: %v", err)
	}
	h.env["BWS_ACCESS_TOKEN"] = "bad\x00" + testToken
	h.deps.projects = func(context.Context, bws.Options) ([]bws.Project, error) {
		t.Fatal("invalid token reached discovery")
		return nil, nil
	}
	if _, err := h.run(t, "doctor", "--no-local"); err == nil || !strings.Contains(err.Error(), "invalid or empty machine token") {
		t.Fatalf("unexpected token validation error: %v", err)
	}
	h.deps.checkBWS = func(context.Context) error { return errors.New("incompatible bws version") }
	if _, err := h.run(t, "doctor", "--no-local"); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatalf("unexpected dependency error: %v", err)
	}
}

func TestAuthAddRespectsExistingRegion(t *testing.T) {
	h := newHarness(t)
	h.prompt("eu", "1", "dev", "yes", "machine")
	if _, err := h.run(t, "setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(t, "auth", "remove", "machine"); err != nil {
		t.Fatal(err)
	}
	h.prompt()
	if _, err := h.run(t, "auth", "add", "machine", "--region", "us"); err == nil || len(h.calls) != 1 {
		t.Fatalf("conflicting credential routing reached discovery: %v", err)
	}
	if _, err := h.run(t, "auth", "add", "machine"); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 2 || h.calls[1].Region != "eu" {
		t.Fatal("existing credential resolved to the wrong region")
	}
	if _, err := h.run(t, "auth", "status"); err != nil {
		t.Fatal(err)
	}
	if out, err := h.run(t, "auth", "list", "--json"); err != nil || !strings.Contains(out, "machine") {
		t.Fatalf("auth list: %q, %v", out, err)
	}
}
