package bws

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

type liveSuite struct {
	ctx                                     context.Context
	binary, dir, primary, isolation, region string
	writer, reader                          string
	app, shared, fixture                    string
	keys                                    []string
}

func TestLiveBitwarden(t *testing.T) {
	if os.Getenv("BWS_LIVE_RUN") != "1" {
		t.Skip("set BWS_LIVE_RUN=1 for the disposable Bitwarden projects")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	s := liveSuite{
		ctx: ctx, dir: t.TempDir(), region: os.Getenv("BWS_LIVE_REGION"),
		primary: os.Getenv("BWS_LIVE_PRIMARY_PROJECT_ID"), isolation: os.Getenv("BWS_LIVE_ISOLATION_PROJECT_ID"),
		writer: os.Getenv("BWS_LIVE_WRITER_TOKEN"), reader: os.Getenv("BWS_LIVE_READER_TOKEN"),
		keys: []string{"VALUE", "EMPTY", "MULTI", "PRUNE", "NEW", "DENIED", "BWS_ACCESS_TOKEN", "CaseKey", "CASEKEY"},
	}
	if !projectUUID.MatchString(s.primary) || !projectUUID.MatchString(s.isolation) ||
		strings.EqualFold(s.primary, s.isolation) || s.writer == "" || s.reader == "" ||
		s.writer == s.reader || (s.region != "us" && s.region != "eu") {
		t.Fatal("invalid live integration configuration")
	}
	if CheckDependency(ctx) != nil {
		t.Fatal("compatible official BWS executable is required")
	}
	var nonce [10]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal("cannot allocate unique fixture scope")
	}
	s.fixture = rand.Text()
	s.app = "live-" + hex.EncodeToString(nonce[:])
	s.shared = "LIVE_" + strings.ToUpper(hex.EncodeToString(nonce[:]))
	s.binary = filepath.Join(s.dir, "bwsenv")
	if runtime.GOOS == "windows" {
		s.binary += ".exe"
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", s.binary, "../..")
	build.Env = subprocessEnv(os.Environ(), "")
	if err := build.Run(); err != nil {
		t.Fatal("cannot build CLI for live testing")
	}
	s.assertProjectScope(t)
	for _, project := range []string{s.primary, s.isolation} {
		if slices.ContainsFunc(s.safeList(t, s.writer, project), s.owned) {
			t.Fatal("fixture names already exist")
		}
	}
	t.Logf("fixture namespace %s", s.app)
	t.Cleanup(func() { s.cleanup(t) })

	t.Run("CRUD and wire schema", s.crud)
	if t.Failed() {
		return
	}
	t.Run("Permission and project isolation", s.permissions)
	t.Run("Shared environment and child isolation", s.runtime)
	t.Run("Explicit dotenv synchronization", s.sync)
}

func (s liveSuite) backend(token string) *Client {
	return NewClient(Options{AccessToken: token, Region: s.region}, nil)
}

func (s liveSuite) assertProjectScope(t *testing.T) {
	t.Helper()
	writer, err := s.backend(s.writer).ListProjects(s.ctx)
	if err != nil || len(writer) != 2 {
		t.Fatal("writer authentication or exact disposable project scope check failed")
	}
	want := map[string]string{
		strings.ToLower(s.primary): "bwsenv-ci-primary", strings.ToLower(s.isolation): "bwsenv-ci-isolation",
	}
	for _, project := range writer {
		if want[strings.ToLower(project.ID)] != project.Name {
			t.Fatal("writer account may only access the two named integration projects")
		}
	}
	reader, err := s.backend(s.reader).ListProjects(s.ctx)
	if err != nil || len(reader) != 1 || !strings.EqualFold(reader[0].ID, s.primary) {
		t.Fatal("reader authentication or primary-only project scope check failed")
	}
}

func (s liveSuite) run(t *testing.T, token, project, input string, status int, args ...string) (string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(s.ctx, 90*time.Second)
	defer cancel()
	flags := []string{"--no-local", "--project-id", project, "--region", s.region}
	dash := slices.Index(args, "--")
	if dash == -1 {
		dash = len(args)
	}
	args = slices.Insert(slices.Clone(args), dash, flags...)
	command := exec.CommandContext(ctx, s.binary, args...)
	command.Dir = s.dir
	for _, item := range subprocessEnv(os.Environ(), token) {
		key, _, _ := strings.Cut(item, "=")
		switch strings.ToUpper(key) {
		case "HOME", "XDG_CONFIG_HOME", "APPDATA", "BWSENV_PROJECT", "BWSENV_APP", "BWSENV_REGION", "BWSENV_INCLUDE_SHARED":
		default:
			command.Env = append(command.Env, item)
		}
	}
	home := filepath.Join(s.dir, "home")
	command.Env = append(command.Env, "HOME="+home, "APPDATA="+home, "XDG_CONFIG_HOME="+home, "BWSENV_APP="+s.app)
	command.Stdin = strings.NewReader(input)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	out, err := command.Output()
	code := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || ctx.Err() != nil {
			t.Fatalf("%s could not complete", args[0])
		}
		code = exit.ExitCode()
	}
	for _, secret := range []string{s.writer, s.reader} {
		if bytes.Contains(out, []byte(secret)) || strings.Contains(stderr.String(), secret) {
			t.Fatalf("%s leaked a machine credential", args[0])
		}
	}
	if code != status {
		// Classify a known public diagnostic without emitting any raw output.
		message := "unrecognized diagnostic"
		for _, known := range []string{"cannot read project secrets", "could not confirm secret write", "could not confirm secret deletion",
			"cannot authenticate or discover projects", "the machine account cannot access the selected Bitwarden project", "cannot start child process", "cannot resolve command executable",
			"dotenv destination", "validation failed", "Invalid command or command failed"} {
			if strings.Contains(stderr.String(), known) {
				message = known
				break
			}
		}
		t.Fatalf("%s exited %d, expected %d (%s)", args[0], code, status, message)
	}
	return string(out), stderr.String()
}

