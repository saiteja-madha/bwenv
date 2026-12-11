package bws

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type invocation struct {
	Args   []string
	Config string
	Env    []string
}

func fixtureClient(t *testing.T, options Options, output string, trace *strings.Builder) (*Client, func() invocation) {
	t.Helper()
	capture := filepath.Join(t.TempDir(), "invocation.json")
	t.Setenv("BWSENV_HELPER_CAPTURE", capture)
	t.Setenv("BWSENV_HELPER_STDOUT", output)
	client := NewClient(options, nil)
	if trace != nil {
		client.trace = trace
	}
	client.command = func(ctx context.Context, _ string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, os.Args[0], append([]string{"-test.run=^TestBWSHelperProcess$", "--"}, args...)...)
	}
	return client, func() invocation {
		t.Helper()
		data, err := os.ReadFile(capture)
		if err != nil {
			t.Fatal(err)
		}
		var got invocation
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Args) < 8 {
			t.Fatalf("missing global args: %v", got.Args)
		}
		prefix := []string{"--config-file", got.Args[1], "--profile", "bwsenv", "--output", "json", "--color", "no"}
		if !slices.Equal(got.Args[:8], prefix) {
			t.Fatalf("global args = %v", got.Args[:8])
		}
		if _, err := os.Stat(got.Args[1]); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("temporary config remains: %v", err)
		}
		got.Args = got.Args[8:]
		return got
	}
}

func TestBWSHelperProcess(t *testing.T) {
	capture := os.Getenv("BWSENV_HELPER_CAPTURE")
	if capture == "" {
		return
	}
	if os.Getenv("BWSENV_HELPER_BLOCK") == "1" {
		time.Sleep(10 * time.Second)
	}
	args := os.Args[3:]
	config, err := os.ReadFile(args[1])
	if err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, pair := range os.Environ() {
		if strings.HasPrefix(strings.ToUpper(pair), "BWS_") {
			env = append(env, pair)
		}
	}
	data, err := json.Marshal(invocation{Args: args, Config: string(config), Env: env})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(capture, data, 0o600); err != nil {
		t.Fatal(err)
	}
	_, _ = os.Stderr.WriteString("unsafe upstream: private-value private-note inherited-token explicit-token")
	if os.Getenv("BWSENV_HELPER_FAIL") == "1" {
		_, _ = os.Stdout.WriteString("unsafe upstream stdout: explicit-token")
		os.Exit(7)
	}
	response := os.Getenv("BWSENV_HELPER_STDOUT")
	if len(args) >= 10 && args[8] == "project" {
		if projects, ok := os.LookupEnv("BWSENV_HELPER_PROJECT_STDOUT"); ok {
			response = projects
		}
	}
	_, _ = os.Stdout.WriteString(response)
	os.Exit(0)
}

func TestListProjectsSubprocessContract(t *testing.T) {
	t.Setenv("BWS_ACCESS_TOKEN", "inherited-token")
	t.Setenv("BWS_SERVER_URL", "https://ignored.example.test")
	t.Setenv("BWS_CONFIG_FILE", "ignored")
	t.Setenv("BWS_PROFILE", "ignored")
	t.Setenv("bws_api_url", "https://ignored.example.test")
	var trace strings.Builder
	const uuid = "e325ea69-a3ab-4dff-836f-b02e013fe530"
	client, capture := fixtureClient(t, Options{Region: "eu", AccessToken: "explicit-token"},
		`[{"id":"`+uuid+`","name":"Development","organizationId":"ignored"}]`, &trace)
	projects, err := client.ListProjects(context.Background())
	if err != nil || !reflect.DeepEqual(projects, []Project{{ID: uuid, Name: "Development"}}) {
		t.Fatalf("ListProjects = %v, %v", projects, err)
	}
	got := capture()
	if !slices.Equal(got.Args, []string{"project", "list"}) || !slices.Equal(got.Env, []string{"BWS_ACCESS_TOKEN=explicit-token"}) {
		t.Fatalf("unexpected invocation: %+v", got)
	}
	wantConfig := "[profiles.bwsenv]\nserver_api = \"https://api.bitwarden.eu\"\nserver_identity = \"https://identity.bitwarden.eu\"\nstate_opt_out = \"true\"\n"
	if got.Config != wantConfig || trace.String() != "[bws] project list\n" {
		t.Fatalf("managed profile or trace mismatch: %+v, %q", got, trace.String())
	}
}

