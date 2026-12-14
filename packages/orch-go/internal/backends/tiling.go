package backends

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type stringBackendHandle string

func (stringBackendHandle) Kind() types.BackendHandleKind { return "placed" }

// ReadGroupLayout reports group geometry, or nil when the backend cannot report it.
func ReadGroupLayout(ctx context.Context, role types.GroupLayoutRole[types.BackendHandle], group string) (types.BackendGroupLayout[types.BackendHandle], error) {
	return role.Read(ctx, group)
}

// NextTilePlacement places the next agent in a group, falling back to the opening split.
func NextTilePlacement(ctx context.Context, role types.GroupLayoutRole[types.BackendHandle], group string, policy types.TileFirstSplit) (types.TilePlacement, error) {
	layout, err := role.Read(ctx, group)
	if err != nil {
		return types.TilePlacement{}, err
	}
	return TilePlacementFor(layout, policy, ""), nil
}

// TilePlacementFor plans a placement from a backend layout, optionally ignoring one handle.
func TilePlacementFor[H types.BackendHandle](layout types.BackendGroupLayout[H], policy types.TileFirstSplit, excluded string) types.TilePlacement {
	converted := shared.BackendGroupLayout{Group: layout.Group, Placements: make([]shared.LayoutPlacement, 0, len(layout.Placements))}
	handles := make(map[string]H, len(layout.Placements))
	for _, placement := range layout.Placements {
		name := fmt.Sprint(placement.Handle)
		if name == excluded && excluded != "" {
			continue
		}
		converted.Placements = append(converted.Placements, shared.LayoutPlacement{
			Handle: name,
			Rect:   shared.BackendRect{Width: placement.Rect.Width, Height: placement.Rect.Height, X: placement.Rect.X, Y: placement.Rect.Y},
		})
		handles[name] = placement.Handle
	}
	planned := shared.PlanTilePlacement(converted, string(policy))
	result := types.TilePlacement{Split: types.BackendSplit(planned.Split)}
	if planned.TargetHandle != nil {
		if handle, ok := handles[*planned.TargetHandle]; ok {
			var backendHandle types.BackendHandle = handle
			result.TargetHandle = &backendHandle
		}
	}
	return result
}
