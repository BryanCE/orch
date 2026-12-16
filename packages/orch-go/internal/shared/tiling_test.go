package shared

import "testing"

func TestTiling(t *testing.T) {
	if got := OpeningPlacement("longest-edge"); got.Split != "right" {
		t.Fatalf("opening = %+v", got)
	}
	layout := BackendGroupLayout{Placements: []LayoutPlacement{{Handle: "h", Rect: BackendRect{Width: 80, Height: 10}}}}
	if got := PlanTilePlacement(layout, "longest-edge"); got.Split != "right" || !got.TargetHandle.Set || got.TargetHandle.Value != "h" {
		t.Fatalf("plan = %+v", got)
	}
}
