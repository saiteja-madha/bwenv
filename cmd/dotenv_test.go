package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDotenvDryRunDiffAndFailure(t *testing.T) {
	h, f := secretHarness(t)
	input := "APP=private-update\nNEW=private-new\n"
	for _, args := range [][]string{
		{"diff", "--file", "-", "--json"},
		{"push", "--file", "-", "--dry-run", "--prune"},
	} {
		out, err := invokeWithInput(h, input, args...)
		if err != nil || strings.Contains(out, "private") || !strings.Contains(out, "NEW") ||
			f.createKey != "" || f.editID != "" || f.deleteID != "" {
			t.Fatalf("preview = %q, %v", out, err)
		}
	}
	f.listID = ""
	if _, err := invokeWithInput(h, "APP=1\nAPP=2", "push", "--file", "-"); err == nil || f.listID != "" {
		t.Fatalf("invalid input reached remote: %v", err)
	}
	f.err = errors.New("private upstream error")
	if _, err := invokeWithInput(h, input, "push", "--file", "-", "--prune"); err == nil ||
		strings.Contains(err.Error(), "private") || f.deleteID != "" || !strings.Contains(err.Error(), "0 confirmed") {
		t.Fatalf("incorrect partial failure: %v", err)
	}
	f.err = nil
	if _, err := invokeWithInput(h, input, "push", "--file", "-"); err != nil || f.createKey != "site__NEW" ||
		f.editID != "one" || f.deleteID != "" {
		t.Fatalf("push: %v", err)
	}
	if _, err := invokeWithInput(h, "APP="+fixtureSecret, "push", "--file", "-", "--prune"); err != nil || f.deleteID != "six" {
		t.Fatalf("pruning did not target the app-only key: %v", err)
	}
}

func TestPullAndExportOwnership(t *testing.T) {
	h, _ := secretHarness(t)
	dir, err := filepath.EvalSymlinks(h.dir)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, ".env")
	if _, err := h.run(t, "pull"); err == nil {
		t.Fatal("pull inferred a plaintext destination")
	}
	if _, err := h.run(t, "pull", "--file", target); err != nil {
		t.Fatal(err)
	}
	h.prompt("no")
	if _, err := h.run(t, "pull", "--file", target); err == nil {
		t.Fatal("pull replaced a file without consent")
	}
	if _, err := h.run(t, "pull", "--file", target, "--overwrite"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(data), fixtureSecret) || strings.Contains(string(data), "TZ") {
		t.Fatalf("pull scope: %v", err)
	}
	out, err := h.run(t, "export", "--include-shared")
	if err != nil || !strings.Contains(out, `TZ="UTC"`) || !strings.Contains(out, fixtureSecret) || strings.Contains(out, "shared-value") {
		t.Fatalf("export scope: %v", err)
	}
}

func TestPushRejectsSymlinkedInputBeforeRemoteRead(t *testing.T) {
	h, f := secretHarness(t)
	target := filepath.Join(h.dir, "elsewhere")
	link := filepath.Join(h.dir, ".env")
	if err := os.WriteFile(target, []byte("APP=private-fixture\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlink creation unavailable")
	}
	if _, err := h.run(t, "push", "--file", link); err == nil || f.listID != "" {
		t.Fatalf("symlinked input reached remote: %v", err)
	}
}
