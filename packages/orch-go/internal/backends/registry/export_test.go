package registry

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type PaneHudProvider = paneHudProvider
type BackendDetection = backendDetection

var WrapPlaced = wrapPlaced

// RegistryWith is a registry whose pane HUD providers are the given ones.
func RegistryWith(providers []PaneHudProvider) *Registry {
	r := NewRegistryOf()
	r.huds = providers
	return r
}

func NewPaneHudProvider(isActive func(context.Context, *types.AgentRecords, *string) bool, hud func(context.Context, *types.AgentRecords, *string) types.PaneHud) PaneHudProvider {
	return paneHudProvider{isActive: isActive, hud: hud}
}

func NewProviderHud(statusReporter func(orchd.Optional[string]) func(types.PaneStatusSnapshot), notify func(types.BridgeNotifyEvent, types.NotificationSettings), readLabels func(func(orchd.PaneLabels)) <-chan bool) providerHud {
	return providerHud{statusReporter: statusReporter, notify: notify, readLabels: readLabels}
}

func (r *Registry) DetectBackends(ctx context.Context) (map[string]BackendDetection, error) {
	return r.detectBackends(ctx)
}

var WrapHeadless = wrapHeadless
