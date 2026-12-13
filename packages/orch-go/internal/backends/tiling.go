package backends

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type stringBackendHandle string

func (stringBackendHandle) Kind() types.BackendHandleKind { return "placed" }

// ReadGroupLayout reports group geometry, or nil when the backend cannot report it.
func ReadGroupLayout(role types.GroupLayoutRole[types.BackendHandle], group string) types.BackendGroupLayout[types.BackendHandle] {
	return role.Read(group)
}

// NextTilePlacement places the next agent in a group, falling back to the opening split.
func NextTilePlacement(role types.GroupLayoutRole[types.BackendHandle], group string, policy types.TileFirstSplit) types.TilePlacement {
	layout := role.Read(group)
	converted := shared.BackendGroupLayout{Group: layout.Group, Placements: make([]shared.LayoutPlacement, 0, len(layout.Placements))}
	for _, placement := range layout.Placements {
		converted.Placements = append(converted.Placements, shared.LayoutPlacement{
			Handle: string(placement.Handle.(stringBackendHandle)),
			Rect: shared.BackendRect{Width: placement.Rect.Width, Height: placement.Rect.Height, X: placement.Rect.X, Y: placement.Rect.Y},
		})
	}
	planned := shared.PlanTilePlacement(converted, string(policy))
	result := types.TilePlacement{Split: types.BackendSplit(planned.Split)}
	if planned.TargetHandle != nil {
		var handle types.BackendHandle = stringBackendHandle(*planned.TargetHandle)
		result.TargetHandle = &handle
	}
	return result
}
