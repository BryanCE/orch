package doctor

import (
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCheckHelpDocsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/help-docs.ts", dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkHelpDocs":
				names := parity.Arg[[]string](t, call, 0)
				root := filepath.Join("..", "..", "..", "..", "..", "..", "packages", "orch")
				got := CheckHelpDocs(root, names)
				parity.SameResult(t, call, got, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
