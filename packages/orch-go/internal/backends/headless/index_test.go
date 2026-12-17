package headless_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeHarness is an adapter harness that launches the argv it is given.
type fakeHarness struct{ headless []string }

func (h fakeHarness) InteractiveArgv(types.SpawnOpts) ([]string, error) { return nil, nil }
func (h fakeHarness) HeadlessCmd(string, types.SpawnOpts) ([]string, error) {
	return h.headless, nil
}
func (h fakeHarness) DetectState(context.Context, types.StateDetectionInput) (orchd.AgentState, error) {
	return "", nil
}
func (h fakeHarness) Message(types.MessageRequest) *types.AdapterCommand { return nil }
func (h fakeHarness) ExtractResult(context.Context, types.ResultExtractionInput) (orchd.Optional[string], error) {
	return orchd.Optional[string]{}, nil
}

// recordingLogger records the warnings it is given.
type recordingLogger struct{ warnings []string }

func (l *recordingLogger) SetLevel(types.LogLevel)                         {}
func (l *recordingLogger) Error(string, ...types.LogField)                 {}
func (l *recordingLogger) Info(string, ...types.LogField)                  {}
func (l *recordingLogger) Debug(string, ...types.LogField)                 {}
func (l *recordingLogger) Trace(string, ...types.LogField)                 {}
func (l *recordingLogger) ForCorrelation(types.CorrelationId) types.Logger { return l }
func (l *recordingLogger) ForAgent(types.AgentId) types.Logger             { return l }
func (l *recordingLogger) Warn(event string, _ ...types.LogField) {
	l.warnings = append(l.warnings, event)
}

func TestLogPathOf(t *testing.T) {
	if got := headless.LogPathOf("/orch", "a b/c"); got != filepath.Join("/orch", "logs", "a_b_c.log") {
		t.Fatalf("LogPathOf = %q", got)
	}
	if got := headless.LogPathOf("/orch", "ok_1.2:3-4"); got != filepath.Join("/orch", "logs", "ok_1.2:3-4.log") {
		t.Fatalf("LogPathOf kept characters = %q", got)
	}
	if got := headless.HeadlessLogKey("é😀"); got != "___" {
		t.Fatalf("headlessLogKey counts UTF-16 units: %q", got)
	}
}

func TestSafeKey(t *testing.T) {
	for key, want := range map[string]bool{"": false, ".": false, "..": false, "a/b": false, `a\b`: false, "agent-1": true, "a.b": true} {
		if got := headless.SafeKey(key); got != want {
			t.Fatalf("safeKey(%q) = %v", key, got)
		}
	}
}

func TestHandleSerializeAndParse(t *testing.T) {
	recorded, err := orchjson.Stringify(headless.MakeHeadlessHandle(42, "agent-1", orchd.Optional[bool]{}), false)
	if err != nil {
		t.Fatal(err)
	}
	if recorded != `{"pid":42,"key":"agent-1"}` {
		t.Fatalf("recorded handle = %s", recorded)
	}
	parsed := headless.ParseHeadlessHandle(recorded)
	if parsed == nil || parsed.PID != 42 || parsed.Key != "agent-1" {
		t.Fatalf("parsed = %+v", parsed)
	}
	for _, bad := range []string{`nope`, `[]`, `null`, `{"pid":1.5,"key":"k"}`, `{"pid":"1","key":"k"}`, `{"pid":1,"key":"a/b"}`, `{"pid":1}`, `"text"`} {
		if headless.ParseHeadlessHandle(bad) != nil {
			t.Fatalf("parsed the malformed handle %s", bad)
		}
	}
}

func TestHeadlessPid(t *testing.T) {
	handle := headless.MakeHeadlessHandle(7, "k", orchd.Optional[bool]{})
	if pid := headless.HeadlessPid(handle); pid != orchd.Some(int64(7)) {
		t.Fatalf("headlessPid = %v", pid)
	}
	if pid := headless.HeadlessPidOfRecorded(`{"pid":9,"key":"k"}`); pid != orchd.Some(int64(9)) {
		t.Fatalf("headlessPidOfRecorded = %v", pid)
	}
	if headless.HeadlessPidOfRecorded("junk").Set {
		t.Fatal("a recorded string that is no handle named a process")
	}
}

func TestBackendDeclaration(t *testing.T) {
	b := headless.NewHeadlessBackend(hoststest.Here(t), nil, func(error) {}, os.Environ, time.Now, run.Start)
	assertHeadlessIdentity(t, b)
	assertHeadlessRolesAbsent(t, b)
	if b.Roles().HandleLookup == nil || b.Roles().LogPruning == nil || b.Process() == nil {
		t.Fatal("a role the headless backend has is missing")
	}
}

// assertHeadlessIdentity checks the id, stdio, availability and session facts of the headless backend.
func assertHeadlessIdentity(t *testing.T, b *headless.HeadlessBackend) {
	t.Helper()
	if b.ID() != types.BackendIdHeadless {
		t.Fatalf("ID = %s", b.ID())
	}
	if offers := b.Offers(); len(offers) != 1 || offers[0] != types.StdioKindNone {
		t.Fatalf("Offers = %v", offers)
	}
	if ok, err := b.IsAvailable(context.Background()); err != nil || !ok {
		t.Fatalf("IsAvailable = %v, %v", ok, err)
	}
	if !b.IsInsideSession() {
		t.Fatal("headless is not inside a session")
	}
}