func TestSubprocessEnvRemovesExecutionControls(t *testing.T) {
	base := []string{"PATH=/usr/bin", "LD_PRELOAD=/tmp/x.so", "LD_LIBRARY_PATH=/tmp/lib", "DYLD_INSERT_LIBRARIES=/tmp/x.dylib", "NODE_OPTIONS=--require=x", "BASH_ENV=/tmp/x", "ENV=/tmp/x"}
	got := subprocessEnv(base, "")
	if !reflect.DeepEqual(got, []string{"PATH=/usr/bin"}) {
		t.Fatalf("subprocessEnv = %v", got)
	}
}

func TestProjectResponses(t *testing.T) {
	for _, response := range []string{
		`[]`, `null`, `{"token":"private-value"}`, `[null]`, `[{"id":"bad","name":"A"}]`,
		`[{"id":"e325ea69-a3ab-4dff-836f-b02e013fe530","name":"A"},{"id":"E325EA69-A3AB-4DFF-836F-B02E013FE530","name":"B"}]`,
	} {
		client, _ := fixtureClient(t, Options{}, response, nil)
		projects, err := client.ListProjects(context.Background())
		if response == "[]" {
			if err != nil || projects == nil || len(projects) != 0 {
				t.Fatalf("empty project list = %v, %v", projects, err)
			}
		} else if err == nil || strings.Contains(err.Error(), "private-value") {
			t.Fatalf("expected a safe error for %q, got %v", response, err)
		}
	}
}

func TestBWSFailureAndTimeout(t *testing.T) {
	t.Run("exit status and redaction", func(t *testing.T) {
		t.Setenv("BWSENV_HELPER_FAIL", "1")
		var trace strings.Builder
		client, capture := fixtureClient(t, Options{AccessToken: "explicit-token"}, "", &trace)
		_, err := client.CreateSecret(context.Background(), "photos__TOKEN", "private-value", "project-id", "private-note")
		var exit *CommandError
		if !errors.As(err, &exit) || exit.Code != 7 || err.Error() != "bws secret create failed (exit status 7)" {
			t.Fatalf("unexpected error: %v", err)
		}
		if trace.String() != "[bws] secret create\n" {
			t.Fatalf("unexpected trace: %q", trace.String())
		}
		capture()
	})
	t.Run("internal deadline", func(t *testing.T) {
		t.Setenv("BWSENV_HELPER_BLOCK", "1")
		client, _ := fixtureClient(t, Options{}, "", nil)
		client.timeout = 100 * time.Millisecond
		if _, err := client.ListProjects(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected timeout, got %v", err)
		}
	})
	t.Run("caller cancellation", func(t *testing.T) {
		client, _ := fixtureClient(t, Options{}, "", nil)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := client.ListProjects(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	})
}

func TestSecretSubprocessContracts(t *testing.T) {
	t.Setenv("BWS_ACCESS_TOKEN", "inherited-token")
	ctx := context.Background()
	const response = `{"id":"created","key":"photos__TOKEN","value":"--leading-dash"}`
	client, capture := fixtureClient(t, Options{}, response, nil)
	secret, err := client.CreateSecret(ctx, "photos__TOKEN", "--leading-dash", "project-id", "private-note")
	if err != nil || secret.Value != "--leading-dash" {
		t.Fatalf("create = %v, %v", secret, err)
	}
	got := capture()
	if !slices.Equal(got.Args, []string{"secret", "create", "--note=private-note", "--", "photos__TOKEN", "--leading-dash", "project-id"}) ||
		!slices.Equal(got.Env, []string{"BWS_ACCESS_TOKEN=inherited-token"}) {
		t.Fatalf("unexpected create invocation: %+v", got)
	}
	empty := ""
	if _, err := client.EditSecret(ctx, "id", EditRequest{Value: &empty, Note: &empty}); err != nil {
		t.Fatal(err)
	}
	if got := capture().Args; !slices.Equal(got, []string{"secret", "edit", "--value=", "--note=", "--", "id"}) {
		t.Fatalf("edit args = %v", got)
	}
	if err := client.DeleteSecrets(ctx, []string{"id-1", "id-2"}); err != nil {
		t.Fatal(err)
	}
	if got := capture().Args; !slices.Equal(got, []string{"secret", "delete", "--", "id-1", "id-2"}) {
		t.Fatalf("delete args = %v", got)
	}
	const project = "e325ea69-a3ab-4dff-836f-b02e013fe530"
	t.Setenv("BWSENV_HELPER_STDOUT", `[{"projectId":"`+project+`","id":"e325ea69-a3ab-4dff-836f-b02e013fe531","key":"photos__TOKEN","value":"synthetic"}]`)
	if _, err := client.ListSecrets(ctx, project); err != nil {
		t.Fatal(err)
	}
	if got := capture().Args; !slices.Equal(got, []string{"secret", "list", "--", project}) {
		t.Fatalf("list args = %v", got)
	}
}

func TestValidateValue(t *testing.T) {
	for _, value := range []string{"", "--password", "héllo 日本語", "line1\nline2", "foo=bar=baz"} {
		if err := ValidateValue(value); err != nil {
			t.Fatalf("valid value rejected: %v", err)
		}
	}
	if err := ValidateValue("secret\x00hidden"); err == nil || strings.Contains(err.Error(), "hidden") {
		t.Fatalf("expected a safe null-byte error, got %v", err)
	}
}

func TestExecutableResolutionRejectsRelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("tools", 0o700); err != nil {
		t.Fatal(err)
	}
	name := "bws"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join("tools", name), []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "tools")
	t.Setenv("GODEBUG", "execerrdot=0")
	_, err := NewClient(Options{}, nil).ListProjects(context.Background())
	if err == nil || err.Error() != "official bws executable not found on an absolute PATH entry" {
		t.Fatalf("expected relative executable rejection, got %v", err)
	}
}

