package identity

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestAncestryParity(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, testCall := range parity.Calls(t, "scripts/parity/identity/ancestry.ts", dir) {
		switch testCall.Fn {
		case "enclosingAgent":
			process := parity.Arg[orchd.HostedProcess](t, testCall, 0)
			got, err := EnclosingAgent(context.Background(), s, process)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got)
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
