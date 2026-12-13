package status

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func statusText(value string) *string { return &value }

func rowsOf(t *testing.T, source string) []orchd.StatusRow {
	t.Helper()
	var rows []orchd.StatusRow
	if err := json.Unmarshal([]byte(source), &rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestFormatSpace(t *testing.T) {
	cases := []struct {
		id, name *string
		want     string
	}{
		{nil, nil, "-"},
		{statusText(""), statusText("x"), "-"},
		{statusText("s1"), statusText("main"), "main (s1)"},
		{statusText("s1"), statusText("s1"), "s1"},
		{statusText("s1"), nil, "s1"},
	}
	for _, c := range cases {
		if got := FormatSpace(c.id, c.name); got != c.want {
			t.Errorf("FormatSpace(%v, %v) = %q, want %q", c.id, c.name, got, c.want)
		}
	}
}

func TestDisplaySpace(t *testing.T) {
	if got := DisplaySpace(statusText("s1"), map[string]string{"s1": "main"}); got != "main (s1)" {
		t.Fatalf("DisplaySpace = %q", got)
	}
}

func TestCallerScopeOf(t *testing.T) {
	space := "s1"
	id := "a1"
	agent := CallerScopeOf(commands.CallerSelf{Id: &id, Kind: orchd.CallerKind("agent"), Space: &space})
	if agent.Ceiling == nil || *agent.Ceiling != "s1" {
		t.Fatalf("an agent has no ceiling: %+v", agent)
	}
	operator := CallerScopeOf(commands.CallerSelf{Id: &id, Kind: orchd.CallerKind("operator"), Space: &space})
	if operator.Ceiling != nil {
		t.Fatalf("an operator has a ceiling: %+v", operator)
	}
}

func TestScopeFleetRowsKeepsTheCallersFirst(t *testing.T) {
	rows := rowsOf(t, `[
		{"key":"a","managed":true,"owned":true,"alive":true,"exited":false,"state":"working"},
		{"key":"me","managed":true,"owned":true,"alive":true,"exited":false,"state":"working"},
		{"key":"gone","managed":true,"owned":true,"alive":false,"exited":true,"state":"working"},
		{"key":"theirs","managed":true,"owned":false,"alive":true,"exited":false,"state":"working"}
	]`)
	me := "me"
	kept := ScopeFleetRows(rows, FleetScope{Caller: &CallerScope{ID: &me, Kind: types.CallerKind("agent")}})
	if len(kept) != 2 || kept[0].Key != "me" || kept[1].Key != "a" {
		t.Fatalf("ScopeFleetRows kept %+v", kept)
	}
	hidden := ScopeFleetRows(rows, FleetScope{All: true, Hide: map[string]struct{}{"working": {}}})
	if len(hidden) != 0 {
		t.Fatalf("--hide kept %+v", hidden)
	}
	only := ScopeFleetRows(rows, FleetScope{All: true, Only: map[string]struct{}{"exited": {}}, AgentKey: statusText("gone")})
	if len(only) != 1 || only[0].Key != "gone" {
		t.Fatalf("--only kept %+v", only)
	}
}

func TestOwnsLiveWorkerAndCallerNameLabel(t *testing.T) {
	rows := rowsOf(t, `[
		{"key":"me","owned":true,"alive":true,"exited":false},
		{"key":"w","owned":true,"alive":true,"exited":false}
	]`)
	me := "me"
	if !OwnsLiveWorker(rows, &me) || OwnsLiveWorker(rows[:1], &me) {
		t.Fatal("OwnsLiveWorker")
	}
	if got := CallerNameLabel("ctx", rows[0], &me, true); got != "ctx (you, orch)" {
		t.Fatalf("CallerNameLabel = %q", got)
	}
	if got := CallerNameLabel("ctx", rows[0], &me, false); got != "ctx (you)" {
		t.Fatalf("CallerNameLabel = %q", got)
	}
	if got := CallerNameLabel("w", rows[1], &me, true); got != "w" {
		t.Fatalf("CallerNameLabel = %q", got)
	}
}

func TestFormatNoRowsMessage(t *testing.T) {
	got := FormatNoRowsMessage(NoRowsInfo{OtherLive: 1, Roots: RootTally{Terminals: RootCount{Yours: true, Others: 2}}})
	want := "you hold 0 agents; 3 terminals: yours and 2 others; 1 live agent belongs to other orchs\n"
	if got != want {
		t.Fatalf("FormatNoRowsMessage = %q, want %q", got, want)
	}
	got = FormatNoRowsMessage(NoRowsInfo{OtherLive: 2, Roots: RootTally{Sessions: RootCount{Others: 1}}})
	want = "you hold 0 agents; 1 harness session: 1 other; 2 live agents belong to other orchs\n"
	if got != want {
		t.Fatalf("FormatNoRowsMessage = %q, want %q", got, want)
	}
}

func TestDisplayStatusState(t *testing.T) {
	rows := rowsOf(t, `[
		{"key":"a","alive":true,"exited":false,"state":"working"},
		{"key":"b","alive":false,"exited":false,"state":"working"},
		{"key":"c","alive":true,"exited":true,"state":"working"}
	]`)
	if DisplayStatusState(rows[0]) != "working" || DisplayStatusState(rows[1]) != "exited" || DisplayStatusState(rows[2]) != "exited" {
		t.Fatal("DisplayStatusState")
	}
}

func TestReadNameList(t *testing.T) {
	at := cli.CommandAt{}
	names, err := ReadNameList(at, "--hide", statusText(" Owner, ENV ,"))
	if err != nil || len(names) != 2 || names[0] != "owner" || names[1] != "env" {
		t.Fatalf("ReadNameList = %v, %v", names, err)
	}
	if names, err := ReadNameList(at, "--hide", nil); names != nil || err != nil {
		t.Fatalf("an absent flag read %v, %v", names, err)
	}
	if _, err := ReadNameList(at, "--hide", statusText(" , ")); err == nil {
		t.Fatal("an empty list was accepted")
	}
}

func TestFilterRowKeys(t *testing.T) {
	rows := rowsOf(t, `[{"key":"a","alive":true,"exited":false,"state":"working"}]`)
	visible := FilterRowKeys(rows[0], map[string]struct{}{"id": {}, "state": {}})
	if _, has := visible["key"]; has {
		t.Fatalf("a hidden column's key stayed: %v", visible)
	}
	if _, has := visible["state"]; has {
		t.Fatalf("a hidden column's key stayed: %v", visible)
	}
	if _, has := visible["alive"]; !has {
		t.Fatalf("a shown key was dropped: %v", visible)
	}
}

func TestParseStatusOptions(t *testing.T) {
	options, err := ParseStatusOptions([]string{"--json", "--only=Done,working", "--hide=owner,idle", "--agent= ctx ", "--space=s1"})
	if err != nil {
		t.Fatal(err)
	}
	if !options.JSON || options.Live || options.Agent == nil || *options.Agent != "ctx" || options.Space == nil || *options.Space != "s1" {
		t.Fatalf("options = %+v", options)
	}
	if _, kept := options.Only["done"]; !kept || len(options.Only) != 2 {
		t.Fatalf("Only = %v", options.Only)
	}
	if _, column := options.Hide.Columns["owner"]; !column {
		t.Fatalf("Hide = %+v", options.Hide)
	}
	if _, state := options.Hide.States["idle"]; !state {
		t.Fatalf("Hide = %+v", options.Hide)
	}
	if _, err := ParseStatusOptions([]string{"extra"}); err == nil {
		t.Fatal("a positional was accepted")
	}
	if _, err := ParseStatusOptions([]string{"--agent="}); err == nil {
		t.Fatal("an empty --agent was accepted")
	}
}

func TestStatusHideOfNothing(t *testing.T) {
	if hide := statusHide(nil); len(hide.Columns) != 0 || len(hide.States) != 0 {
		t.Fatalf("statusHide(nil) = %+v", hide)
	}
}
