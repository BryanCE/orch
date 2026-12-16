package backends_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type layoutRole struct {
	value types.BackendGroupLayout[types.BackendHandle]
}

func (r layoutRole) Read(context.Context, string) (types.BackendGroupLayout[types.BackendHandle], error) {
	return r.value, nil
}

func TestTilingParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/tiling.ts") {
		var handle types.BackendHandle = types.PlacedHandle("h")
		layout := types.BackendGroupLayout[types.BackendHandle]{Group: "g", Placements: []types.BackendPlacement[types.BackendHandle]{{Handle: handle, Rect: types.BackendRect{Width: 80, Height: 20}}}}
		role := layoutRole{value: layout}
		ctx := context.Background()
		switch call.Fn {
		case "readGroupLayout":
			got, err := backends.ReadGroupLayout(ctx, role, types.GroupId(parity.Arg[string](t, call, 1)))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "nextTilePlacement":
			got, err := backends.NextTilePlacement(ctx, role, types.GroupId(parity.Arg[string](t, call, 1)), types.TileFirstSplit(parity.Arg[string](t, call, 2)))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
