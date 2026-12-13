package backends

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type layoutHandle string

func (layoutHandle) Kind() types.BackendHandleKind { return "placed" }

type layoutRole struct {
	value types.BackendGroupLayout[types.BackendHandle]
}

func (r layoutRole) Read(context.Context, string) (types.BackendGroupLayout[types.BackendHandle], error) {
	return r.value, nil
}

func TestTilingParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/tiling.ts") {
		var handle types.BackendHandle = layoutHandle("h")
		layout := types.BackendGroupLayout[types.BackendHandle]{Group: "g", Placements: []struct {
			Handle types.BackendHandle `json:"handle"`
			Rect   types.BackendRect   `json:"rect"`
		}{{Handle: handle, Rect: types.BackendRect{Width: 80, Height: 20}}}}
		role := layoutRole{value: layout}
		var got any
		var err error
		ctx := context.Background()
		switch call.Fn {
		case "readGroupLayout":
			got, err = ReadGroupLayout(ctx, role, parity.Arg[string](t, call, 1))
		case "nextTilePlacement":
			got, err = NextTilePlacement(ctx, role, parity.Arg[string](t, call, 1), types.TileFirstSplit(parity.Arg[string](t, call, 2)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	}
}
