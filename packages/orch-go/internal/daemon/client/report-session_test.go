package client

import (
	"testing"
)

func TestResolvePresenceSessionWithoutLaunchCredential(t *testing.T) {
	session, err := ResolvePresenceSession(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if session.Kind() != PresenceSessionKindNotOrch {
		t.Fatalf("unexpected session kind %q", session.Kind())
	}
}