func (s liveSuite) safeList(t *testing.T, token, project string) []Secret {
	t.Helper()
	records, err := s.backend(token).ListSecrets(s.ctx, project)
	if err != nil {
		t.Fatal("official secret list failed or did not match the adapter wire shape")
	}
	return records
}

func (s liveSuite) owned(record Secret) bool {
	if record.Key == "shared__"+s.shared {
		return true
	}
	key, ok := strings.CutPrefix(record.Key, s.app+"__")
	return ok && (slices.Contains(s.keys, key) || key == s.shared)
}

func (s liveSuite) cleanup(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client := s.backend(s.writer)
	for _, project := range []string{s.primary, s.isolation} {
		records, err := client.ListSecrets(ctx, project)
		if err != nil {
			t.Error("cleanup could not enumerate fixtures")
			continue
		}
		var ids []string
		for _, record := range records {
			if s.owned(record) {
				ids = append(ids, record.ID)
			}
		}
		if len(ids) != 0 && client.DeleteSecrets(ctx, ids) != nil {
			t.Error("cleanup delete returned an error")
		}
		remaining, err := client.ListSecrets(ctx, project)
		if err != nil || slices.ContainsFunc(remaining, s.owned) {
			t.Error("cleanup could not verify fixture removal")
		}
	}
}

func (s liveSuite) crud(t *testing.T) {
	s.run(t, s.writer, s.primary, "", 0, "doctor")
	s.run(t, "invalid-fixture-token", s.primary, "", 1, "doctor")
	s.run(t, s.writer, s.primary, "--"+s.fixture+"-original", 0, "set", "VALUE", "--stdin")
	records := s.safeList(t, s.writer, s.primary)
	var secret Secret
	for _, record := range records {
		if record.Key == s.app+"__VALUE" {
			secret = record
		}
	}
	if secret.ID == "" || secret.Value != "--"+s.fixture+"-original" || !strings.EqualFold(secret.ProjectID, s.primary) {
		t.Fatal("official list did not return the created record")
	}
	s.checkWire(t, secret.ID)
	s.run(t, s.writer, s.primary, s.fixture+"-updated", 0, "set", "VALUE", "--stdin")
	out, _ := s.run(t, s.writer, s.primary, "", 0, "get", "VALUE")
	if out != s.fixture+"-updated" {
		t.Fatal("get did not return the updated value")
	}
	s.run(t, s.writer, s.primary, s.fixture+"-temporary", 0, "set", "PRUNE", "--stdin")
	s.run(t, s.writer, s.primary, "", 0, "unset", "PRUNE", "--yes")
	s.run(t, s.writer, s.primary, "", 1, "get", "PRUNE")
	out, _ = s.run(t, s.writer, s.primary, "", 0, "app", "list", "--json")
	if !strings.Contains(out, `"app":"`+s.app+`","keys":1`) || strings.Contains(out, s.fixture) {
		t.Fatal("application discovery did not return the expected value-free fixture summary")
	}
	out, _ = s.run(t, s.writer, s.primary, "", 0, "list", "--json")
	if out != "[{\"key\":\"VALUE\",\"source\":\"app\"}]\n" {
		t.Fatal("list must expose only the expected key and source")
	}
}

