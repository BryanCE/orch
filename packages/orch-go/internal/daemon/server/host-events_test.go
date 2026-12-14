package server

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEndsAgent(t *testing.T) {
	closed := hostClosedEvent(t)
	ends, err := endsAgent(closed)
	if err != nil || !ends {
		t.Fatalf("endsAgent(closed) = %v, %v", ends, err)
	}
	for _, test := range []struct {
		state orchd.TransitionState
		want  bool
	}{
		{state: orchd.TransitionStateExited, want: true},
		{state: orchd.TransitionStateWorking, want: false},
	} {
		event := transitionEvent(t, orchd.NotifyEventTransition{Type: orchd.Transition, NewState: test.state})
		got, err := endsAgent(event)
		if err != nil || got != test.want {
			t.Errorf("endsAgent(%q) = %v, %v; want %v", test.state, got, err, test.want)
		}
	}
}

func TestActivityPatch(t *testing.T) {
	input, output := 12.0, 8.0
	event := transitionEvent(t, orchd.NotifyEventTransition{
		Type: orchd.Transition, NewState: orchd.TransitionStateWorking,
		Task: hostEventStringPointer("task"), Tokens: &orchd.TokenTotals{Input: &input, Output: &output},
	})
	patch, err := activityPatch(event)
	if err != nil {
		t.Fatal(err)
	}
	if patch.State == nil || *patch.State != orchd.AgentStateWorking {
		t.Fatalf("state patch = %#v", patch.State)
	}
	if patch.Task == nil || *patch.Task != "task" {
		t.Fatalf("task patch = %#v", patch.Task)
	}
	if patch.Tokens == nil || patch.Tokens.Input != 12 || patch.Tokens.Output != 8 || patch.Tokens.CacheRead != 0 || patch.Tokens.CacheWrite != 0 {
		t.Fatalf("token patch = %#v", patch.Tokens)
	}
}

func TestStateThere(t *testing.T) {
	for _, test := range []struct {
		name string
		row  *orchd.StatusRow
		want orchd.AgentState
		ok   bool
	}{
		{name: "missing", want: orchd.AgentStateExited, ok: true},
		{name: "exited", row: &orchd.StatusRow{Alive: true, Exited: true}, want: orchd.AgentStateExited, ok: true},
		{name: "not alive", row: &orchd.StatusRow{Alive: false}, want: orchd.AgentStateExited, ok: true},
		{name: "valid", row: &orchd.StatusRow{Alive: true, State: string(orchd.AgentStateWaiting)}, want: orchd.AgentStateWaiting, ok: true},
		{name: "unknown", row: &orchd.StatusRow{Alive: true, State: "junk"}, ok: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, ok := stateThere(test.row)
			if got != test.want || ok != test.ok {
				t.Fatalf("stateThere() = %q, %v; want %q, %v", got, ok, test.want, test.ok)
			}
		})
	}
}

func TestEventFromRow(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	space := "space-a"
	spawnedBy := "agent-parent"
	spawnedByName := "parent"
	view := orchd.AgentView{
		Id: "agent-child", Name: "child", SpawnedBy: &spawnedBy, SpawnedByName: &spawnedByName,
		HeldBy: &struct {
			OrchId string  `json:"orchId"`
			Since  float64 `json:"since"`
		}{OrchId: "orch-holder"},
	}
	view.Environment.Host = orchd.HostIdentity{Id: "host-1", Name: "remote", Os: orchd.HostOsLinux}
	view.Environment.Space = &space
	model, task, text := "model-a", "do work", "last output"
	row := &orchd.StatusRow{Model: model, Task: &task, LastText: &text, Cost: 1.25}
	event, err := eventFromRow(view, types.LinkedHost{ID: "host-1", Name: "remote"}, row, orchd.AgentStateIdle, orchd.AgentStateWorking, now)
	if err != nil {
		t.Fatal(err)
	}
	if kind, err := event.Kind(); err != nil || kind != orchd.NotifyEventKindTransition {
		t.Fatalf("event kind = %q, %v", kind, err)
	}
	transition, err := event.AsTransition()
	if err != nil {
		t.Fatal(err)
	}
	if transition.Key != view.Id || transition.Agent == nil || *transition.Agent != view.Name || transition.NewState != orchd.TransitionStateWorking || transition.OldState != orchd.AgentStateIdle {
		t.Fatalf("transition identity/state = %#v", transition)
	}
	if transition.Ts != now.Format("2006-01-02T15:04:05.000Z") || transition.Model == nil || *transition.Model != model || transition.Task == nil || *transition.Task != task || transition.LastText == nil || *transition.LastText != text {
		t.Fatalf("transition details = %#v", transition)
	}
	if transition.SpawnedBy == nil || *transition.SpawnedBy != spawnedBy || transition.SpawnedByLabel == nil || *transition.SpawnedByLabel != spawnedByName || transition.Holder == nil || *transition.Holder != "orch-holder" {
		t.Fatalf("transition owners = %#v", transition)
	}
}

func transitionEvent(t *testing.T, value orchd.NotifyEventTransition) orchd.NotifyEvent {
	t.Helper()
	var event orchd.NotifyEvent
	if err := event.FromNotifyEvent0(value); err != nil {
		t.Fatal(err)
	}
	return event
}

func hostClosedEvent(t *testing.T) orchd.NotifyEvent {
	t.Helper()
	var event orchd.NotifyEvent
	if err := event.FromNotifyEvent3(orchd.NotifyEventClosed{Type: orchd.NotifyEvent3TypeClosed}); err != nil {
		t.Fatal(err)
	}
	return event
}
