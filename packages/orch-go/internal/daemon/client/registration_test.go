package client_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRegistrationParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/daemon/client/registration.ts") {
		switch testCall.Fn {
		case "announced":
			identity := parity.Arg[orchd.RegisteredSession](t, testCall, 0)
			output := ""
			client.AnnounceUnleasedAgents(identity, func(text string) { output += text })
			parity.Same(t, testCall, output)
		default:
			t.Fatalf("unknown parity function %q", testCall.Fn)
		}
	}
}

func TestAnnounceUnleasedAgents(t *testing.T) {
	identity := orchd.RegisteredSession{Unleased: []orchd.Orphan{{Id: "a", Name: "A"}, {Id: "b", Name: "B"}}}
	got := ""
	client.AnnounceUnleasedAgents(identity, func(text string) { got += text })
	want := "2 orphan agent(s) exist - orch adopt to list them.\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
