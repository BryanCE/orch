package headless

import (
	"context"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeHarness is an adapter harness that launches the argv it is given.
type fakeHarness struct{ headless []string }

func (h fakeHarness) InteractiveArgv(types.SpawnOpts) []string { return nil }
func (h fakeHarness) HeadlessCmd(string, types.SpawnOpts) []string {
	return h.headless
}
func (h fakeHarness) DetectState(context.Context, types.StateDetectionInput) (orchd.AgentState, error) {
	return "", nil
}
func (h fakeHarness) Message(types.MessageRequest) *types.AdapterCommand { return nil }
func (h fakeHarness) ExtractResult(context.Context, types.ResultExtractionInput) (*string, error) {
	return nil, nil
}

// recordingLogger records the warnings it is given.
type recordingLogger struct{ warnings []string }

func (l *recordingLogger) SetLevel(types.LogLevel)                                    {}
func (l *recordingLogger) Error(string, map[string]types.LogValue, *types.LogContext) {}
func (l *recordingLogger) Info(string, map[string]types.LogValue, *types.LogContext)  {}
func (l *recordingLogger) Debug(string, map[string]types.LogValue, *types.LogContext) {}
func (l *recordingLogger) Trace(string, map[string]types.LogValue, *types.LogContext) {}
func (l *recordingLogger) ForCorrelation(string) types.Logger                         { return l }
func (l *recordingLogger) ForAgent(string) types.Logger                               { return l }
func (l *recordingLogger) Warn(event string, _ map[string]types.LogValue, _ *types.LogContext) {
	l.warnings = append(l.warnings, event)
}

func text(value string) *string { return &value }

func TestLogPathOf(t *testing.T) {
	if got := LogPathOf("/orch", "a b/c"); got != filepath.Join("/orch", "logs", "a_b_c.log") {
		t.Fatalf("LogPathOf = %q", got)
	}
	if got := LogPathOf("/orch", "ok_1.2:3-4"); got != filepath.Join("/orch", "logs", "ok_1.2:3-4.log") {
		t.Fatalf("LogPathOf kept characters = %q", got)
	}
	if got := headlessLogKey("é😀"); got != "___" {
		t.Fatalf("headlessLogKey counts UTF-16 units: %q", got)
	}
}

func TestSafeKey(t *testing.T) {
	for key, want := range map[string]bool{"": false, ".": false, "..": false, "a/b": false, `a\b`: false, "agent-1": true, "a.b": true} {
		if got := safeKey(key); got != want {
			t.Fatalf("safeKey(%q) = %v", key, got)
		}
	}
}

func TestHandleSerializeAndParse(t *testing.T) {
	recorded, err := orchjson.Stringify(makeHeadlessHandle(42, "agent-1", nil), false)
	if err != nil {
		t.Fatal(err)
	}
	if recorded != `{"pid":42,"key":"agent-1"}` {
		t.Fatalf("recorded handle = %s", recorded)
	}
	parsed := parseHeadlessHandle(recorded)
	if parsed == nil || parsed.PID != 42 || parsed.Key != "agent-1" {
		t.Fatalf("parsed = %+v", parsed)
	}
	for _, bad := range []string{`nope`, `[]`, `null`, `{"pid":1.5,"key":"k"}`, `{"pid":"1","key":"k"}`, `{"pid":1,"key":"a/b"}`, `{"pid":1}`, `"text"`} {
		if parseHeadlessHandle(bad) != nil {
			t.Fatalf("parsed the malformed handle %s", bad)
		}
	}
}

func TestHeadlessPid(t *testing.T) {
	handle := makeHeadlessHandle(7, "k", nil)
	if pid := headlessPid(handle); pid == nil || *pid != 7 {
		t.Fatalf("headlessPid = %v", pid)
	}
	if pid := headlessPidOfRecorded(`{"pid":9,"key":"k"}`); pid == nil || *pid != 9 {
		t.Fatalf("headlessPidOfRecorded = %v", pid)
	}
	if headlessPidOfRecorded("junk") != nil {
		t.Fatal("a recorded string that is no handle named a process")
	}
}

func TestBackendDeclaration(t *testing.T) {
	b := NewHeadlessBackend(HeadlessBackendDeps{})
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
	if b.Identity() != nil || b.Placement() != nil || b.AgentInput() != nil || b.Foreground() != nil || b.Relaunching() != nil || b.SpaceHome() != nil {
		t.Fatal("a detached agent declared a role it has no place for")
	}
	if b.HandleLookup() == nil || b.LogPruning() == nil || b.Process() == nil || b.Capture() == nil {
		t.Fatal("a role the headless backend has is missing")
	}
	if DefaultHeadlessBackend() != DefaultHeadlessBackend() {
		t.Fatal("the shared backend is not one instance")
	}
}

func TestHandleLookupNeedsAStore(t *testing.T) {
	b := NewHeadlessBackend(HeadlessBackendDeps{})
	lookup := *b.HandleLookup()
	if _, err := lookup.HandleFor(context.Background(), types.HereAgent{ID: "a"}, types.OrchDir(t.TempDir())); err == nil {
		t.Fatal("a handle lookup with no store answered")
	}
}

func TestLaunchRefusals(t *testing.T) {
	b := NewHeadlessBackend(HeadlessBackendDeps{})
	ctx := context.Background()
	dir := types.OrchDir(t.TempDir())
	adapter := types.AgentAdapter{Id: "pi", Harness: fakeHarness{headless: []string{"sleep", "30"}}}

	_, err := b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: dir, Prompt: text("go")})
	if err == nil || !strings.HasSuffix(err.Error(), "); got undefined") || !strings.Contains(err.Error(), orchd.LaunchEnv) {
		t.Fatalf("no key error = %v", err)
	}
	_, err = b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: dir, Key: text("a/b"), Prompt: text("go")})
	if err == nil || !strings.HasSuffix(err.Error(), `); got "a/b"`) {
		t.Fatalf("unsafe key error = %v", err)
	}
	_, err = b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: dir, Key: text("k"), Prompt: text("  \n")})
	want := "cannot spawn a headless pi agent with no prompt: a headless agent runs its prompt and exits, so it has nothing to do"
	if err == nil || err.Error() != want {
		t.Fatalf("no prompt error = %v", err)
	}
	empty := types.AgentAdapter{Id: "pi", Harness: fakeHarness{}}
	_, err = b.Launch(ctx, empty, types.BackendSpawnOpts{OrchDir: dir, Key: text("k"), Prompt: text("go")})
	if err == nil || err.Error() != "adapter pi returned an invalid headless command" {
		t.Fatalf("invalid command error = %v", err)
	}
}

