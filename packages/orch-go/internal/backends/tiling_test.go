package backends_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type layoutRole struct {
	value types.BackendGroupLayout[types.BackendHandle]
}

func (r layoutRole) Read(context.Context, string) (types.BackendGroupLayout[types.BackendHandle], error) {
	return r.value, nil
}
