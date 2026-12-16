// Package shared contains helpers shared by the CLI and orchd.
package shared

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"sort"
)

// BackendRect is geometry for one place.
type BackendRect struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

// LayoutPlacement is one place and its geometry.
type LayoutPlacement struct {
	Handle string      `json:"handle"`
	Rect   BackendRect `json:"rect"`
}

// BackendGroupLayout is the geometry of one group.
type BackendGroupLayout struct {
	Group      string            `json:"group"`
	Placements []LayoutPlacement `json:"placements"`
}

// tilePlacement is the planned target and split.
type tilePlacement struct {
	TargetHandle orchd.Optional[string] `json:"targetHandle,omitzero"`
	Split        string                 `json:"split"`
}

func visualHeight(rect BackendRect) float64 { return rect.Height * 2 }
func visualArea(rect BackendRect) float64   { return rect.Width * visualHeight(rect) }
func openingSplit(policy string) string {
	if policy == "rows" {
		return "down"
	}
	if policy == "columns" {
		return "right"
	}
	return ""
}
func halvingSplit(rect BackendRect) string {
	if rect.Width > visualHeight(rect) {
		return "right"
	}
	return "down"
}

// PlanTilePlacement plans the group's biggest place across its longer visual side.
func PlanTilePlacement(layout BackendGroupLayout, policy string) tilePlacement {
	places := append([]LayoutPlacement(nil), layout.Placements...)
	sort.Slice(places, func(i, j int) bool {
		a, b := places[i], places[j]
		if visualArea(a.Rect) != visualArea(b.Rect) {
			return visualArea(a.Rect) > visualArea(b.Rect)
		}
		if a.Rect.Y != b.Rect.Y {
			return a.Rect.Y < b.Rect.Y
		}
		if a.Rect.X != b.Rect.X {
			return a.Rect.X < b.Rect.X
		}
		return a.Handle < b.Handle
	})
	if len(places) == 0 {
		return openingPlacement(policy)
	}
	split := halvingSplit(places[0].Rect)
	if len(places) == 1 {
		if opening := openingSplit(policy); opening != "" {
			split = opening
		}
	}
	handle := places[0].Handle
	return tilePlacement{TargetHandle: orchd.Some(handle), Split: split}
}

// openingPlacement selects the policy's opening split, or a column by default.
func openingPlacement(policy string) tilePlacement {
	split := openingSplit(policy)
	if split == "" {
		split = "right"
	}
	return tilePlacement{Split: split}
}
