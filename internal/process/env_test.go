package process

import (
	"slices"
	"strings"
	"testing"

	"bwsenv/internal/bws"
	"bwsenv/internal/environment"
)

func entry(key, value string) environment.Entry {
	return environment.Entry{Secret: bws.Secret{Key: key, Value: value}}
}

func TestEnvironmentFilteringAndWindowsCollisions(t *testing.T) {
	filter, err := ParseFilter("APP", "TZ")
	if err != nil {
		t.Fatal(err)
	}
	base := []string{"SYSTEMROOT=root", "TZ=parent", "App=old", "FULL_TOKEN=fixture-token", "bWs_AcCeSs_ToKeN=unused"}
	entries := []environment.Entry{entry("APP", "value"), entry("TZ", "remote"), entry("BWS_ACCESS_TOKEN", "fake")}
	got, err := buildEnvironment(base, entries, filter, false, "fixture-token", true)
	if err != nil || !slices.Equal(got, []string{"APP=value", "SYSTEMROOT=root", "TZ=parent"}) {
		t.Fatalf("inherited overlay: %v, %v", got, err)
	}
	got, err = buildEnvironment(base, entries, filter, true, "fixture-token", true)
	if err != nil || !slices.Equal(got, []string{"APP=value", "SYSTEMROOT=root"}) {
		t.Fatalf("clean overlay: %v, %v", got, err)
	}
	entries = append(entries, entry("app", "collision"))
	if _, err := buildEnvironment(base, entries, Filter{}, false, "", true); err == nil || !strings.Contains(err.Error(), "collision") {
		t.Fatalf("Windows collisions: %v", err)
	}
	if _, err := buildEnvironment(base, entries, Filter{}, true, "", false); err != nil {
		t.Fatalf("POSIX case-sensitive overlay: %v", err)
	}
	for _, spec := range []string{"MISSING", "BWS_ACCESS_TOKEN"} {
		filter, err := ParseFilter(spec, "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := buildEnvironment(nil, entries, filter, true, "", false); err == nil {
			t.Fatalf("accepted unavailable key %s", spec)
		}
	}
}

func TestEnvironmentRejectsSelectedStartupKeys(t *testing.T) {
	for _, key := range []string{"NODE_OPTIONS", "bash_env", "ENV", "LD_PRELOAD", "DYLD_LIBRARY_PATH"} {
		entries := []environment.Entry{entry(key, "fixture")}
		if _, err := buildEnvironment(nil, entries, Filter{}, false, "", false); err == nil {
			t.Errorf("accepted startup key %s", key)
		}
		filter := Filter{Exclude: map[string]bool{key: true}}
		if got, err := buildEnvironment(nil, entries, filter, false, "", false); err != nil || len(got) != 0 {
			t.Errorf("excluding %s: got %v, %v", key, got, err)
		}
	}
}
