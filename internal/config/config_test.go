package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const uuid = "e325ea69-a3ab-4dff-836f-b02e013fe530"

func storeFixture(t *testing.T) Store {
	t.Helper()
	return Store{Path: filepath.Join(t.TempDir(), "config.toml")}
}

func TestGlobalAndLocalRoundTrip(t *testing.T) {
	store := storeFixture(t)
	if g, err := store.Load(); err != nil || len(g.Projects) != 0 {
		t.Fatalf("empty global configuration: %+v, %v", g, err)
	}
	err := store.Update(func(g *Global) error {
		g.Credentials["dev-machine"] = Credential{"eu"}
		g.Projects["dev"] = Project{ID: uuid, Credential: "dev-machine"}
		g.DefaultProject = "dev"
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if g, err := store.Load(); err != nil || g.Projects["dev"].ID != uuid || g.Credentials["dev-machine"].Region != "eu" {
		t.Fatalf("global round trip = %+v, %v", g, err)
	}

	dir := t.TempDir()
	local := Local{Version: Version, Project: "dev", App: "example-app", Dotenv: Dotenv{File: "config/.env.local"},
		Validation: Validation{Required: []string{"API_KEY"}, NonEmpty: []string{"API_KEY"}}}
	snapshot, err := CreateLocal(dir, local)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := ReadLocal(dir)
	if err != nil || loaded.Digest != snapshot.Digest || loaded.Location != snapshot.Location || loaded.Config.Dotenv.File != local.Dotenv.File {
		t.Fatalf("local round trip = %+v, %v", loaded, err)
	}
	if _, err := CreateLocal(dir, local); err == nil {
		t.Fatal("local config overwrite accepted")
	}
	if runtime.GOOS != "windows" {
		for _, path := range []string{store.Path, filepath.Join(dir, LocalName)} {
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("unsafe mode for %s: %v, %v", path, info, err)
			}
		}
	}
}

func TestStrictConfigurationErrorsDoNotEchoValues(t *testing.T) {
	cases := []struct {
		name, body string
		local      bool
	}{
		{"global unknown", "version = 1\ntoken = 'private-fixture'\n", false},
		{"global duplicate", "version = 1\nversion = 1\n", false},
		{"global schema", "version = 2\n", false},
		{"invalid credential reference", "version=1\n[projects.dev]\nid='" + uuid + "'\ncredential='private-fixture'\n", false},
		{"local server routing", "version=1\nproject='dev'\napp='site'\nserver_url='private-fixture'\n", true},
		{"local reserved app", "version=1\nproject='dev'\napp='shared'\n", true},
		{"local escape", "version=1\nproject='dev'\napp='site'\n[dotenv]\nfile='../.env'\n", true},
		{"local duplicate keys", "version=1\nproject='dev'\napp='site'\n[validation]\nrequired=['KEY','KEY']\n", true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			store := storeFixture(t)
			path := store.Path
			dir := filepath.Dir(path)
			if test.local {
				path = filepath.Join(dir, LocalName)
			}
			if err := os.WriteFile(path, []byte(test.body), 0o600); err != nil {
				t.Fatal(err)
			}
			var err error
			if test.local {
				_, err = ReadLocal(dir)
			} else {
				_, err = store.Load()
			}
			if err == nil || strings.Contains(err.Error(), "private-fixture") {
				t.Fatalf("expected a safe validation error, got %v", err)
			}
		})
	}
}

func TestTrustAndResolution(t *testing.T) {
	local, err := CreateLocal(t.TempDir(), Local{Version: 1, Project: "repo", App: "from-repo", IncludeShared: true})
	if err != nil {
		t.Fatal(err)
	}
	g := Global{
		Version: 1, DefaultProject: "default",
		Projects:    map[string]Project{"default": {ID: uuid, Credential: "us"}, "repo": {ID: uuid, Credential: "eu"}},
		Credentials: map[string]Credential{"us": {"us"}, "eu": {"eu"}},
		Trust:       map[string]string{},
	}
	if _, err := Resolve(g, local, Selection{}, Selection{}); err == nil {
		t.Fatal("untrusted configuration accepted")
	}
	g.Trust[local.Location] = local.Digest
	selected, err := Resolve(g, local, Selection{}, Selection{})
	if err != nil || selected.Project != "repo" || selected.Region != "eu" || !selected.IncludeShared || selected.Source["app"] != "local" {
		t.Fatalf("trusted local selection = %+v, %v", selected, err)
	}
	disabled := false
	selected, err = Resolve(g, local,
		Selection{ProjectID: uuid, App: "from-cli", IncludeShared: &disabled, Region: "us"},
		Selection{Project: "repo", App: "from-env", Region: "eu"})
	if err != nil || selected.ProjectID != uuid || selected.Credential != "" || selected.App != "from-cli" ||
		selected.IncludeShared || selected.Source["project"] != "cli" || selected.Region != "us" {
		t.Fatalf("CLI precedence = %+v, %v", selected, err)
	}
	selected, err = Resolve(g, local, Selection{}, Selection{Project: "default"})
	if err != nil || selected.Project != "default" || selected.Region != "us" || selected.Source["project"] != "environment" {
		t.Fatalf("environment precedence = %+v, %v", selected, err)
	}
	if _, err := Resolve(g, local, Selection{Region: "us"}, Selection{}); err == nil {
		t.Fatal("conflicting credential routing accepted")
	}
	if _, err := Resolve(g, local, Selection{Project: "repo", ProjectID: uuid}, Selection{}); err == nil {
		t.Fatal("conflicting project identifiers accepted")
	}
	local.Digest = "changed"
	if _, err := Resolve(g, local, Selection{}, Selection{}); err == nil {
		t.Fatal("edited configuration inherited trust")
	}
}

func TestUpdateLockAndRollback(t *testing.T) {
	store := storeFixture(t)
	if err := store.WithLock(func() error {
		contended := store.Update(func(*Global) error {
			t.Fatal("contended update entered critical section")
			return nil
		})
		if contended == nil {
			return errors.New("contended update was accepted")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	rolledBack := false
	err := store.UpdateWithRollback(func(g *Global) error {
		g.DefaultProject = "unmapped"
		return nil
	}, func() error {
		rolledBack = true
		return nil
	})
	if err == nil || !rolledBack {
		t.Fatalf("invalid update was not rolled back: %v", err)
	}
	if _, err := os.Stat(store.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid metadata was persisted: %v", err)
	}
}
