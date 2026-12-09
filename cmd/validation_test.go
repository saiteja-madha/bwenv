package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bwsenv/internal/bws"
	"bwsenv/internal/config"
)

func TestValidationAndTemplateVisibility(t *testing.T) {
	h, f := secretHarness(t)
	f.records = append(f.records, bws.Secret{Key: "site__EMPTY", Value: ""})
	dir, err := filepath.EvalSymlinks(h.dir)
	if err != nil {
		t.Fatal(err)
	}
	sample := filepath.Join(dir, ".env.example")
	if err := os.WriteFile(sample, []byte("APP=private-placeholder\nMISSING=\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := h.run(t, "validate", "--requirements", sample)
	if err == nil || !strings.Contains(err.Error(), "missing keys (MISSING)") || strings.Contains(err.Error()+out, "private-placeholder") {
		t.Fatalf("unexpected validation result: %v", err)
	}
	target := filepath.Join(dir, "generated")
	out, err = h.run(t, "template", "--file", target)
	if err != nil || out != "" {
		t.Fatalf("template command: %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(data), `APP=""`) || strings.Contains(string(data), fixtureSecret) {
		t.Fatalf("template leaked a value or lacked a name: %v", err)
	}
	if _, err := h.run(t, "template", "--file", target); err == nil {
		t.Fatal("template replaced existing file")
	}
}

func TestRuntimeValidationAndSelectiveOverride(t *testing.T) {
	h, _ := secretHarness(t)
	args := []string{"run", "--only", "APP", "--requirements", "-", "--clean", "--",
		os.Args[0], "-test.run=^TestAlphaThreeChild$", "--"}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	args = append(args, "with spaces", "*;$X", wd)
	if out, err := invokeWithInput(h, "APP=\nMISSING=\n", args...); err == nil ||
		!strings.Contains(err.Error(), "missing keys (MISSING)") || out != "" {
		t.Fatalf("validation did not stop the child: %q, %v", out, err)
	}
	args = append([]string{"run", "--validate-selected"}, args[1:]...)
	if out, err := invokeWithInput(h, "APP=\nMISSING=\n", args...); err == nil || !strings.Contains(out, "child stderr") {
		t.Fatalf("selected validation did not launch the child: %q, %v", out, err)
	}
	if err := (requirements{nonEmpty: []string{"EMPTY"}}).check([]string{"EMPTY="}); err == nil ||
		!strings.Contains(err.Error(), "empty keys (EMPTY)") {
		t.Fatalf("empty value was not diagnosed: %v", err)
	}
}

func TestConfiguredRequirementsAreEnforcedBeforeChildStart(t *testing.T) {
	h, _ := secretHarness(t)
	if err := h.store.Update(func(g *config.Global) error {
		g.Credentials["machine"] = config.Credential{Region: "us"}
		g.Projects["dev"] = config.Project{ID: fixtureID, Credential: "machine"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	snapshot, err := config.CreateLocal(h.dir, config.Local{
		Version: config.Version, App: "site", Project: "dev",
		Dotenv:     config.Dotenv{File: ".env"},
		Validation: config.Validation{Required: []string{"MISSING"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := saveTrust(h.store, snapshot); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.dir, ".env"), []byte("malformed fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := h.run(t, "run", "--clean", "--", os.Args[0])
	if err == nil || !strings.Contains(err.Error(), "missing keys (MISSING)") || out != "" {
		t.Fatalf("configured validation did not fail before execution: %q, %v", out, err)
	}
}
