package held_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordingPtys is the PTYs orchd holds, as a test sees them.
type recordingPtys struct {
	written   []string
	known     int64
	relaunch  *int64
	relaunchs []string
}

func (p *recordingPtys) WriteToPid(pid int64, data string) bool {
	if pid != p.known {
		return false
	}
	p.written = append(p.written, data)
	return true
}

func (p *recordingPtys) RelaunchPid(_ context.Context, pid int64, args []string, _ map[string]*string) (*int64, error) {
	if pid != p.known {
		return nil, nil
	}
	p.relaunchs = append(p.relaunchs, strings.Join(args, " "))
	return p.relaunch, nil
}

// recordingHolder is a PTY holder that starts nothing and remembers what it was asked.
type recordingHolder struct {
	started types.HeldStartRequest
	pid     int64
	killed  []string
}

func (h *recordingHolder) Start(_ context.Context, _ string, request types.HeldStartRequest) (int64, error) {
	h.started = request
	return h.pid, nil
}

func (*recordingHolder) Has(types.HeldTerminal) bool { return false }

func (*recordingHolder) Snapshot(types.HeldTerminal) (string, error) { return "", nil }

func (*recordingHolder) Text(types.HeldTerminal, int64) (string, error) { return "", nil }

func (*recordingHolder) Subscribe(types.HeldTerminal, func(string), func(types.PtyExit)) (func(), error) {
	return func() {}, nil
}

func (*recordingHolder) Write(types.HeldTerminal, string) error { return nil }

func (*recordingHolder) Resize(types.HeldTerminal, int64, int64) error { return nil }

func (h *recordingHolder) Kill(id string) error {
	h.killed = append(h.killed, id)
	return nil
}

func (*recordingHolder) Count() int64 { return 0 }

func (*recordingHolder) Ids() []string { return nil }

func (*recordingHolder) KillAll() {}

func TestHeldPidReadsOnlyPositivePids(t *testing.T) {
	for handle, want := range map[held.HeldHandle]int64{"42": 42, " 7 ": 7} {
		if got := held.HeldPid(handle); got != orchd.Some(want) {
			t.Errorf("heldPid(%q) = %v, want %d", handle, got, want)
		}
	}
	for _, handle := range []held.HeldHandle{"", "0", "-3", "1.5", "abc", "NaN", "Infinity"} {
		if got := held.HeldPid(handle); got.Set {
			t.Errorf("heldPid(%q) = %d, want none", handle, got.Value)
		}
	}
}

func TestBackendOffersAndRefusesToSpawn(t *testing.T) {
	backend := held.NewHeldBackend(nil, os.Environ, run.Start)
	checkHeldBackendOffers(t, backend)
	checkHeldBackendRefusesSpawn(t, backend)
	checkHeldBackendRoles(t, backend)
}

// checkHeldBackendOffers checks the backend's ID, its stdio offers, availability and session placement.
func checkHeldBackendOffers(t *testing.T, backend *held.HeldBackend) {
	if backend.ID() != types.BackendIdHeld {
		t.Fatalf("ID = %s", backend.ID())
	}
	if offers := backend.Offers(); len(offers) != 2 || offers[0] != types.StdioKindTerminal || offers[1] != types.StdioKindPipes {
		t.Fatalf("offers = %v", offers)
	}
	if available, err := backend.IsAvailable(context.Background()); err != nil || available {
		t.Fatalf("IsAvailable = %v, %v", available, err)
	}
	if backend.IsInsideSession() {
		t.Fatal("a held agent is never inside a session")
	}
}

// checkHeldBackendRefusesSpawn checks that the backend refuses to spawn a claude agent.
func checkHeldBackendRefusesSpawn(t *testing.T, backend *held.HeldBackend) {
	_, err := backend.Spawn(context.Background(), types.AgentAdapter{Id: "claude"}, types.BackendSpawnOpts{})
	if err == nil || !strings.HasPrefix(err.Error(), "cannot spawn a held claude agent here: only orchd holds a PTY") {
		t.Fatalf("Spawn error = %v", err)
	}
}

// checkHeldBackendRoles checks which pane roles the backend has.
func checkHeldBackendRoles(t *testing.T, backend *held.HeldBackend) {
	if backend.Identity() != nil || backend.Roles().Placement != nil || backend.Roles().LogPruning != nil || backend.Roles().Screen != nil {
		t.Fatal("a held agent has no pane roles")
	}
	if backend.Roles().AgentInput == nil || backend.Roles().Relaunching == nil {
		t.Fatal("a held agent takes input and relaunches")
	}
}

