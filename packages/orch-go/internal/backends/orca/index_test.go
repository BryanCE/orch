package orca_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const terminalList = `{"terminals":[` +
	`{"handle":"h1","ptyId":null,"worktreeId":"w1","worktreePath":"/w","branch":"main","tabId":"t1","leafId":"l1","title":"one","connected":true,"writable":true,"lastOutputAt":null},` +
	`{"handle":"h2","ptyId":null,"worktreeId":"w1","worktreePath":"/w","branch":"main","tabId":"t1","leafId":"l2","title":null,"connected":true,"writable":true,"lastOutputAt":null}]}`

// fakeOrca answers Orca commands with envelopes: the answers by the command's leading words, and every
// command recorded.
type fakeOrca struct {
	answers map[string]string
	calls   [][]string
	fail    func(args []string) error
}

func (f *fakeOrca) executor(_ context.Context, _ string, args []string, _ types.ExecFileSyncOptionsWithStringEncoding, _ types.RetryPolicy) (string, error) {
	f.calls = append(f.calls, args)
	if f.fail != nil {
		if err := f.fail(args); err != nil {
			return "", err
		}
	}
	result := "{}"
	for prefix, answer := range f.answers {
		if strings.HasPrefix(strings.Join(args, " "), prefix) {
			result = answer
		}
	}
	return `{"id":"1","ok":true,"result":` + result + `}`, nil
}

func newBackend(f *fakeOrca, env map[string]string) *orca.OrcaBackend {
	return orca.OrcaBackendOf(context.Background(), f.executor, func(name string) string { return env[name] }, time.Now)
}

func TestIdentityNeedsPaneKeyAndAgentID(t *testing.T) {
	inside := newBackend(&fakeOrca{}, map[string]string{orca.OrcaPaneKey: "t1:l1"})
	outside := newBackend(&fakeOrca{}, nil)
	bad := "nope"
	if got := (*inside.Identity()).Current(&bad); got != nil {
		t.Fatalf("malformed id = %v", *got)
	}
	if got := (*outside.Identity()).Current(&bad); got != nil {
		t.Fatalf("outside = %v", *got)
	}
	if !inside.IsInsideSession() || outside.IsInsideSession() {
		t.Fatal("IsInsideSession disagrees with the pane key")
	}
}

func TestVersionAndServerInfo(t *testing.T) {
	version := `{"appVersion":"1.5.0"}`
	f := &fakeOrca{answers: map[string]string{"status": version}}
	backend := newBackend(f, nil)
	if (*backend.Roles().VersionInfo).Supported() != ">=1.4.0" {
		t.Fatalf("supported = %q", (*backend.Roles().VersionInfo).Supported())
	}
	report, err := (*backend.Roles().ServerInfo).Running(context.Background())
	if err != nil || report == nil || !report.Version.Set || report.Version.Value != "1.5.0" || report.Compatible.Set {
		t.Fatalf("report = %#v, err = %v", report, err)
	}
}

func TestSubmitAndKeys(t *testing.T) {
	f := &fakeOrca{}
	backend := newBackend(f, nil)
	ctx := context.Background()
	if err := (*backend.Roles().AgentInput).Submit(ctx, "h1", "hello"); err != nil {
		t.Fatal(err)
	}
	if err := (*backend.Roles().AgentInput).SendKeys(ctx, "h1", []string{"C-c"}); err != nil {
		t.Fatal(err)
	}
	if err := (*backend.Roles().AgentInput).SendKeys(ctx, "h1", []string{"Escape", "C-a", "x"}); err != nil {
		t.Fatal(err)
	}
	if err := (*backend.Roles().AgentInput).Focus(ctx, "h1"); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"terminal", "send", "--terminal", "h1", "--text", "hello", "--enter", "--json"},
		{"terminal", "send", "--terminal", "h1", "--interrupt", "--json"},
		{"terminal", "send", "--terminal", "h1", "--text", "\x1b\x01x", "--json"},
		{"terminal", "switch", "--terminal", "h1", "--json"},
	}
	if len(f.calls) != len(want) {
		t.Fatalf("calls = %#v", f.calls)
	}
	for index := range want {
		if !slices.Equal(f.calls[index], want[index]) {
			t.Fatalf("call %d = %#v", index, f.calls[index])
		}
	}
}

