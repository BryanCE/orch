package council_test

import (
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/council"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestLayoutParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/council/layout.ts") {
		switch call.Fn {
		case "councilDirectory":
			parity.Same(t, call, js.ResolvePath(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2)))
		case "memberDirectory":
			parity.Same(t, call, filepath.Join(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1)))
		case "roundFilePath":
			parity.Same(t, call, council.RoundFilePath(parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[int](t, call, 2)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
