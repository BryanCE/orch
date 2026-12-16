package tmux_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// fakeHarness is a harness whose launch argv is fixed, so a spawn's command is known.
type fakeHarness struct{}

func (fakeHarness) InteractiveArgv(types.SpawnOpts) ([]string, error) {
	return []string{"pi", "--x"}, nil
}
func (fakeHarness) HeadlessCmd(string, types.SpawnOpts) ([]string, error) {
	return nil, nil
}
func (fakeHarness) DetectState(context.Context, types.StateDetectionInput) (orchd.AgentState, error) {
	return "", nil
}
func (fakeHarness) Message(types.MessageRequest) *types.AdapterCommand { return nil }
func (fakeHarness) ExtractResult(context.Context, types.ResultExtractionInput) (orchd.Optional[string], error) {
	return orchd.Optional[string]{}, nil
}

// newTestBackend composes a backend inside a tmux pane whose tmux runs through a recorder.
func newTestBackend(reply func(run.Command) ([]byte, error)) (*tmux.TmuxBackend, *run.Recorder) {
	recorder := &run.Recorder{Reply: reply}
	env := map[string]string{"TMUX": "/tmp/tmux-1000/default,1,0", "TMUX_PANE": "%0"}
	backend := testBackend(recorder.Run, func(name string) string { return env[name] })
	return backend, recorder
}

func testBackend(runner run.Runner, getenv func(string) string) *tmux.TmuxBackend {
	observe := func(types.ToolExecRecord) {}
	now := time.Now
	homeExec := func(ctx context.Context, args []string) (string, error) {
		return tmux.ExecTmux(ctx, runner, observe, now, args)
	}
	return tmux.TmuxBackendOf(runner, getenv, homeExec, observe, now)
}

func replyWith(output string) func(run.Command) ([]byte, error) {
	return func(run.Command) ([]byte, error) { return []byte(output), nil }
}

func TestSubmitTypesTextThenEnter(t *testing.T) {
	backend, recorder := newTestBackend(nil)
	if err := (*backend.Roles().AgentInput).Submit(context.Background(), "%1", "hello"); err != nil {
		t.Fatal(err)
	}
	if len(recorder.Calls) != 2 {
		t.Fatalf("calls = %#v", recorder.Calls)
	}
	if !slices.Equal(recorder.Calls[0].Args, []string{"send-keys", "-t", "%1", "--", "hello"}) {
		t.Fatalf("first call = %#v", recorder.Calls[0])
	}
	if !slices.Equal(recorder.Calls[1].Args, []string{"send-keys", "-t", "%1", "--", "Enter"}) {
		t.Fatalf("second call = %#v", recorder.Calls[1])
	}
}

func TestForegroundReadsShellPidAndCommand(t *testing.T) {
	backend, _ := newTestBackend(func(command run.Command) ([]byte, error) {
		if slices.Contains(command.Args, "#{pane_pid}") {
			return []byte("4242\n"), nil
		}
		return []byte("vim\n"), nil
	})
	got, err := (*backend.Roles().Foreground).Read(context.Background(), "%1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.ShellPID.Set || got.ShellPID.Value != 4242 || got.ForegroundPID.Set {
		t.Fatalf("pids = %#v", got)
	}
	if !slices.Equal(got.Processes, []string{"vim"}) {
		t.Fatalf("processes = %#v", got.Processes)
	}
}

