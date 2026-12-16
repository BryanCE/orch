package client_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func TestResolvePresenceSessionWithoutLaunchCredential(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session, err := client.ResolvePresenceSession(reg, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if session.Kind() != client.PresenceSessionKindNotOrch {
		t.Fatalf("unexpected session kind %q", session.Kind())
	}
}
