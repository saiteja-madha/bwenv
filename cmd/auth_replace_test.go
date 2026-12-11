package cmd

import (
	"context"
	"strings"
	"testing"

	"bwsenv/internal/bws"
	"bwsenv/internal/config"
)

func TestAuthReplace(t *testing.T) {
	const original = "original-keychain-value"
	for _, tc := range []struct {
		name      string
		hideLab   bool
		confirm   string
		wantError string
		updated   bool
	}{
		{name: "replace", confirm: "yes", updated: true},
		{name: "decline", confirm: "no"},
		{name: "missing project", hideLab: true, wantError: "could not discover these linked projects: lab"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			if err := h.store.Update(func(g *config.Global) error {
				g.Credentials["engineering"] = config.Credential{Region: "eu"}
				g.Projects["dev"] = config.Project{ID: fixtureID, Credential: "engineering"}
				g.Projects["lab"] = config.Project{ID: secondID, Credential: "engineering"}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			h.keychain.values["engineering"] = original
			h.env["BWS_ACCESS_TOKEN"] = "environment-token"
			h.deps.projects = func(_ context.Context, options bws.Options) ([]bws.Project, error) {
				if options.AccessToken != testToken || options.Region != "eu" {
					t.Fatal("discovery used the wrong access token or region")
				}
				projects := []bws.Project{{ID: strings.ToUpper(fixtureID)}}
				if !tc.hideLab {
					projects = append(projects, bws.Project{ID: secondID})
				}
				return projects, nil
			}
			h.prompt(tc.confirm)
			out, err := h.run(t, "auth", "replace", "engineering")
			if tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("replace: %q, %v", out, err)
			}
			if !strings.Contains(out, "engineering: dev, lab") || strings.Contains(out, original) {
				t.Fatalf("unexpected affected-project output: %q", out)
			}
			want, writes := original, 0
			if tc.updated {
				want, writes = testToken, 1
			}
			if h.keychain.values["engineering"] != want || h.keychain.write != writes {
				t.Fatal("unexpected saved access token or number of writes")
			}
		})
	}
}
