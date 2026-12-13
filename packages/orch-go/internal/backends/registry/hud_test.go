package registry

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// withProviders replaces the providers for one test and puts them back afterwards.
func withProviders(t *testing.T, providers []paneHudProvider) {
	t.Helper()
	saved := paneHudProviders
	paneHudProviders = providers
	t.Cleanup(func() { paneHudProviders = saved })
}

func TestActivePaneHudIsInertWhenNoProviderClaimsTheAgent(t *testing.T) {
	withProviders(t, []paneHudProvider{{
		isActive: func(context.Context, *store.Store, *string) bool { return false },
		hud: func(context.Context, *store.Store, *string) types.PaneHud {
			t.Fatal("an inactive provider was asked for its hud")
			return nil
		},
	}})
	hud := ActivePaneHud(context.Background(), nil, nil)
	report := hud.StatusReporter(nil)
	report(types.PaneStatusSnapshot{State: "working"})
	hud.Notify(types.BridgeNotifyEvent{}, types.NotificationSettings{})
	if answered := <-hud.ReadLabels(func(orchd.PaneLabels) { t.Fatal("the inert hud read labels") }); answered {
		t.Fatal("the inert hud answered that it read labels")
	}
}

func TestActivePaneHudUsesTheFirstActiveProvider(t *testing.T) {
	var calls []string
	provider := func(name string, active bool) paneHudProvider {
		return paneHudProvider{
			isActive: func(context.Context, *store.Store, *string) bool { return active },
			hud: func(_ context.Context, _ *store.Store, id *string) types.PaneHud {
				return providerHud{
					statusReporter: func(paneID *string) func(types.PaneStatusSnapshot) {
						return func(snapshot types.PaneStatusSnapshot) {
							calls = append(calls, name+":status:"+*paneID+":"+snapshot.State)
						}
					},
					notify: func(types.BridgeNotifyEvent, types.NotificationSettings) { calls = append(calls, name+":notify:"+*id) },
					readLabels: func(func(orchd.PaneLabels)) <-chan bool {
						answer := make(chan bool, 1)
						answer <- true
						return answer
					},
				}
			},
		}
	}
	withProviders(t, []paneHudProvider{provider("first", false), provider("second", true), provider("third", true)})
	id, pane := "agent", "pane"
	hud := ActivePaneHud(context.Background(), nil, &id)
	hud.StatusReporter(&pane)(types.PaneStatusSnapshot{State: "done"})
	hud.Notify(types.BridgeNotifyEvent{}, types.NotificationSettings{})
	if answered := <-hud.ReadLabels(func(orchd.PaneLabels) {}); !answered {
		t.Fatal("the provider's label answer was lost")
	}
	if len(calls) != 2 || calls[0] != "second:status:pane:done" || calls[1] != "second:notify:agent" {
		t.Fatalf("calls = %v", calls)
	}
}