// assertHeadlessRolesAbsent checks that a detached agent declares no role it has no place for.
func assertHeadlessRolesAbsent(t *testing.T, b *headless.HeadlessBackend) {
	t.Helper()
	if b.Identity() != nil || b.Roles().Placement != nil || b.Roles().AgentInput != nil || b.Roles().Foreground != nil || b.Roles().Relaunching != nil || b.Roles().SpaceHome != nil {
		t.Fatal("a detached agent declared a role it has no place for")
	}
}

func TestHandleLookupNeedsAStore(t *testing.T) {
	b := headless.NewHeadlessBackend(hoststest.Here(t), nil, func(error) {}, os.Environ, time.Now, run.Start)
	lookup := *b.Roles().HandleLookup
	if _, err := lookup.HandleFor(context.Background(), types.HereAgent{ID: "a"}, types.OrchDir(t.TempDir())); err == nil {
		t.Fatal("a handle lookup with no store answered")
	}
}

func TestLaunchRefusals(t *testing.T) {
	b := headless.NewHeadlessBackend(hoststest.Here(t), nil, func(error) {}, os.Environ, time.Now, run.Start)
	ctx := context.Background()
	dir := types.OrchDir(t.TempDir())
	adapter := types.AgentAdapter{Id: "pi", Harness: fakeHarness{headless: []string{"sleep", "30"}}}

	_, err := b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: dir, Prompt: orchd.Some("go")})
	if err == nil || !strings.HasSuffix(err.Error(), "); got undefined") || !strings.Contains(err.Error(), orchd.LaunchEnv) {
		t.Fatalf("no key error = %v", err)
	}
	_, err = b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: dir, Key: orchd.Some("a/b"), Prompt: orchd.Some("go")})
	if err == nil || !strings.HasSuffix(err.Error(), `); got "a/b"`) {
		t.Fatalf("unsafe key error = %v", err)
	}
	_, err = b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: dir, Key: orchd.Some("k"), Prompt: orchd.Some("  \n")})
	want := "cannot spawn a headless pi agent with no prompt: a headless agent runs its prompt and exits, so it has nothing to do"
	if err == nil || err.Error() != want {
		t.Fatalf("no prompt error = %v", err)
	}
	empty := types.AgentAdapter{Id: "pi", Harness: fakeHarness{}}
	_, err = b.Launch(ctx, empty, types.BackendSpawnOpts{OrchDir: dir, Key: orchd.Some("k"), Prompt: orchd.Some("go")})
	if err == nil || err.Error() != "adapter pi returned an invalid headless command" {
		t.Fatalf("invalid command error = %v", err)
	}
}

func TestLaunchStartsADetachedProcess(t *testing.T) {
	b := headless.NewHeadlessBackend(hoststest.Here(t), nil, func(error) {}, os.Environ, time.Now, run.Start)
	ctx := context.Background()
	dir := t.TempDir()
	adapter := types.AgentAdapter{Id: "pi", Harness: fakeHarness{headless: []string{os.Args[0], "-test.run=^TestHeadlessProcessHelper$"}}}
	launched, err := b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: types.OrchDir(dir), Key: orchd.Some("agent-1"), Prompt: orchd.Some("go"), Project: dir, Env: map[string]string{"ORCH_HEADLESS_PROCESS_HELPER": "1"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if process, findErr := os.FindProcess(int(launched.Handle().PID)); findErr == nil {
			_ = process.Kill()
		}
	})
	if launched.Handle().PID <= 0 || launched.Handle().Key != "agent-1" {
		t.Fatalf("handle = %+v", launched.Handle())
	}
	if launched.Process().Pid != launched.Handle().PID {
		t.Fatalf("process pid %d is not the handle's %d", launched.Process().Pid, launched.Handle().PID)
	}
	if _, err := os.Stat(headless.LogPathOf(dir, "agent-1")); err != nil {
		t.Fatalf("the agent's log was not made: %v", err)
	}
}

func TestHeadlessProcessHelper(t *testing.T) {
	if os.Getenv("ORCH_HEADLESS_PROCESS_HELPER") == "1" {
		time.Sleep(30 * time.Second)
	}
}

func TestPruneLogFiles(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	seedPruneLogFiles(t, logs)
	b := headless.NewHeadlessBackend(hoststest.Here(t), nil, func(error) {}, os.Environ, time.Now, run.Start)
	logger := &recordingLogger{}
	pruning := *b.Roles().LogPruning
	removed, err := pruning(context.Background(), time.Now().Add(-24*time.Hour), []string{"live"}, types.OrchDir(dir), logger)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	assertPrunedLogFiles(t, logs)
	if len(logger.warnings) != 0 {
		t.Fatalf("warnings = %v", logger.warnings)
	}
	missing, err := pruning(context.Background(), time.Now(), nil, types.OrchDir(filepath.Join(dir, "nowhere")), logger)
	if err != nil || missing != 0 {
		t.Fatalf("pruning a missing logs dir = %d, %v", missing, err)
	}
}

// seedPruneLogFiles makes the logs dir with old.log, live.log and notes.txt aged past the cutoff, and a fresh new.log.
func seedPruneLogFiles(t *testing.T, logs string) {
	t.Helper()
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour)
	for _, name := range []string{"old.log", "live.log", "notes.txt"} {
		file := filepath.Join(logs, name)
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(file, old, old); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(logs, "new.log"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// assertPrunedLogFiles checks which of the seeded log files survived the prune.
func assertPrunedLogFiles(t *testing.T, logs string) {
	t.Helper()
	for name, want := range map[string]bool{"old.log": false, "live.log": true, "new.log": true, "notes.txt": true} {
		_, statErr := os.Stat(filepath.Join(logs, name))
		if (statErr == nil) != want {
			t.Fatalf("%s present = %v, want %v", name, statErr == nil, want)
		}
	}
}
