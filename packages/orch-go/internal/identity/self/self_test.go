package self_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestSelfParity(t *testing.T) {
	dir := t.TempDir()
	s := openTestStore(t, dir)
	for _, testCall := range parity.Calls(t, "scripts/parity/identity/self.ts", dir) {
		switch testCall.Fn {
		case "selfIdentityOf":
			credential := parity.Arg[orchd.Caller](t, testCall, 0)
			got, err := self.SelfIdentityOf(context.Background(), s, credential)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got)
		case "callerSpaceOf":
			credential := parity.Arg[orchd.Caller](t, testCall, 0)
			got, err := self.CallerSpaceOf(context.Background(), s, credential)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got.Pointer())
		case "spaceOfAgent":
			id := parity.Arg[string](t, testCall, 0)
			got, err := self.SpaceOfAgent(context.Background(), s, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, testCall, got.Pointer())
		default:
			t.Fatalf("unknown function %q", testCall.Fn)
		}
	}
}
