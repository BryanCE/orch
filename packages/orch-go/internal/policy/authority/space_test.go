package authority_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRepoRootOfParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/space.ts") {
		switch call.Fn {
		case "repoRootOf":
			cwd := parity.Arg[*string](t, call, 0)
			got, err := authority.RepoRootOf(cwd)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
