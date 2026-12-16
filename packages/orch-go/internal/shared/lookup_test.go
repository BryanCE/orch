package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"
)

func TestLookupHelpers(t *testing.T) {
	view := orchd.AgentView{Id: "a"}
	if got := shared.ViewForKey(map[string]orchd.AgentView{"k": view}, "k"); got == nil || got.Id != "a" {
		t.Fatal("ViewForKey failed")
	}
	entries := shared.IndexPresenceByID([]orchd.PresenceEntry{{Key: "k"}})
	if shared.AddressOf(view, entries) != "a" || entries["k"].Key != "k" {
		t.Fatal("lookup failed")
	}
}
