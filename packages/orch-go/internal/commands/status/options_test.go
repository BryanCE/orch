package status_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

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
		id, name orchd.Optional[string]
		want     string
	}{
		{orchd.Optional[string]{}, orchd.Optional[string]{}, "-"},
		{orchd.Some(""), orchd.Some("x"), "-"},
		{orchd.Some("s1"), orchd.Some("main"), "main (s1)"},
		{orchd.Some("s1"), orchd.Some("s1"), "s1"},
		{orchd.Some("s1"), orchd.Optional[string]{}, "s1"},
	}
	for _, c := range cases {
		if got := status.FormatSpace(c.id, c.name); got != c.want {
			t.Errorf("FormatSpace(%v, %v) = %q, want %q", c.id, c.name, got, c.want)
		}
	}
}

func TestDisplaySpace(t *testing.T) {
	if got := status.DisplaySpace(orchd.Some("s1"), map[string]string{"s1": "main"}); got != "main (s1)" {
		t.Fatalf("DisplaySpace = %q", got)
	}
}

func TestCallerScopeOf(t *testing.T) {
	space := "s1"
	id := "a1"
	agent := status.CallerScopeOf(commands.CallerSelf{Id: orchd.Some(id), Kind: orchd.CallerKindAgent, Space: orchd.Some(space)})
	if !agent.Ceiling.Set || agent.Ceiling.Value != "s1" {
		t.Fatalf("an agent has no ceiling: %+v", agent)
	}
	operator := status.CallerScopeOf(commands.CallerSelf{Id: orchd.Some(id), Kind: orchd.CallerKindOperator, Space: orchd.Some(space)})
	if operator.Ceiling.Set {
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
	kept := status.ScopeFleetRows(rows, status.FleetScope{Caller: &status.CallerScope{ID: orchd.Some(me), Kind: orchd.CallerKindAgent}})
	if len(kept) != 2 || kept[0].Key != "me" || kept[1].Key != "a" {
		t.Fatalf("ScopeFleetRows kept %+v", kept)
	}
	hidden := status.ScopeFleetRows(rows, status.FleetScope{All: true, Hide: map[string]struct{}{"working": {}}})
	if len(hidden) != 0 {
		t.Fatalf("--hide kept %+v", hidden)
	}
	only := status.ScopeFleetRows(rows, status.FleetScope{All: true, Only: map[string]struct{}{"exited": {}}, AgentKey: orchd.Some("gone")})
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
	if !status.OwnsLiveWorker(rows, orchd.Some(me)) || status.OwnsLiveWorker(rows[:1], orchd.Some(me)) {
		t.Fatal("OwnsLiveWorker")
	}
	if got := status.CallerNameLabel("ctx", rows[0], orchd.Some(me), true); got != "ctx (you, orch)" {
		t.Fatalf("CallerNameLabel = %q", got)
	}
	if got := status.CallerNameLabel("ctx", rows[0], orchd.Some(me), false); got != "ctx (you)" {
		t.Fatalf("CallerNameLabel = %q", got)
	}
	if got := status.CallerNameLabel("w", rows[1], orchd.Some(me), true); got != "w" {
		t.Fatalf("CallerNameLabel = %q", got)
	}
}

func TestFormatNoRowsMessage(t *testing.T) {
	got := status.FormatNoRowsMessage(status.NoRowsInfo{OtherLive: 1, Roots: status.RootTally{Terminals: status.RootCount{Yours: true, Others: 2}}})
	want := "you hold 0 agents; 3 terminals: yours and 2 others; 1 live agent belongs to other orchs\n"
	if got != want {
		t.Fatalf("FormatNoRowsMessage = %q, want %q", got, want)
	}
	got = status.FormatNoRowsMessage(status.NoRowsInfo{OtherLive: 2, Roots: status.RootTally{Sessions: status.RootCount{Others: 1}}})
	want = "you hold 0 agents; 1 harness session: 1 other; 2 live agents belong to other orchs\n"
	if got != want {
		t.Fatalf("FormatNoRowsMessage = %q, want %q", got, want)
	}
}

func TestReadNameList(t *testing.T) {
	at := cli.CommandAt{}
	names, err := status.ReadNameList(at, "--hide", orchd.Some(" Owner, ENV ,"))
	if err != nil || len(names) != 2 || names[0] != "owner" || names[1] != "env" {
		t.Fatalf("ReadNameList = %v, %v", names, err)
	}
	if names, err := status.ReadNameList(at, "--hide", orchd.Optional[string]{}); names != nil || err != nil {
		t.Fatalf("an absent flag read %v, %v", names, err)
	}
	if _, err := status.ReadNameList(at, "--hide", orchd.Some(" , ")); err == nil {
		t.Fatal("an empty list was accepted")
	}
}

func TestFilterRowKeys(t *testing.T) {
	rows := rowsOf(t, `[{"key":"a","alive":true,"exited":false,"state":"working"}]`)
	visible := status.FilterRowKeys(rows[0], map[string]struct{}{"id": {}, "state": {}})
	text, err := json.Marshal(visible)
	if err != nil {
		t.Fatal(err)
	}
	keys := keysOf(t, string(text))
	for _, key := range keys {
		if key == "key" || key == "agentId" || key == "state" || key == "stateFallback" || key == "exited" {
			t.Fatalf("a hidden column's key stayed: %v", keys)
		}
	}
	if !slices.Contains(keys, "alive") {
		t.Fatalf("a shown key was dropped: %v", keys)
	}
}

func TestParseStatusOptions(t *testing.T) {
	options, err := status.ParseStatusOptions([]string{"--json", "--only=Done,working", "--hide=owner,idle", "--agent= ctx ", "--space=s1"})
	if err != nil {
		t.Fatal(err)
	}
	if !options.JSON || options.Live || options.Agent != orchd.Some("ctx") || options.Space != orchd.Some("s1") {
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
}

func TestParseStatusOptionsRefusesBadArguments(t *testing.T) {
	if _, err := status.ParseStatusOptions([]string{"extra"}); err == nil {
		t.Fatal("a positional was accepted")
	}
	if _, err := status.ParseStatusOptions([]string{"--agent="}); err == nil {
		t.Fatal("an empty --agent was accepted")
	}
}

func TestStatusHideOfNothing(t *testing.T) {
	if hide := status.StatusHideOf(nil); len(hide.Columns) != 0 || len(hide.States) != 0 {
		t.Fatalf("statusHide(nil) = %+v", hide)
	}
}
