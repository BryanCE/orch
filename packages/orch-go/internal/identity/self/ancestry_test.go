package self_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAncestryParity(t *testing.T) {
	dir := t.TempDir()
	s := openTestStore(t, dir)
	for _, testCall := range parity.Calls(t, "scripts/parity/identity/ancestry.ts", dir) {
		switch testCall.Fn {
		case "enclosingAgent":
			// The script's call takes no arguments: it closes over this process on a host that is not here.
			startToken := "token"
			process := orchd.HostedProcess{Host: "far-host", Pid: 1, StartToken: orchd.Some(startToken)}
			got, err := self.EnclosingAgent(context.Background(), s, process)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got)
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
