package doctor

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsFilePureChecksMatchTypeScript(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/daemon/server/doctor/settings-file.ts") {
		switch call.Fn {
		case "checkSpawnLimits":
			parity.Same(t, call, CheckSpawnLimits(context.Background(), parity.Arg[*types.OrchSettings](t, call, 0)))
		case "checkCommandLocks":
			configured := parity.Arg[*types.OrchSettings](t, call, 0)
			gated := parity.Arg[[]string](t, call, 1)
			allowed := make(map[string]bool, len(gated))
			for _, id := range gated {
				allowed[id] = true
			}
			parity.Same(t, call, CheckCommandLocks(context.Background(), configured, func(id string) bool { return allowed[id] }))
		case "checkProjectSettings":
			parity.Same(t, call, CheckProjectSettings(context.Background(), parity.Arg[*types.ProjectSettings](t, call, 0)))
		case "isDrvFsPath":
			parity.Same(t, call, IsDrvFsPath(parity.Arg[string](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
