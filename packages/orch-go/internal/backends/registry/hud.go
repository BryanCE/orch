package registry

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// The plexer-neutral pane-HUD port.
//
// orchd surfaces an agent's state in whatever pane that agent occupies, and must
// not know WHICH plexer that is: naming `backends/herdr/` from the daemon is the
// pair code CLAUDE.md Rule 9 forbids, and Rule 10 keeps plexer-gated behaviour
// under `src/backends/<plexer>/`.
//
// So the daemon depends on this port, and providers register themselves below.
// The active provider is chosen by capability probe, "is this agent in a pane of
// mine?", never by comparing a backend id. When no provider claims the agent
// (plain terminal, CI, or tmux), the no-op HUD is returned and every call is
// inert.
//
// Adding a HUD for another plexer means appending a provider here.

// noHud is the HUD of an agent no provider claims: no pane status line, no plexer notifier, no labels.
type noHud struct{}

func (noHud) StatusReporter(orchd.Optional[string]) func(types.PaneStatusSnapshot) {
	return func(types.PaneStatusSnapshot) {}
}

func (noHud) Notify(types.BridgeNotifyEvent, types.NotificationSettings) {}

func (noHud) ReadLabels(func(orchd.PaneLabels)) <-chan bool {
	answer := make(chan bool, 1)
	answer <- false
	return answer
}

// providerHud is the HUD one provider gives an agent: each call goes to the provider's own functions.
type providerHud struct {
	statusReporter func(paneID orchd.Optional[string]) func(types.PaneStatusSnapshot)
	notify         func(event types.BridgeNotifyEvent, display types.NotificationSettings)
	readLabels     func(apply func(orchd.PaneLabels)) <-chan bool
}

func (h providerHud) StatusReporter(paneID orchd.Optional[string]) func(types.PaneStatusSnapshot) {
	return h.statusReporter(paneID)
}

func (h providerHud) Notify(event types.BridgeNotifyEvent, display types.NotificationSettings) {
	h.notify(event, display)
}

func (h providerHud) ReadLabels(apply func(orchd.PaneLabels)) <-chan bool {
	return h.readLabels(apply)
}

type activePaneHud struct {
	types.PaneHud
}

// paneHudProvider is the HUD of one plexer.
type paneHudProvider struct {
	// isActive is true when this process is inside a live session of this provider's plexer.
	isActive func(ctx context.Context, records *types.AgentRecords, id *string) bool
	hud      func(ctx context.Context, records *types.AgentRecords, id *string) types.PaneHud
}

// paneHudProviders are the providers, asked in order.
func paneHudProviders(herdrHud *herdr.HerdrHud, orcaHud *orca.OrcaHud) []paneHudProvider {
	return []paneHudProvider{
		{
			isActive: herdrHud.HudActive,
			hud: func(ctx context.Context, records *types.AgentRecords, id *string) types.PaneHud {
				return providerHud{
					statusReporter: func(paneID orchd.Optional[string]) func(types.PaneStatusSnapshot) {
						return herdrHud.CreatePaneStatusReporter(ctx, records, id, paneID)
					},
					notify: func(event types.BridgeNotifyEvent, display types.NotificationSettings) {
						herdrHud.Notify(ctx, event, display)
					},
					readLabels: func(apply func(orchd.PaneLabels)) <-chan bool {
						return herdrHud.ReadPaneLabels(ctx, records, id, apply)
					},
				}
			},
		},
		{
			isActive: orcaHud.HudActive,
			hud: func(ctx context.Context, records *types.AgentRecords, id *string) types.PaneHud {
				return providerHud{
					statusReporter: func(paneID orchd.Optional[string]) func(types.PaneStatusSnapshot) {
						return orcaHud.CreatePaneStatusReporter(ctx, records, id, paneID)
					},
					notify: func(event types.BridgeNotifyEvent, display types.NotificationSettings) {
						orcaHud.Notify(ctx, event, display)
					},
					readLabels: func(apply func(orchd.PaneLabels)) <-chan bool {
						return orcaHud.ReadLabels(ctx, apply)
					},
				}
			},
		},
	}
}

// ActivePaneHud returns the HUD for the plexer this process is running under, or an inert one.
func (r *Registry) ActivePaneHud(ctx context.Context, records *types.AgentRecords, id *string) activePaneHud {
	for _, provider := range r.huds {
		if provider.isActive(ctx, records, id) {
			return activePaneHud{PaneHud: provider.hud(ctx, records, id)}
		}
	}
	return activePaneHud{PaneHud: noHud{}}
}