func TestLaunchStartsADetachedProcess(t *testing.T) {
	b := NewHeadlessBackend(HeadlessBackendDeps{})
	ctx := context.Background()
	dir := t.TempDir()
	adapter := types.AgentAdapter{Id: "pi", Harness: fakeHarness{headless: []string{"sleep", "30"}}}
	launched, err := b.Launch(ctx, adapter, types.BackendSpawnOpts{OrchDir: types.OrchDir(dir), Key: text("agent-1"), Prompt: text("go"), Project: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if process, findErr := os.FindProcess(int(launched.Handle.PID)); findErr == nil {
			_ = process.Kill()
		}
	})
	if launched.Handle.PID <= 0 || launched.Handle.Key != "agent-1" {
		t.Fatalf("handle = %+v", launched.Handle)
	}
	if launched.Process.Pid != launched.Handle.PID {
		t.Fatalf("process pid %d is not the handle's %d", launched.Process.Pid, launched.Handle.PID)
	}
	if _, err := os.Stat(LogPathOf(dir, "agent-1")); err != nil {
		t.Fatalf("the agent's log was not made: %v", err)
	}
}

func TestPruneLogFiles(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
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
	b := NewHeadlessBackend(HeadlessBackendDeps{})
	logger := &recordingLogger{}
	pruning := *b.LogPruning()
	removed, err := pruning.Prune(context.Background(), time.Now().Add(-24*time.Hour), []string{"live"}, types.OrchDir(dir), logger)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	for name, want := range map[string]bool{"old.log": false, "live.log": true, "new.log": true, "notes.txt": true} {
		_, statErr := os.Stat(filepath.Join(logs, name))
		if (statErr == nil) != want {
			t.Fatalf("%s present = %v, want %v", name, statErr == nil, want)
		}
	}
	if len(logger.warnings) != 0 {
		t.Fatalf("warnings = %v", logger.warnings)
	}
	missing, err := pruning.Prune(context.Background(), time.Now(), nil, types.OrchDir(filepath.Join(dir, "nowhere")), logger)
	if err != nil || missing != 0 {
		t.Fatalf("pruning a missing logs dir = %d, %v", missing, err)
	}
}