func TestGoneHandleBecomesAgentGone(t *testing.T) {
	f := &fakeOrca{}
	backend := newBackend(f, nil)
	failing := orca.NewOrcaCli(context.Background(), func(context.Context, string, []string, types.ExecFileSyncOptionsWithStringEncoding, types.RetryPolicy) (string, error) {
		return `{"id":"1","ok":false,"error":{"code":"terminal_gone","message":"gone"}}`, nil
	}, nil)
	backend.SetCli(failing)
	err := (*backend.Roles().AgentInput).Focus(context.Background(), "h9")
	if !control.IsAgentGone(err) || err.Error() != "cannot reach h9: orca reports terminal_gone" {
		t.Fatalf("err = %v", err)
	}
}

func TestForegroundOfUnlistedTerminalIsGone(t *testing.T) {
	f := &fakeOrca{answers: map[string]string{"terminal list": terminalList}}
	backend := newBackend(f, nil)
	_, err := (*backend.Roles().Foreground).Read(context.Background(), "missing")
	if !control.IsAgentGone(err) || err.Error() != "cannot reach missing: orca terminal is not listed" {
		t.Fatalf("err = %v", err)
	}
	got, err := (*backend.Roles().Foreground).Read(context.Background(), "h1")
	if err != nil || got.ForegroundPID.Set || len(got.Processes) != 0 {
		t.Fatalf("foreground = %#v, err = %v", got, err)
	}
}

func TestPlacementOpenCreatesSplitsAndFindsTab(t *testing.T) {
	f := &fakeOrca{answers: map[string]string{
		"terminal create": `{"handle":"hNew","tabId":"tNew"}`,
		"terminal split":  `{"handle":"hSplit"}`,
		"terminal list":   terminalList,
	}}
	backend := newBackend(f, nil)
	ctx := context.Background()
	workspace := "w1"
	created, err := (*backend.Roles().Placement).Open(ctx, types.PlacementRequest[orca.OrcaHandle]{Cwd: "/work", Workspace: orchd.Some(workspace)})
	if err != nil || created.Handle != "hNew" {
		t.Fatalf("created = %#v, err = %v", created, err)
	}
	if !slices.Equal(f.calls[0], []string{"terminal", "create", "--worktree", "id:w1", "--json"}) {
		t.Fatalf("create call = %#v", f.calls[0])
	}
	target := orca.OrcaHandle("h1")
	right := types.BackendSplitRight
	split, err := (*backend.Roles().Placement).Open(ctx, types.PlacementRequest[orca.OrcaHandle]{Cwd: "/work", TargetHandle: &target, Split: orchd.Some(right)})
	if err != nil || split.Handle != "hSplit" {
		t.Fatalf("split = %#v, err = %v", split, err)
	}
	if !slices.Equal(f.calls[1], []string{"terminal", "split", "--terminal", "h1", "--direction", "horizontal", "--json"}) {
		t.Fatalf("split call = %#v", f.calls[1])
	}
	group := "t1"
	below, err := (*backend.Roles().Placement).Open(ctx, types.PlacementRequest[orca.OrcaHandle]{Cwd: "/work", Group: orchd.Some(group)})
	if err != nil || below.Handle != "hSplit" {
		t.Fatalf("below = %#v, err = %v", below, err)
	}
	missing := "tX"
	_, err = (*backend.Roles().Placement).Open(ctx, types.PlacementRequest[orca.OrcaHandle]{Cwd: "/work", Group: orchd.Some(missing)})
	if !control.IsAgentGone(err) || err.Error() != "cannot reach tX: orca tab is not listed" {
		t.Fatalf("err = %v", err)
	}
}

