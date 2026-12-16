package tabs_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type parityTabHome struct {
	types.GroupHomeRole[types.BackendHandle]
	groups []orchd.BackendGroup
}

func (h parityTabHome) List(context.Context) ([]orchd.BackendGroup, error) {
	return h.groups, nil
}

type parityTabBackend struct {
	types.Backend[types.BackendHandle]
}

func (parityTabBackend) ID() types.BackendId { return "headless" }
