package client

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func TestResolvePresenceSessionWithoutLaunchCredential(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session, err := ResolvePresenceSession(reg, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if session.Kind() != PresenceSessionKindNotOrch {
		t.Fatalf("unexpected session kind %q", session.Kind())
	}
}
