package cmd

import (
	"strings"
	"testing"
)

func TestSetupReusesSelectedKeychainAccessToken(t *testing.T) {
	h := newHarness(t)
	h.prompt("us", "1", "", "yes", "")
	if _, err := h.run(t, "setup"); err != nil {
		t.Fatal(err)
	}

	h.env["BWS_ACCESS_TOKEN"] = "environment-token"
	h.prompt("1", "1", "")
	out, err := h.run(t, "setup")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"development (OS keychain)", "already connected as development",
		"Use BWS_ACCESS_TOKEN from the environment", "BWS_ACCESS_TOKEN is set and overrides"} {
		if !strings.Contains(out, text) {
			t.Errorf("missing %q in %q", text, out)
		}
	}
	g, err := h.store.Load()
	if err != nil || len(g.Projects) != 2 || g.Projects["homelab"].Credential != "development" ||
		g.DefaultProject != "development" || h.keychain.write != 1 || h.calls[1].AccessToken != testToken {
		t.Fatalf("unexpected setup state: %#v, %v", g, err)
	}

	h.prompt("1")
	if _, err := h.run(t, "setup"); err == nil || !strings.Contains(err.Error(), "already connected") {
		t.Fatalf("setup should stop when every accessible project is connected: %v", err)
	}
}

func TestSetupWithoutSavingAccessToken(t *testing.T) {
	h := newHarness(t)
	h.prompt("eu", "1", "", "no")
	if out, err := h.run(t, "setup"); err != nil || !strings.Contains(out, "Supply BWS_ACCESS_TOKEN") {
		t.Fatalf("setup: %q, %v", out, err)
	}
	g, err := h.store.Load()
	mapping := g.Projects["development"]
	if err != nil || mapping.Region != "eu" || mapping.Credential != "" || len(g.Credentials) != 0 || h.keychain.write != 0 {
		t.Fatalf("unexpected external access token mapping: %#v, %v", g, err)
	}

	h.env["BWS_ACCESS_TOKEN"] = testToken
	if _, err := h.run(t, "doctor", "--no-local"); err != nil || h.calls[1].Region != "eu" {
		t.Fatalf("doctor didn't use the saved project region: %v", err)
	}
	if _, err := h.run(t, "doctor", "--region", "us"); err == nil || !strings.Contains(err.Error(), "conflicts") {
		t.Fatalf("doctor accepted conflicting region: %v", err)
	}

	h.env["BWSENV_REGION"] = "eu"
	h.prompt("1", "", "1", "")
	if _, err := h.run(t, "setup"); err != nil {
		t.Fatal(err)
	}
	g, err = h.store.Load()
	mapping = g.Projects["homelab"]
	if err != nil || mapping.Region != "eu" || mapping.Credential != "" || g.DefaultProject != "development" ||
		h.calls[2].AccessToken != testToken || h.calls[2].Region != "eu" || h.keychain.read != 0 {
		t.Fatalf("unexpected environment setup state: %#v, %v", g, err)
	}
}
