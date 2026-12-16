package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"
)

func TestTiling(t *testing.T) {
	if got := shared.OpeningPlacement("longest-edge"); got.Split != "right" {
		t.Fatalf("opening = %+v", got)
	}
	layout := shared.BackendGroupLayout{Placements: []shared.LayoutPlacement{{Handle: "h", Rect: shared.BackendRect{Width: 80, Height: 10}}}}
	if got := shared.PlanTilePlacement(layout, "longest-edge"); got.Split != "right" || !got.TargetHandle.Set || got.TargetHandle.Value != "h" {
		t.Fatalf("plan = %+v", got)
	}
}