func TestPlacementOpenSplitsTargetWithSortedEnv(t *testing.T) {
	backend, recorder := newTestBackend(replyWith("%7\n"))
	target := tmux.TmuxHandle("%1")
	right := orchd.PaneActionMoveSplitRight
	got, err := (*backend.Roles().Placement).Open(context.Background(), types.PlacementRequest[tmux.TmuxHandle]{
		Cwd:          "/work",
		Split:        orchd.Some(right),
		TargetHandle: &target,
		Env:          map[string]string{"B": "2", "A": "1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Handle != "%7" {
		t.Fatalf("handle = %q", got.Handle)
	}
	want := []string{"split-window", "-t", "%1", "-h", "-P", "-F", "#{pane_id}", "-c", "/work", "-e", "A=1", "-e", "B=2", "--", "bash"}
	if !slices.Equal(recorder.Calls[0].Args, want) {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestPlacementOpenFailsWhenTmuxPrintsNoPane(t *testing.T) {
	backend, _ := newTestBackend(nil)
	target := tmux.TmuxHandle("%1")
	_, err := (*backend.Roles().Placement).Open(context.Background(), types.PlacementRequest[tmux.TmuxHandle]{Cwd: "/work", TargetHandle: &target})
	if err == nil || err.Error() != "tmux split-window returned no pane id" {
		t.Fatalf("err = %v", err)
	}
}

func TestCommandPlacementRunsCommandInGivenPane(t *testing.T) {
	backend, recorder := newTestBackend(nil)
	into := tmux.TmuxHandle("%1")
	got, err := (*backend.Roles().CommandPlacement).Open(context.Background(), types.CommandPlacementRequest[tmux.TmuxHandle]{
		PlacementRequest: types.PlacementRequest[tmux.TmuxHandle]{Cwd: "/work"},
		Command:          []string{"pi", "--x"},
		IntoHandle:       &into,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Handle != "%1" {
		t.Fatalf("handle = %q", got.Handle)
	}
	want := []string{"respawn-pane", "-k", "-t", "%1", "-c", "/work", "--", "bash", "-lc", util.ShellLine([]string{"pi", "--x"})}
	if !slices.Equal(recorder.Calls[0].Args, want) {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestSpawnLaunchesAdapterArgvInNewWindow(t *testing.T) {
	backend, recorder := newTestBackend(replyWith("%9\n"))
	cwd := "/work"
	key := "k1"
	adapter := types.AgentAdapter{Id: orchd.Pi, Harness: fakeHarness{}}
	opts := types.BackendSpawnOpts{OrchDir: "/orch", Project: "proj", Key: orchd.Some(key), Cwd: cwd}
	got, err := backend.Spawn(context.Background(), adapter, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got != "%9" {
		t.Fatalf("handle = %q", got)
	}
	launch := recorder.Calls[0].Args
	if !slices.Equal(launch[:6], []string{"new-window", "-P", "-F", "#{pane_id}", "-c", "/work"}) {
		t.Fatalf("launch = %#v", launch)
	}
	wantTail := []string{"--", "bash", "-lc", session.ShellCommand(types.ShellDialectPosix, []string{"pi", "--x"})}
	if !slices.Equal(launch[len(launch)-4:], wantTail) {
		t.Fatalf("launch tail = %#v", launch[len(launch)-4:])
	}
	if !slices.Equal(recorder.Calls[1].Args, []string{"set-option", "-p", "-t", "%9", "@orch_agent_key", "k1"}) {
		t.Fatalf("key stamp = %#v", recorder.Calls[1].Args)
	}
	if !slices.Equal(recorder.Calls[2].Args, []string{"set-option", "-p", "-t", "%9", "@orch_agent", "pi"}) {
		t.Fatalf("agent stamp = %#v", recorder.Calls[2].Args)
	}
}

func TestGroupHomeListGroupsPanesByWindow(t *testing.T) {
	backend, _ := newTestBackend(replyWith(strings.Join([]string{
		"%1\tmain\t@1\t2\tbuild\tt\t1\t1\t1\tk1\tpi\tworker",
		"%2\tmain\t@1\t2\tbuild\tt\t0\t1\t1\tk2\tpi\t",
		"%3\tmain\t@2\t3\tlogs\tt\t1\t0\t1\t\t\t",
	}, "\n") + "\n"))
	groups, err := (*backend.Roles().GroupHome).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("groups = %#v", groups)
	}
	requireBuildWindowGroup(t, groups[0])
}

// requireBuildWindowGroup checks the "@1" group that the tmux output above lists.
func requireBuildWindowGroup(t *testing.T, group orchd.BackendGroup) {
	t.Helper()
	if group.Id != "@1" || !group.Focused || !group.Label.Set || group.Label.Value != "build" || !group.Workspace.Set || group.Workspace.Value != "main" {
		t.Fatalf("group = %#v", group)
	}
	if !group.Number.Set || group.Number.Value != 2 || !group.PlacementCount.Set || group.PlacementCount.Value != 2 {
		t.Fatalf("group numbers = %#v", group)
	}
}

func TestSpaceHomeCreateNamesSessionFromSubject(t *testing.T) {
	backend, recorder := newTestBackend(replyWith("orch-space-alpha-team\t@3\t%4\n"))
	subject := types.SpaceHome{Space: "Alpha Team"}
	got, err := (*backend.Roles().SpaceHome).Create(context.Background(), subject, types.CreateHomeRequest{Cwd: "/w"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Coordinate != "orch-space-alpha-team" || got.RootGroup != "@3" || got.RootHandle != "%4" {
		t.Fatalf("created = %#v", got)
	}
	if !slices.Contains(recorder.Calls[0].Args, "orch-space-alpha-team") {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestSpaceHomeListUsesInjectedHomeExec(t *testing.T) {
	recorder := &run.Recorder{}
	var asked []string
	observe := func(types.ToolExecRecord) {}
	homeExec := func(_ context.Context, args []string) (string, error) {
		asked = args
		return "alpha\n\nbeta\n", nil
	}
	backend := tmux.TmuxBackendOf(recorder.Run, func(string) string { return "" }, homeExec, observe, time.Now)
	homes, err := (*backend.Roles().SpaceHome).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(homes) != 2 || homes[0].Coordinate != "alpha" || homes[1].Coordinate != "beta" {
		t.Fatalf("homes = %#v", homes)
	}
	if !slices.Equal(asked, []string{"list-sessions", "-F", "#{session_name}"}) || len(recorder.Calls) != 0 {
		t.Fatalf("asked = %#v, runner calls = %#v", asked, recorder.Calls)
	}
}

func TestIsInsideSessionReadsTmuxVariable(t *testing.T) {
	inside := testBackend(nil, func(name string) string { return map[string]string{"TMUX": "/s,1,0"}[name] })
	outside := testBackend(nil, func(string) string { return "" })
	if !inside.IsInsideSession() || outside.IsInsideSession() {
		t.Fatal("IsInsideSession did not read TMUX")
	}
}
