package processplace

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func (liveness *Liveness) Agent(ctx context.Context, place types.AgentPlace, linked map[orchd.HostId]store.LinkedHost) (orchd.Liveness, error) {
	return liveness.agent(ctx, place, linked)
}