func TestPlacementCloseReturnsFailure(t *testing.T) {
	f := &fakeOrca{fail: func([]string) error { return context.Canceled }}
	backend := newBackend(f, nil)
	if err := (*backend.Roles().Placement).Close(context.Background(), "h1"); err == nil || !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Fatalf("close error = %v", err)
	}
}

func TestCommandPlacementTypesLaunchLineIntoAdoptedTerminal(t *testing.T) {
	f := &fakeOrca{}
	backend := newBackend(f, nil)
	into := orca.OrcaHandle("h1")
	got, err := (*backend.Roles().CommandPlacement).Open(context.Background(), types.CommandPlacementRequest[orca.OrcaHandle]{
		PlacementRequest: types.PlacementRequest[orca.OrcaHandle]{Cwd: "/work dir", Env: map[string]string{"B": "2", "A": "1"}},
		Command:          []string{"pi", "--x"},
		IntoHandle:       &into,
	})
	if err != nil || got.Handle != "h1" {
		t.Fatalf("got = %#v, err = %v", got, err)
	}
	line := "cd '/work dir' && env A='1' B='2' " + util.ShellLine([]string{"pi", "--x"})
	want := []string{"terminal", "send", "--terminal", "h1", "--text", line, "--enter", "--json"}
	if len(f.calls) != 1 || !slices.Equal(f.calls[0], want) {
		t.Fatalf("calls = %#v", f.calls)
	}
}

func TestInventoryListsCurrentAndCoordinates(t *testing.T) {
	f := &fakeOrca{answers: map[string]string{"terminal list": terminalList}}
	backend := newBackend(f, map[string]string{orca.OrcaPaneKey: "t1:l2"})
	assertCurrentInventoryRow(t, backend)
	assertInventoryRows(t, backend)
	assertCoordinateLookups(t, backend)
}

func assertCurrentInventoryRow(t *testing.T, backend *orca.OrcaBackend) {
	t.Helper()
	current, err := (*backend.Roles().PlacementInventory).Current(context.Background())
	if err != nil || current == nil || current.Handle != orca.OrcaHandle("h2") || current.Group.Value != "t1" || current.Workspace.Value != "w1" {
		t.Fatalf("current = %#v, err = %v", current, err)
	}
}

func assertInventoryRows(t *testing.T, backend *orca.OrcaBackend) {
	t.Helper()
	list, err := (*backend.Roles().PlacementInventory).List(context.Background())
	if err != nil || len(list) != 2 || !list[0].Name.Set || list[0].Name.Value != "one" || list[1].Name.Set {
		t.Fatalf("list = %#v, err = %v", list, err)
	}
}

func assertCoordinateLookups(t *testing.T, backend *orca.OrcaBackend) {
	t.Helper()
	ctx := context.Background()
	workspace, err := (*backend.Roles().PlacementInventory).CoordinateOf(ctx, "h2")
	if err != nil || workspace != orchd.Some("w1") {
		t.Fatalf("workspace = %v, err = %v", workspace, err)
	}
	none, err := (*backend.Roles().PlacementInventory).CoordinateOf(ctx, "zzz")
	if err != nil || none.Set {
		t.Fatalf("none = %v, err = %v", none, err)
	}
}

func TestScreenReadsTail(t *testing.T) {
	f := &fakeOrca{answers: map[string]string{"terminal read": `{"tail":["a","b","c"]}`}}
	backend := newBackend(f, nil)
	ctx := context.Background()
	got, err := (*backend.Roles().Screen).Read(ctx, "h1", 2)
	if err != nil || got != "b\nc" {
		t.Fatalf("got = %q, err = %v", got, err)
	}
	none, err := (*backend.Roles().Screen).Read(ctx, "h1", 0)
	if err != nil || none != "" {
		t.Fatalf("none = %q, err = %v", none, err)
	}
}

func TestLabelRenamesTerminal(t *testing.T) {
	f := &fakeOrca{}
	backend := newBackend(f, nil)
	if err := (*backend.Roles().Labeling).SetLabel(context.Background(), "h1", "name"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.calls[0], []string{"terminal", "rename", "--terminal", "h1", "--title", "name", "--json"}) {
		t.Fatalf("call = %#v", f.calls[0])
	}
}

