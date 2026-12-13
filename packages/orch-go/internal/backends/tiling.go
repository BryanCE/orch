package backends

import (
	"context"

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
	converted := shared.BackendGroupLayout{Group: layout.Group, Placements: make([]shared.LayoutPlacement, 0, len(layout.Placements))}
	for _, placement := range layout.Placements {
		converted.Placements = append(converted.Placements, shared.LayoutPlacement{
			Handle: string(placement.Handle.(stringBackendHandle)),
			Rect:   shared.BackendRect{Width: placement.Rect.Width, Height: placement.Rect.Height, X: placement.Rect.X, Y: placement.Rect.Y},
		})
	}
	planned := shared.PlanTilePlacement(converted, string(policy))
	result := types.TilePlacement{Split: types.BackendSplit(planned.Split)}
	if planned.TargetHandle != nil {
		var handle types.BackendHandle = stringBackendHandle(*planned.TargetHandle)
		result.TargetHandle = &handle
	}
	return result, nil
}
