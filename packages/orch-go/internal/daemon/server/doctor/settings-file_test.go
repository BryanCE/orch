package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsFilePureChecksMatchTypeScript(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/daemon/server/doctor/settings-file.ts") {
		switch call.Fn {
		case "checkSpawnLimits":
			parity.Same(t, call, doctor.CheckSpawnLimits(context.Background(), parity.Arg[*types.OrchSettings](t, call, 0)))
		case "checkCommandLocks":
			configured := parity.Arg[*types.OrchSettings](t, call, 0)
			gated := parity.Arg[[]string](t, call, 1)
			allowed := make(map[string]bool, len(gated))
			for _, id := range gated {
				allowed[id] = true
			}
			parity.Same(t, call, doctor.CheckCommandLocks(context.Background(), configured, func(id types.AdapterId) bool { return allowed[string(id)] }))
		case "checkProjectSettings":
			parity.Same(t, call, doctor.CheckProjectSettings(context.Background(), parity.Arg[*types.ProjectSettings](t, call, 0)))
		case "isDrvFsPath":
			parity.Same(t, call, doctor.IsDrvFsPath(parity.Arg[string](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
