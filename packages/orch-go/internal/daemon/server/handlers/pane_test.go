package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPaneHereRefusesAnUnknownAction(t *testing.T) {
	_, err := PaneHere(context.Background(), nil, types.HereAgent{}, orchd.PaneAction{Kind: "nope"})
	if err == nil || err.Error() != "unknown pane action nope" {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestGroupOfWithoutInventory(t *testing.T) {
	group, err := groupOf(context.Background(), types.Backend{}, nil)
	if err != nil || group != nil {
		t.Fatalf("a backend with no inventory has no group, got %v %v", group, err)
	}
}

func TestPaneNeedValues(t *testing.T) {
	if PaneNeedInput != "input" || PaneNeedPane != "pane" {
		t.Fatal("pane needs changed")
	}
}
