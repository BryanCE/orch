package doctor_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// TestCheckHelpDocsParity checks the help docs of every registered command, the names the TypeScript check reads from its registry.
func TestCheckHelpDocsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/help-docs.ts", dir)
	catalogue, err := orchd.CLI()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(catalogue.Commands))
	for _, command := range catalogue.Commands {
		names = append(names, command.Name)
	}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkHelpDocs":
				root := filepath.Join("..", "..", "..", "..", "..", "..", "packages", "orch")
				got := doctor.CheckHelpDocs(root, names)
				parity.SameResult(t, call, got, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