func TestInputTypesIntoTheBoundPty(t *testing.T) {
	ptys := &recordingPtys{known: 99}
	input := *held.NewHeldBackend(ptys, os.Environ, run.Start).Roles().AgentInput
	ctx := context.Background()
	if err := input.Submit(ctx, "99", "hello"); err != nil {
		t.Fatal(err)
	}
	if err := input.SendKeys(ctx, "99", []string{"Up", "C-c", "x"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"hello", "\r", "\x1b[A", "\x03", "x"}
	if strings.Join(ptys.written, "|") != strings.Join(want, "|") {
		t.Fatalf("written = %q, want %q", ptys.written, want)
	}
	if err := input.Submit(ctx, "98", "x"); err == nil || err.Error() != "no PTY held here runs pid 98" {
		t.Fatalf("unknown pid error = %v", err)
	}
	if err := input.Submit(ctx, "nope", "x"); err == nil || err.Error() != "held handle nope is not a pid" {
		t.Fatalf("not a pid error = %v", err)
	}
	if err := input.Focus(ctx, "99"); err == nil || err.Error() != "held agent 99 has no pane to bring forward" {
		t.Fatalf("Focus error = %v", err)
	}
}

func TestInputWithoutBoundPtysSaysOnlyOrchdHoldsThem(t *testing.T) {
	err := (*held.NewHeldBackend(nil, os.Environ, run.Start).Roles().AgentInput).Submit(context.Background(), "5", "x")
	if err == nil || err.Error() != "only orchd holds PTYs, so only orchd can reach one" {
		t.Fatalf("error = %v", err)
	}
}

func TestRelaunchOfAnUnheldPidFails(t *testing.T) {
	_, err := (*held.NewHeldBackend(&recordingPtys{known: 1}, os.Environ, run.Start).Roles().Relaunching).Relaunch(context.Background(), "2", []string{"claude"}, types.BackendSpawnOpts{})
	if err == nil || err.Error() != "no PTY held here runs pid 2" {
		t.Fatalf("error = %v", err)
	}
}

func TestHeldKeyOfAcceptsOnlyAMintedID(t *testing.T) {
	id, err := shared.MintAgentId()
	if err != nil {
		t.Fatal(err)
	}
	adapter := types.AgentAdapter{Id: "claude"}
	if key, err := held.HeldKeyOf(adapter, types.BackendSpawnOpts{Key: orchd.Some(id)}); err != nil || key != id {
		t.Fatalf("HeldKeyOf = %q, %v", key, err)
	}
	bad := "not-an-id"
	if _, err := held.HeldKeyOf(adapter, types.BackendSpawnOpts{Key: orchd.Some(bad)}); err == nil || err.Error() != `cannot hold a claude agent under "not-an-id": a held agent runs under its minted id` {
		t.Fatalf("bad key error = %v", err)
	}
	if _, err := held.HeldKeyOf(adapter, types.BackendSpawnOpts{}); err == nil || !strings.Contains(err.Error(), "under undefined:") {
		t.Fatalf("missing key error = %v", err)
	}
}

func TestHeldCwdIsTheOptionOrTheWorkingDirectory(t *testing.T) {
	dir := "/somewhere"
	if got, err := held.HeldCwd(types.BackendSpawnOpts{Cwd: dir}); err != nil || got != dir {
		t.Fatalf("HeldCwd = %q, %v", got, err)
	}
	if got, err := held.HeldCwd(types.BackendSpawnOpts{}); err != nil || got == "" {
		t.Fatalf("HeldCwd without option = %q, %v", got, err)
	}
}

func TestHeldLaunchEnvAddsExtraOverTheProcessEnvironment(t *testing.T) {
	t.Setenv("ORCH_HELD_TEST_VARIABLE", "from-process")
	env := held.HeldLaunchEnv(types.BackendSpawnOpts{}, map[string]string{"ORCH_HELD_TEST_EXTRA": "from-extra"}, os.Environ)
	if env["ORCH_HELD_TEST_VARIABLE"] != "from-process" || env["ORCH_HELD_TEST_EXTRA"] != "from-extra" {
		t.Fatalf("env = %v", env)
	}
}

func TestHeldAgentEnvHasNoProcessEnvironment(t *testing.T) {
	t.Setenv("ORCH_HELD_TEST_VARIABLE", "from-process")
	if _, there := held.HeldAgentEnv(types.BackendSpawnOpts{})["ORCH_HELD_TEST_VARIABLE"]; there {
		t.Fatal("the agent's own variables hold orchd's environment")
	}
}

func TestHeldRecordingValid(t *testing.T) {
	if !held.HeldRecordingNewAgent.Valid() || !held.HeldRecordingExistingAgent.Valid() || held.HeldRecording("other").Valid() {
		t.Fatal("Valid names exactly the two recordings")
	}
}

func TestRecordHeldRefusesAnUnknownRecording(t *testing.T) {
	_, err := held.RecordHeld(context.Background(), hoststest.Here(t), nil, held.HeldRecording("bogus"), types.AgentAdapter{}, types.BackendSpawnOpts{}, "key", 1, func() time.Time { return time.UnixMilli(0) })
	if err == nil || err.Error() != "unknown held recording bogus" {
		t.Fatalf("error = %v", err)
	}
}

func TestStartHeldAgentKillsAnAgentItCannotRecord(t *testing.T) {
	id, err := shared.MintAgentId()
	if err != nil {
		t.Fatal(err)
	}
	holder := &recordingHolder{pid: 4321}
	cwd := t.TempDir()
	program := held.HeldProgram{File: "sh", Args: []string{"-c", "true"}}
	_, err = held.StartHeldAgent(context.Background(), hoststest.Here(t), nil, holder, types.AgentAdapter{Id: "claude"}, types.BackendSpawnOpts{Key: orchd.Some(id), Cwd: cwd}, held.HeldRecording("bogus"), &program, os.Environ, func() time.Time { return time.UnixMilli(0) })
	if err == nil || err.Error() != "unknown held recording bogus" {
		t.Fatalf("error = %v", err)
	}
	if len(holder.killed) != 1 || holder.killed[0] != id {
		t.Fatalf("killed = %v, want [%s]", holder.killed, id)
	}
	if holder.started.File != "sh" || holder.started.Cwd != cwd || len(holder.started.Args) != 2 {
		t.Fatalf("started = %+v", holder.started)
	}
}

func TestStartHeldAgentChecksTheKeyBeforeStarting(t *testing.T) {
	holder := &recordingHolder{}
	program := held.HeldProgram{File: "sh"}
	_, err := held.StartHeldAgent(context.Background(), hoststest.Here(t), nil, holder, types.AgentAdapter{Id: "claude"}, types.BackendSpawnOpts{}, held.HeldRecordingNewAgent, &program, os.Environ, func() time.Time { return time.UnixMilli(0) })
	if err == nil || holder.started.File != "" {
		t.Fatalf("started %+v after error %v", holder.started, err)
	}
}
