package bws

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCheckDependencyUsesNoCredentials(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake executable is a POSIX shell script")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "bws")
	t.Setenv("PATH", dir)
	t.Setenv("BWS_ACCESS_TOKEN", "private-fixture")
	t.Setenv("BWS_SERVER_URL", "https://ignored.example.test")
	ctx := context.Background()
	if err := CheckDependency(ctx); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing dependency: %v", err)
	}
	const script = "#!/bin/sh\n[ \"$1\" = --version ] && [ -z \"$BWS_ACCESS_TOKEN$BWS_SERVER_URL\" ] || exit 9\nprintf '%s\\n' "
	for _, test := range []struct{ version, wantErr string }{
		{"bws 2.1.0", ""},
		{"bws 2.0.0", "incompatible"},
		{"bws 3.1.0", "incompatible"},
		{"private-fixture", "incompatible"},
	} {
		if err := os.WriteFile(path, []byte(script+"'"+test.version+"'\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		err := CheckDependency(ctx)
		if test.wantErr == "" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), test.wantErr) || strings.Contains(err.Error(), "private-fixture") {
			t.Fatalf("unsafe or unexpected dependency error: %v", err)
		}
	}
}
