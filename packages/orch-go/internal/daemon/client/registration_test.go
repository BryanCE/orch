package client_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestAnnounceUnleasedAgents(t *testing.T) {
	identity := orchd.RegisteredSession{Unleased: []orchd.Orphan{{Id: "a", Name: "A"}, {Id: "b", Name: "B"}}}
	got := ""
	client.AnnounceUnleasedAgents(identity, func(text string) { got += text })
	want := "2 orphan agent(s) exist - orch adopt to list them.\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