func TestGroupHome(t *testing.T) {
	f := &fakeOrca{answers: map[string]string{
		"terminal create": `{"handle":"h1","tabId":"t1"}`,
		"terminal list":   terminalList,
	}}
	backend := newBackend(f, nil)
	assertGroupListing(t, backend)
	assertGroupCreate(t, f, backend)
	assertGroupActions(t, backend)
}

func assertGroupListing(t *testing.T, backend *orca.OrcaBackend) {
	t.Helper()
	groups, err := (*backend.Roles().GroupHome).List(context.Background())
	if err != nil || len(groups) != 1 || groups[0].Id != "t1" || groups[0].PlacementCount.Value != 2 || groups[0].Focused {
		t.Fatalf("groups = %#v, err = %v", groups, err)
	}
}

func assertGroupCreate(t *testing.T, f *fakeOrca, backend *orca.OrcaBackend) {
	t.Helper()
	label := "lead"
	created, err := (*backend.Roles().GroupHome).Create(context.Background(), types.CreateGroupRequest{Cwd: "/work", Label: orchd.Some(label)})
	if err != nil || created.RootHandle != "h1" || created.Group.Id != "t1" {
		t.Fatalf("created = %#v, err = %v", created, err)
	}
	wantCreate := []string{"terminal", "create", "--worktree", "path:/work", "--title", "lead", "--json"}
	if !slices.ContainsFunc(f.calls, func(call []string) bool { return slices.Equal(call, wantCreate) }) {
		t.Fatalf("calls = %#v", f.calls)
	}
}

func assertGroupActions(t *testing.T, backend *orca.OrcaBackend) {
	t.Helper()
	ctx := context.Background()
	if err := (*backend.Roles().GroupHome).Rename(ctx, "t1", "new"); err != nil {
		t.Fatal(err)
	}
	if err := (*backend.Roles().GroupHome).Close(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	if err := (*backend.Roles().GroupHome).Focus(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	if err := (*backend.Roles().GroupHome).Focus(ctx, "tX"); !control.IsAgentGone(err) {
		t.Fatalf("err = %v", err)
	}
	if err := (*backend.Roles().GroupHome).Move(ctx, types.MoveRequest[orca.OrcaHandle]{}); err == nil || err.Error() != "orca cannot move a terminal between tabs" {
		t.Fatalf("err = %v", err)
	}
}

func TestGroupLayoutStacksEqualRects(t *testing.T) {
	f := &fakeOrca{answers: map[string]string{"terminal list": terminalList}}
	backend := newBackend(f, nil)
	layout, err := (*backend.Roles().GroupLayout).Read(context.Background(), "t1")
	if err != nil || layout.Group != "t1" || len(layout.Placements) != 2 {
		t.Fatalf("layout = %#v, err = %v", layout, err)
	}
	raw, _ := json.Marshal(layout.Placements[1].Rect)
	if string(raw) != `{"width":1,"height":1,"x":0,"y":1}` {
		t.Fatalf("rect = %s", raw)
	}
	if _, err := (*backend.Roles().GroupLayout).Read(context.Background(), "tX"); err == nil || err.Error() != "no terminals on tab tX" {
		t.Fatalf("err = %v", err)
	}
}

func TestAbsentRolesAreNil(t *testing.T) {
	backend := newBackend(&fakeOrca{}, nil)
	if backend.Roles().HandleLookup != nil || backend.Roles().LogPruning != nil || backend.Roles().Relaunching != nil || backend.Roles().Zooming != nil ||
		backend.Roles().AgentNaming != nil || backend.Roles().SpaceHome != nil {
		t.Fatal("a role Orca lacks is present")
	}
	if backend.ID() != types.BackendIdOrca || len(backend.Offers()) != 1 || !backend.Install().DocsUrl.Set {
		t.Fatal("backend identity is wrong")
	}
}