func (s liveSuite) permissions(t *testing.T) {
	out, _ := s.run(t, s.reader, s.primary, "", 0, "get", "VALUE")
	if out != s.fixture+"-updated" {
		t.Fatal("reader lacks expected value")
	}
	s.run(t, s.reader, s.primary, s.fixture+"-denied", 1, "set", "DENIED", "--stdin")
	s.run(t, s.reader, s.primary, s.fixture+"-denied", 1, "set", "VALUE", "--stdin")
	s.run(t, s.reader, s.primary, "", 1, "unset", "VALUE", "--yes")
	s.run(t, s.reader, s.isolation, "", 1, "doctor")
	if _, diagnostic := s.run(t, s.reader, s.isolation, "", 1, "list"); !strings.Contains(diagnostic, ErrProjectAccess.Error()) {
		t.Fatal("inaccessible empty list did not report project access denial")
	}
	out, _ = s.run(t, s.writer, s.primary, "", 0, "get", "VALUE")
	if out != s.fixture+"-updated" {
		t.Fatal("denied write altered the primary value")
	}
	s.run(t, s.writer, s.primary, "", 1, "get", "DENIED")
	out, _ = s.run(t, s.writer, s.isolation, "", 0, "list", "--json")
	if out != "[]\n" {
		t.Fatal("primary namespace was visible in the isolation project")
	}
}

func (s liveSuite) runtime(t *testing.T) {
	s.run(t, s.writer, s.primary, s.fixture+"-shared", 0, "set", s.shared, "--shared", "--stdin")
	s.run(t, s.writer, s.isolation, s.fixture+"-isolated", 0, "set", s.shared, "--shared", "--stdin")
	if _, diagnostic := s.run(t, s.reader, s.isolation, "", 1, "list", "--include-shared"); !strings.Contains(diagnostic, ErrProjectAccess.Error()) {
		t.Fatal("reader could not confirm access denial after the isolation project was seeded")
	}
	s.run(t, s.writer, s.primary, "", 1, "get", s.shared)
	out, _ := s.run(t, s.writer, s.primary, "", 0, "get", s.shared, "--include-shared")
	if out != s.fixture+"-shared" {
		t.Fatal("shared value was absent or crossed projects")
	}
	out, _ = s.run(t, s.writer, s.isolation, "", 0, "get", s.shared, "--include-shared")
	if out != s.fixture+"-isolated" {
		t.Fatal("secondary shared value was absent or crossed projects")
	}
	s.run(t, s.writer, s.primary, s.fixture+"-override", 0, "set", s.shared, "--stdin")
	s.run(t, s.writer, s.primary, s.fixture+"-token-alias", 0, "set", "BWS_ACCESS_TOKEN", "--stdin")
	func() {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal("cannot resolve child fixture")
		}
		childArgs := []string{"--", executable, "-test.run=^TestLiveChild$", "--", s.shared, "literal ;$* argument",
			fixtureHash(s.fixture + "-override"), fixtureHash(s.fixture + "-updated")}
		for _, options := range [][]string{{"run", "--include-shared", "--clean"}, {"run", "--include-shared", "--clean", "--only", "VALUE," + s.shared}} {
			out, diagnostics := s.run(t, s.writer, s.primary, "fixture-stdin", 27, append(options, childArgs...)...)
			if out != "child stdout\n" || diagnostics != "child stderr\n" {
				t.Fatal("runtime streams or exit code did not match")
			}
		}
		s.run(t, s.writer, s.primary, "", 1, "run", "--only", "MISSING", "--", executable)
	}()
}

func fixtureHash(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}

func TestLiveChild(_ *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		return
	}
	args := os.Args[i+1:]
	if len(args) != 4 || args[1] != "literal ;$* argument" || fixtureHash(os.Getenv(args[0])) != args[2] ||
		fixtureHash(os.Getenv("VALUE")) != args[3] {
		os.Exit(90)
	}
	for _, assignment := range os.Environ() {
		key, _, _ := strings.Cut(assignment, "=")
		if strings.HasPrefix(strings.ToUpper(key), "BWS_") {
			os.Exit(91)
		}
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil || string(data) != "fixture-stdin" {
		os.Exit(92)
	}
	_, _ = io.WriteString(os.Stdout, "child stdout\n")
	_, _ = io.WriteString(os.Stderr, "child stderr\n")
	os.Exit(27)
}

