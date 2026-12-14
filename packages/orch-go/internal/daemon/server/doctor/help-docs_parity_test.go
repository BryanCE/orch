package doctor

import (
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// TestCheckHelpDocsParity checks the help docs of every registered command, the names the TypeScript check reads from its registry.
func TestCheckHelpDocsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/help-docs.ts", dir)
	commands := orchd.CLI().Commands
	names := make([]string, 0, len(commands))
	for _, command := range commands {
		names = append(names, command.Name)
	}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkHelpDocs":
				root := filepath.Join("..", "..", "..", "..", "..", "..", "packages", "orch")
				got := CheckHelpDocs(root, names)
				parity.SameResult(t, call, got, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
