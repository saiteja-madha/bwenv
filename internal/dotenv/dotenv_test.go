package dotenv

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLiteralRoundTrip(t *testing.T) {
	input := "# comment\r\nexport A = '  héllo  \r\nworld  ' # comment\r\nB=--flag # tail\r\nC=\r\nD=\"$(command) \\$NAME \\\\ \\\" \\t\"\r\nE=literal#hash\r\n"
	want := map[string]string{"A": "  héllo  \nworld  ", "B": "--flag", "C": "", "D": "$(command) $NAME \\ \" \t", "E": "literal#hash"}
	got, err := Parse(strings.NewReader(input))
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("parse = %#v, %v", got, err)
	}
	want["F"] = " spaced \r\n line \t" + "`literal`"
	data, err := Render(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err = Parse(bytes.NewReader(data))
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("round trip = %#v, %v", got, err)
	}
	for _, invalid := range []string{"A=private\nA=second", "A=private\x00", "A=\"private", "private line", "A=\"private\\q\""} {
		if _, err := Parse(strings.NewReader(invalid)); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("invalid input error = %v", err)
		}
	}
}

func TestDestinationNoClobberAndSymlinkSafety(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ".env")
	dest, err := OpenDestination(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dest.Close() }()
	if err := os.WriteFile(path, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := dest.Write([]byte("second")); err == nil {
		t.Fatal("a racing file was overwritten")
	}
	replace, err := OpenDestination(path)
	if err != nil || !replace.Exists() {
		t.Fatalf("existing destination: %v", err)
	}
	defer func() { _ = replace.Close() }()
	if err := replace.Write([]byte("replacement")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "replacement" {
		t.Fatalf("replacement result %q: %v", got, err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("file permissions: %v, %v", info, err)
		}
		link := filepath.Join(dir, "link")
		if err := os.Symlink(path, link); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenDestination(link); err == nil {
			t.Fatal("symlinked target accepted")
		}
		dirlink := filepath.Join(dir, "dirlink")
		if err := os.Symlink(dir, dirlink); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenDestination(filepath.Join(dirlink, ".env")); err == nil {
			t.Fatal("symlinked parent accepted")
		}
	}
}