func (s liveSuite) sync(t *testing.T) {
	input := "VALUE=" + s.fixture + "-sync\nMULTI=\"héllo\\n" + s.fixture + "\"\nNEW=--" + s.fixture + "\n"
	out, _ := s.run(t, s.writer, s.primary, input, 0, "diff", "--file", "-", "--json")
	if !strings.Contains(out, "\"changed\"") || !strings.Contains(out, "\"local-only\"") || strings.Contains(out, s.fixture) {
		t.Fatal("diff did not report value-free change categories")
	}
	s.run(t, s.writer, s.primary, input, 0, "push", "--file", "-", "--dry-run", "--prune")
	out, _ = s.run(t, s.writer, s.primary, "", 0, "get", "VALUE")
	if out != s.fixture+"-updated" {
		t.Fatal("dry run wrote a value")
	}
	s.run(t, s.writer, s.primary, input, 0, "push", "--file", "-")
	s.run(t, s.writer, s.primary, "", 0, "get", "BWS_ACCESS_TOKEN")
	out, _ = s.run(t, s.writer, s.primary, "", 0, "get", "MULTI")
	if out != "héllo\n"+s.fixture {
		t.Fatal("multiline value did not round-trip")
	}
	canonical, err := filepath.EvalSymlinks(s.dir)
	if err != nil {
		t.Fatal("cannot resolve fixture directory")
	}
	dest := filepath.Join(canonical, "test.env")
	s.run(t, s.writer, s.primary, "", 0, "pull", "--file", dest)
	s.run(t, s.writer, s.primary, "", 1, "pull", "--file", dest)
	s.run(t, s.writer, s.primary, "", 0, "pull", "--file", dest, "--overwrite")
	data, err := os.ReadFile(dest)
	exported, _ := s.run(t, s.writer, s.primary, "", 0, "export")
	if err != nil || string(data) != exported || !strings.Contains(exported, `NEW="--`+s.fixture+`"`) {
		t.Fatal("pull and export did not agree")
	}
	out, _ = s.run(t, s.writer, s.primary, "", 0, "template")
	if strings.Contains(out, s.fixture) || !strings.Contains(out, `NEW=""`) {
		t.Fatal("template was not names-only")
	}
	s.run(t, s.writer, s.primary, "VALUE=\nNEW=\n", 0, "validate", "--requirements", "-")
	s.run(t, s.writer, s.primary, input, 0, "push", "--file", "-", "--prune")
	s.run(t, s.writer, s.primary, "", 1, "get", "BWS_ACCESS_TOKEN")
	out, _ = s.run(t, s.writer, s.primary, "", 0, "get", s.shared, "--shared")
	if out != s.fixture+"-shared" {
		t.Fatal("application prune removed or altered a shared record")
	}
}

// checkWire only emits field presence from a fixed allowlist. It never logs wire data.
func (s liveSuite) checkWire(t *testing.T, id string) {
	t.Helper()
	client := s.backend(s.writer)
	for _, request := range []struct {
		name    string
		args    []string
		fixture string
		list    bool
	}{
		{"project list", []string{"project", "list"}, "testdata/bws-2.1.0-project-list.json", true},
		{"secret list", []string{"secret", "list", "--", s.primary}, "testdata/bws-2.1.0-secret-list.json", true},
		{"secret get", []string{"secret", "get", "--", id}, "testdata/bws-2.1.0-secret-list.json", false},
	} {
		data, err := client.run(s.ctx, request.name, request.args...)
		if err != nil {
			t.Fatalf("cannot inspect %s response", request.name)
		}
		var records []map[string]any
		if request.list {
			err = json.Unmarshal(data, &records)
		} else {
			var record map[string]any
			err = json.Unmarshal(data, &record)
			records = []map[string]any{record}
		}
		if err != nil || len(records) == 0 {
			t.Fatalf("unexpected %s response envelope", request.name)
		}
		fixtureBytes, err := os.ReadFile(request.fixture)
		if err != nil {
			t.Fatal("observed wire fixture is missing")
		}
		var fixture []map[string]any
		if err := json.Unmarshal(fixtureBytes, &fixture); err != nil || len(fixture) != 1 {
			t.Fatal("observed wire fixture is invalid")
		}
		fields := make([]string, 0, len(fixture[0]))
		for field := range fixture[0] {
			fields = append(fields, field)
		}
		sort.Strings(fields)
		for _, record := range records {
			for _, field := range fields {
				if _, ok := record[field].(string); !ok {
					t.Fatalf("%s response lacks an expected string field (%s)", request.name, field)
				}
			}
		}
		t.Logf("%s matches sanitized response fields: %s", request.name, strings.Join(fields, ", "))
	}
}
