package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEndsAgent(t *testing.T) {
	closed := hostClosedEvent(t)
	ends, err := server.EndsAgent(closed)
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
		got, err := server.EndsAgent(event)
		if err != nil || got != test.want {
			t.Errorf("endsAgent(%q) = %v, %v; want %v", test.state, got, err, test.want)
		}
	}
}

func TestActivityPatch(t *testing.T) {
	input, output := 12.0, 8.0
	event := transitionEvent(t, orchd.NotifyEventTransition{
		Type: orchd.Transition, NewState: orchd.TransitionStateWorking,
		Task: "task", Tokens: &orchd.TokenTotals{Input: orchd.Some(input), Output: orchd.Some(output)},
	})
	patch, err := server.ActivityPatch(event)
	if err != nil {
		t.Fatal(err)
	}
	if patch.State != orchd.AgentStateWorking {
		t.Fatalf("state patch = %#v", patch.State)
	}
	if patch.Task.Ptr() == nil || *patch.Task.Ptr() != "task" {
		t.Fatalf("task patch = %#v", patch.Task)
	}
	if tokens, set := patch.Tokens.Value(); !set || tokens.Input != 12 || tokens.Output != 8 || tokens.CacheRead != 0 || tokens.CacheWrite != 0 {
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
			got, ok := server.StateThere(test.row)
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
		Id: "agent-child", Name: "child", SpawnedBy: orchd.Some(spawnedBy), SpawnedByName: orchd.Some(spawnedByName),
		HeldBy: &struct {
			OrchId string  `json:"orchId"`
			Since  float64 `json:"since"`
		}{OrchId: "orch-holder"},
	}
	view.Environment.Host = orchd.HostIdentity{Id: "host-1", Name: "remote", Os: orchd.HostOsLinux}
	view.Environment.Space = orchd.Some(space)
	model, task, text := "model-a", "do work", "last output"
	row := &orchd.StatusRow{Model: model, Task: orchd.Some(task), LastText: orchd.Some(text), Cost: 1.25}
	event, err := server.EventFromRow(view, types.LinkedHost{ID: "host-1", Name: "remote"}, row, orchd.AgentStateIdle, orchd.AgentStateWorking, now)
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
	assertRowTransitionIdentity(t, transition, view)
	assertRowTransitionDetails(t, transition, now, model, task, text)
	assertRowTransitionOwners(t, transition, spawnedBy, spawnedByName)
}

func assertRowTransitionIdentity(t *testing.T, transition orchd.NotifyEventTransition, view orchd.AgentView) {
	t.Helper()
	if transition.Key != view.Id || !transition.Agent.Set || transition.Agent.Value != view.Name || transition.NewState != orchd.TransitionStateWorking || transition.OldState != orchd.AgentStateIdle {
		t.Fatalf("transition identity/state = %#v", transition)
	}
}

func assertRowTransitionDetails(t *testing.T, transition orchd.NotifyEventTransition, now time.Time, model, task, text string) {
	t.Helper()
	if transition.Ts != now.Format("2006-01-02T15:04:05.000Z") || !transition.Model.Set || transition.Model.Value != model || transition.Task != task || transition.LastText != text {
		t.Fatalf("transition details = %#v", transition)
	}
}

func assertRowTransitionOwners(t *testing.T, transition orchd.NotifyEventTransition, spawnedBy, spawnedByName string) {
	t.Helper()
	if transition.SpawnedBy != spawnedBy || transition.SpawnedByLabel != spawnedByName || transition.Holder != "orch-holder" {
		t.Fatalf("transition owners = %#v", transition)
	}
}

func transitionEvent(t *testing.T, value orchd.NotifyEventTransition) orchd.NotifyEvent {
	t.Helper()
	event, err := orchd.NewNotifyEventTransition(value)
	if err != nil {
		t.Fatal(err)
	}
	return event
}

func hostClosedEvent(t *testing.T) orchd.NotifyEvent {
	t.Helper()
	event, err := orchd.NewNotifyEventClosed(orchd.NotifyEventClosed{Type: orchd.NotifyEventClosedTypeClosed})
	if err != nil {
		t.Fatal(err)
	}
	return event
}
