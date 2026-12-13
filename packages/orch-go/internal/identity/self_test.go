package identity

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestSelfParity(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, testCall := range parity.Calls(t, "scripts/parity/identity/self.ts", dir) {
		switch testCall.Fn {
		case "selfIdentityOf":
			credential := parity.Arg[orchd.Caller](t, testCall, 0)
			got, err := SelfIdentityOf(context.Background(), s, credential)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got)
		case "callerSpaceOf":
			credential := parity.Arg[orchd.Caller](t, testCall, 0)
			got, err := CallerSpaceOf(context.Background(), s, credential)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got)
		case "spaceOfAgent":
			id := parity.Arg[string](t, testCall, 0)
			got, err := SpaceOfAgent(context.Background(), s, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got)
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
