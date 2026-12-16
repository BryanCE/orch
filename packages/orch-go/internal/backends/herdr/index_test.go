package herdr_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeHarness is a harness whose interactive argv is fixed, so a launch is known.
type fakeHarness struct{ argv []string }

func (h fakeHarness) InteractiveArgv(types.SpawnOpts) ([]string, error) { return h.argv, nil }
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

// newTestBackend composes a backend inside a herdr pane whose herdr runs through a recorder.
func newTestBackend(reply func(run.Command) ([]byte, error)) (*herdr.HerdrBackend, *run.Recorder) {
	recorder := &run.Recorder{Reply: reply}
	env := map[string]string{"HERDR_ENV": "1", "HERDR_PANE_ID": "p0"}
	cli := herdr.CreateHerdrCli(context.Background(), recorder.Run, time.Now, func(types.ToolExecRecord) {})
	return herdr.NewHerdrBackendOnCli(cli, func(name string) string { return env[name] }), recorder
}

func replyWith(output string) func(run.Command) ([]byte, error) {
	return func(run.Command) ([]byte, error) { return []byte(output), nil }
}

func TestPaneNameFromAdapterAndKey(t *testing.T) {
	adapter := types.AgentAdapter{Id: orchd.Pi}
	cases := []struct {
		name string
		opts types.BackendSpawnOpts
		want string
	}{
		{"key lowercased", types.BackendSpawnOpts{Key: orchd.Some("AB-12")}, "pi-ab-12"},
		{"leading digits dropped", types.BackendSpawnOpts{Key: orchd.Some("1x")}, "pi-x"},
		{"no key", types.BackendSpawnOpts{}, "pi-agent"},
		{"given name wins", types.BackendSpawnOpts{Name: orchd.Some("given"), Key: orchd.Some("ab")}, "given"},
		{"truncated to 32", types.BackendSpawnOpts{Key: orchd.Some(strings.Repeat("a", 40))}, "pi-" + strings.Repeat("a", 29)},
	}
	for _, c := range cases {
		if got := herdr.PaneName(adapter, c.opts); got != c.want {
			t.Errorf("%s: paneName = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestForegroundReadsProcessInfo(t *testing.T) {
	backend, _ := newTestBackend(replyWith(`{"result":{"process_info":{"shell_pid":123,"foreground_process_group_id":456,"foreground_processes":[{"name":"vim"},{}]}}}`))
	got, err := (*backend.Roles().Foreground).Read(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.ShellPID.Set || got.ShellPID.Value != 123 || !got.ForegroundPID.Set || got.ForegroundPID.Value != 456 {
		t.Fatalf("pids = %#v", got)
	}
	if !slices.Equal(got.Processes, []string{"vim", "undefined"}) {
		t.Fatalf("processes = %#v", got.Processes)
	}
}

func TestPlacementOpenSplitsTargetPane(t *testing.T) {
	backend, recorder := newTestBackend(replyWith(`{"pane":{"pane_id":"p9"}}`))
	target := types.PlacedHandle("p1")
	right := types.BackendSplitRight
	got, err := (*backend.Roles().Placement).Open(context.Background(), types.PlacementRequest[types.PlacedHandle]{
		Cwd:          "/w",
		Workspace:    orchd.Some("ws"),
		Split:        orchd.Some(right),
		TargetHandle: &target,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Handle != "p9" {
		t.Fatalf("handle = %q", got.Handle)
	}
	want := []string{"pane", "split", "p1", "--direction", "right", "--cwd", "/w", "--no-focus"}
	if !slices.Equal(recorder.Calls[0].Args, want) {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestPlacementOpenNeedsWorkspaceForNewTab(t *testing.T) {
	backend, _ := newTestBackend(nil)
	_, err := (*backend.Roles().Placement).Open(context.Background(), types.PlacementRequest[types.PlacedHandle]{Cwd: "/w"})
	if err == nil || err.Error() != "no herdr workspace was resolved for this placement" {
		t.Fatalf("err = %v", err)
	}
}

func TestGroupHomeCreateReadsTabAndRootPane(t *testing.T) {
	backend, recorder := newTestBackend(replyWith(`{"tab":{"tab_id":"t1","label":"work"},"root_pane":{"pane_id":"p1"}}`))
	label := "work"
	got, err := (*backend.Roles().GroupHome).Create(context.Background(), types.CreateGroupRequest{Workspace: orchd.Some("ws"), Cwd: "/w", Label: orchd.Some(label)})
	if err != nil {
		t.Fatal(err)
	}
	if got.Group.Id != "t1" || !got.Group.Label.Set || got.Group.Label.Value != "work" || got.RootHandle != "p1" {
		t.Fatalf("created = %#v", got)
	}
	want := []string{"tab", "create", "--workspace", "ws", "--cwd", "/w", "--no-focus", "--label", "work"}
	if !slices.Equal(recorder.Calls[0].Args, want) {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestSpaceHomeCreateLabelsWorkspaceForSubject(t *testing.T) {
	backend, recorder := newTestBackend(replyWith(`{"workspace":{"workspace_id":"w1"},"root_pane":{"tab_id":"t1","pane_id":"p1"}}`))
	subject := types.SpaceHome{Space: "Alpha Team"}
	got, err := (*backend.Roles().SpaceHome).Create(context.Background(), subject, types.CreateHomeRequest{Cwd: "/w"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Coordinate != "w1" || got.RootGroup != "t1" || got.RootHandle != "p1" {
		t.Fatalf("created = %#v", got)
	}
	if !slices.Equal(recorder.Calls[0].Args, []string{"workspace", "create", "--cwd", "/w", "--no-focus", "--label", "orch-space-alpha-team"}) {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestReportGoneHandleBecomesAgentGone(t *testing.T) {
	code := "pane_not_found"
	err := backends.GoneHandle[*herdr.HerdrCommandError](func() error { return &herdr.HerdrCommandError{Code: orchd.Some(code), message: "gone"} }, "p1", "herdr", herdr.IsGoneHandleCode, func(command *herdr.HerdrCommandError) orchd.Optional[string] { return command.Code })
	var gone *control.AgentGoneError
	if !errors.As(err, &gone) {
		t.Fatalf("err = %#v, want an AgentGoneError", err)
	}
}

func TestSubmitRunsTextInPane(t *testing.T) {
	backend, recorder := newTestBackend(nil)
	if err := (*backend.Roles().AgentInput).Submit(context.Background(), "p1", "hello"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(recorder.Calls[0].Args, []string{"pane", "run", "p1", "hello"}) {
		t.Fatalf("args = %#v", recorder.Calls[0].Args)
	}
}

func TestLaunchArgsDropProgramAndRefuseControlCharacters(t *testing.T) {
	backend, _ := newTestBackend(nil)
	adapter := types.AgentAdapter{Id: orchd.Pi, Harness: fakeHarness{argv: []string{"pi", "--x"}}}
	got, err := backend.launchArgs(adapter, types.BackendSpawnOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"--x"}) {
		t.Fatalf("args = %#v", got)
	}
	bad := types.AgentAdapter{Id: orchd.Pi, Harness: fakeHarness{argv: []string{"pi", "a\x01b"}}}
	if _, err := backend.launchArgs(bad, types.BackendSpawnOpts{}); err == nil || !strings.Contains(err.Error(), "control characters") {
		t.Fatalf("err = %v", err)
	}
}

func TestSpawnOpensPaneNamesAgentAndStartsHarness(t *testing.T) {
	backend, recorder := newTestBackend(func(command run.Command) ([]byte, error) {
		switch strings.Join(command.Args[:2], " ") {
		case "tab create":
			return []byte(`{"pane":{"pane_id":"p9"}}`), nil
		case "agent list":
			return []byte(`{"agents":[]}`), nil
		default:
			return nil, nil
		}
	})
	adapter := types.AgentAdapter{Id: orchd.Pi, Harness: fakeHarness{argv: []string{"pi", "--x"}}}
	cwd := "/w"
	key := "k1"
	opts := types.BackendSpawnOpts{OrchDir: "/orch", Project: "proj", Key: orchd.Some(key), Cwd: cwd, Workspace: orchd.Some("ws")}
	got, err := backend.Spawn(context.Background(), adapter, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got != "p9" {
		t.Fatalf("handle = %q", got)
	}
	start := []string{"agent", "start", "pi-k1", "--kind", "pi", "--pane", "p9", "--timeout", fmt.Sprint(backends.PlexerAgentStartMs), "--", "--x"}
	found := false
	for _, call := range recorder.Calls {
		if slices.Equal(call.Args, start) {
			found = true
		}
	}
	if !found {
		t.Fatalf("no agent start among %#v", recorder.Calls)
	}
}
