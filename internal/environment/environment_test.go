package environment

import (
	"strings"
	"testing"

	"bwsenv/internal/bws"
)

func fixture() []bws.Secret {
	return []bws.Secret{
		{ID: "app-db", Key: "photos__DATABASE_URL", Value: "app-db"},
		{ID: "app-port", Key: "photos__PORT", Value: "8080"},
		{ID: "shared-db", Key: "shared__DATABASE_URL", Value: "shared-db"},
		{ID: "shared-log", Key: "shared__LOG_LEVEL", Value: "info"},
		{ID: "other", Key: "wiki__TOKEN", Value: "ignored"},
	}
}

func TestFullKeyValidation(t *testing.T) {
	valid := []struct{ app, key string }{{"photos", "API_KEY"}, {"home-assistant", "PORT"}, {"app-v2", "_TOKEN"}, {"9app", "A__B"}}
	for _, tt := range valid {
		if _, err := FullKey(tt.app, tt.key); err != nil {
			t.Errorf("FullKey(%q, %q): %v", tt.app, tt.key, err)
		}
	}
	invalid := []struct{ app, key string }{{"", "KEY"}, {"bad__app", "KEY"}, {"bad_app", "KEY"}, {"app.v2", "KEY"}, {"App", "KEY"}, {"shared", "KEY"}, {"bad app", "KEY"}, {"app", ""}, {"app", "1KEY"}, {"app", "BAD-KEY"}}
	for _, tt := range invalid {
		if _, err := FullKey(tt.app, tt.key); err == nil {
			t.Errorf("FullKey(%q, %q) unexpectedly succeeded", tt.app, tt.key)
		}
	}
}

func TestMergeSharedWithAppPrecedence(t *testing.T) {
	entries, err := Merge(fixture(), "photos", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("got %d entries: %#v", len(entries), entries)
	}
	if entries[0].Key != "DATABASE_URL" || entries[0].Value != "app-db" || entries[0].Source != "app" {
		t.Fatalf("app value did not override shared: %#v", entries[0])
	}
	if entries[1].Key != "LOG_LEVEL" || entries[1].Source != "shared" || entries[2].Key != "PORT" {
		t.Fatalf("unexpected sorted merge: %#v", entries)
	}
}

func TestSharedIsReservedForExplicitOperations(t *testing.T) {
	if _, err := Merge(fixture(), "shared", true); err == nil {
		t.Fatal("shared accepted as an application")
	}
	stored, err := FullSharedKey("_TOKEN")
	if err != nil || stored != "shared___TOKEN" {
		t.Fatalf("shared storage key = %q, error = %v", stored, err)
	}
	for _, app := range []string{"photos", "app-v2", "9app"} {
		for _, key := range []string{"KEY", "_KEY", "A__B"} {
			stored, err := FullKey(app, key)
			if err != nil {
				t.Fatal(err)
			}
			namespace, parsed, ok := ParseStoredKey(stored)
			if !ok || namespace != app || parsed != key {
				t.Fatalf("unexpected parse of %q: %q, %q, %t", stored, namespace, parsed, ok)
			}
		}
	}
	for _, stored := range []string{"KEY", "Upper__KEY", "old_name__KEY", "app__bad-key", "app__"} {
		if _, _, ok := ParseStoredKey(stored); ok {
			t.Fatalf("invalid stored key accepted: %q", stored)
		}
	}
}

func TestCollectAppsRejectsDuplicates(t *testing.T) {
	records, err := CollectApps(append(fixture(), bws.Secret{Key: "unmanaged"}), false)
	if err != nil || len(records) != 2 || records[0] != (AppRecord{App: "photos", Keys: 2}) {
		t.Fatalf("unexpected app records: %v, %v", records, err)
	}
	if _, err := CollectApps(append(fixture(), bws.Secret{Key: "photos__PORT"}), false); err == nil {
		t.Fatal("ambiguous app key accepted")
	}
}

func TestGetFallsBackToShared(t *testing.T) {
	entry, err := Get(fixture(), "photos", "LOG_LEVEL", true)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Source != "shared" || entry.Value != "info" {
		t.Fatalf("unexpected shared fallback: %#v", entry)
	}
}

func TestDuplicateSourceIsRejected(t *testing.T) {
	secrets := append(fixture(), bws.Secret{ID: "duplicate", Key: "photos__PORT", Value: "9090"})
	_, err := Merge(secrets, "photos", false)
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestMalformedStoredKeyIsRejected(t *testing.T) {
	_, err := Merge([]bws.Secret{{ID: "bad", Key: "photos__BAD-KEY"}}, "photos", false)
	if err == nil || !strings.Contains(err.Error(), "invalid environment key") {
		t.Fatalf("expected invalid key error, got %v", err)
	}
}
