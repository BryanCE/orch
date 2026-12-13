package shared

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"
)

func TestLookupHelpers(t *testing.T) {
	view := orchd.AgentView{Id: "a"}
	if got := ViewForKey(map[string]orchd.AgentView{"k": view}, "k"); got == nil || got.Id != "a" {
		t.Fatal("ViewForKey failed")
	}
	entries := IndexPresenceByID([]orchd.PresenceEntry{{Key: "k"}})
	if AddressOf(view, entries) != "a" || entries["k"].Key != "k" {
		t.Fatal("lookup failed")
	}
}
