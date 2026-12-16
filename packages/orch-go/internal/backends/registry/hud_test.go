package registry_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// inactiveProvider never claims an agent, and fails the test if asked for its hud.
func inactiveProvider(t *testing.T) registry.PaneHudProvider {
	return registry.NewPaneHudProvider(
		func(context.Context, *types.AgentRecords, *string) bool { return false },
		func(context.Context, *types.AgentRecords, *string) types.PaneHud {
			t.Fatal("an inactive provider was asked for its hud")
			return nil
		},
	)
}

func TestActivePaneHudIsInertWhenNoProviderClaimsTheAgent(t *testing.T) {
	r := registry.RegistryWith([]registry.PaneHudProvider{inactiveProvider(t)})
	hud := r.ActivePaneHud(context.Background(), nil, nil)
	report := hud.StatusReporter(orchd.Optional[string]{})
	report(types.PaneStatusSnapshot{State: "working"})
	hud.Notify(types.BridgeNotifyEvent{}, types.NotificationSettings{})
	if answered := <-hud.ReadLabels(func(orchd.PaneLabels) { t.Fatal("the inert hud read labels") }); answered {
		t.Fatal("the inert hud answered that it read labels")
	}
}

func TestActivePaneHudUsesTheFirstActiveProvider(t *testing.T) {
	var calls []string
	provider := func(name string, active bool) registry.PaneHudProvider {
		return registry.NewPaneHudProvider(
			func(context.Context, *types.AgentRecords, *string) bool { return active },
			func(_ context.Context, _ *types.AgentRecords, id *string) types.PaneHud {
				return registry.NewProviderHud(
					func(paneID orchd.Optional[string]) func(types.PaneStatusSnapshot) {
						return func(snapshot types.PaneStatusSnapshot) {
							calls = append(calls, name+":status:"+paneID.Value+":"+snapshot.State)
						}
					},
					func(types.BridgeNotifyEvent, types.NotificationSettings) { calls = append(calls, name+":notify:"+*id) },
					func(func(orchd.PaneLabels)) <-chan bool {
						answer := make(chan bool, 1)
						answer <- true
						return answer
					},
				)
			},
		)
	}
	r := registry.RegistryWith([]registry.PaneHudProvider{provider("first", false), provider("second", true), provider("third", true)})
	id, pane := "agent", "pane"
	hud := r.ActivePaneHud(context.Background(), nil, &id)
	hud.StatusReporter(orchd.Some(pane))(types.PaneStatusSnapshot{State: "done"})
	hud.Notify(types.BridgeNotifyEvent{}, types.NotificationSettings{})
	if answered := <-hud.ReadLabels(func(orchd.PaneLabels) {}); !answered {
		t.Fatal("the provider's label answer was lost")
	}
	if len(calls) != 2 || calls[0] != "second:status:pane:done" || calls[1] != "second:notify:agent" {
		t.Fatalf("calls = %v", calls)
	}
}
