package client

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRegistrationParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/daemon/client/registration.ts") {
		switch testCall.Fn {
		case "nonEmptyValue":
			value := parity.Arg[string](t, testCall, 0)
			result := NonEmpty(&value)
			if result == nil {
				parity.Same(t, testCall, nil)
			} else {
				parity.Same(t, testCall, *result)
			}
		case "announced":
			identity := parity.Arg[orchd.RegisteredSession](t, testCall, 0)
			output := ""
			AnnounceUnleasedAgents(identity, func(text string) { output += text })
			parity.Same(t, testCall, output)
		default:
			t.Fatalf("unknown parity function %q", testCall.Fn)
		}
	}
}

func TestNonEmpty(t *testing.T) {
	if NonEmpty(nil) != nil {
		t.Fatal("nil should stay nil")
	}
	empty := ""
	if NonEmpty(&empty) != nil {
		t.Fatal("empty should be nil")
	}
	value := "value"
	if got := NonEmpty(&value); got == nil || *got != value {
		t.Fatalf("NonEmpty(%q) = %v", value, got)
	}
}

func TestAnnounceUnleasedAgents(t *testing.T) {
	identity := orchd.RegisteredSession{Unleased: []orchd.Orphan{{Id: "a", Name: "A"}, {Id: "b", Name: "B"}}}
	got := ""
	AnnounceUnleasedAgents(identity, func(text string) { got += text })
	want := "2 orphan agent(s) exist - orch adopt to list them.\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