func TestUnsupportedRegionFailsBeforeInvokingBWS(t *testing.T) {
	client, _ := fixtureClient(t, Options{Region: "https://private-value.test"}, "", nil)
	client.command = func(context.Context, string, ...string) *exec.Cmd {
		t.Fatal("invoked BWS with an unsupported region")
		return nil
	}
	if _, err := client.ListProjects(context.Background()); err == nil || strings.Contains(err.Error(), "private-value") {
		t.Fatalf("expected a safe region error, got %v", err)
	}
}

func TestSecretListVerifiesProjectAndIdentifiers(t *testing.T) {
	const project = "e325ea69-a3ab-4dff-836f-b02e013fe530"
	const id = "e325ea69-a3ab-4dff-836f-b02e013fe531"
	valid := `{"projectId":"` + project + `","id":"` + id + `","key":"photos__KEY","value":"private-value"}`
	for _, test := range []struct {
		response string
		valid    bool
	}{
		{"[" + valid + "]", true},
		{"[" + valid + "," + valid + "]", false},
		{`[{"projectId":"` + id + `","id":"` + id + `","value":"private-value"}]`, false},
		{`[{"projectId":"` + project + `","id":"private-value"}]`, false},
		{`[null]`, false},
	} {
		client, _ := fixtureClient(t, Options{}, test.response, nil)
		records, err := client.ListSecrets(context.Background(), project)
		if test.valid {
			if err != nil || len(records) != 1 || records[0].ProjectID != project {
				t.Fatalf("valid list response rejected: %v", err)
			}
		} else if err == nil || strings.Contains(err.Error(), "private-value") {
			t.Fatalf("unsafe or unexpected list result: %v", err)
		}
	}
}

func TestEmptySecretListRequiresProjectAccess(t *testing.T) {
	const project = "e325ea69-a3ab-4dff-836f-b02e013fe530"
	client, _ := fixtureClient(t, Options{}, "[]", nil)
	t.Setenv("BWSENV_HELPER_PROJECT_STDOUT", "[]")
	if _, err := client.ListSecrets(context.Background(), project); !errors.Is(err, ErrProjectAccess) {
		t.Fatalf("inaccessible empty response: %v", err)
	}
	t.Setenv("BWSENV_HELPER_PROJECT_STDOUT", `[{"id":"`+project+`","name":"Fixture"}]`)
	result, err := client.ListSecrets(context.Background(), project)
	if err != nil || result == nil || len(result) != 0 {
		t.Fatalf("authorized empty response = %v, %v", result, err)
	}
}

func TestSanitizedBWS21WireFixtures(t *testing.T) {
	project, err := os.ReadFile("testdata/bws-2.1.0-project-list.json")
	if err != nil {
		t.Fatal(err)
	}
	secret, err := os.ReadFile("testdata/bws-2.1.0-secret-list.json")
	if err != nil {
		t.Fatal(err)
	}
	client, _ := fixtureClient(t, Options{}, string(secret), nil)
	t.Setenv("BWSENV_HELPER_PROJECT_STDOUT", string(project))
	projects, err := client.ListProjects(context.Background())
	if err != nil || len(projects) != 1 {
		t.Fatalf("cannot parse observed project shape: %v", err)
	}
	records, err := client.ListSecrets(context.Background(), projects[0].ID)
	if err != nil || len(records) != 1 || records[0].Key != "fixture__PLACEHOLDER" ||
		records[0].Value != "<redacted>" || records[0].RevisionDate == "" {
		t.Fatalf("cannot parse observed secret shape: %v", err)
	}
}
