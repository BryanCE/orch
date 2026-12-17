package handlers

import (
	"context"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

// CloseTargets answers close-targets: the targets a close names, resolved for the caller.
func CloseTargets(ctx context.Context, state *server.DaemonState, params wire.CloseTargetsParams) (wire.CloseTargetsResult, error) {
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return wire.CloseTargetsResult{}, err
	}
	return entities.CloseTargetsFor(
		ctx,
		state.Here,
		state.Backends,
		dbOf(state),
		state.Presence,
		settings,
		params.Caller,
		params.Targets,
		params.All,
		func(address string, backendID orchd.Optional[string]) {
			if state.Services.Logger != nil {
				state.Services.Logger.Warn("close.unknown-backend", orchlog.TextOrNull("backend", backendID), orchlog.Text("handle", address))
			}
		})
}
