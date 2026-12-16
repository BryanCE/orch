package spawn_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

type viewerHostArgs struct {
	Host *types.SpawnHost `json:"host"`
}

func TestViewersDirectParity(t *testing.T) {
	restore := util.RunAs(filepath.Join(t.TempDir(), "orch-go"))
	t.Cleanup(restore)
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/viewers.ts")
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "needsViewer":
				form := parity.Arg[orchd.Optional[types.FormId]](t, call, 0)
				requestedForm := parity.Arg[orchd.Optional[types.FormId]](t, call, 1)
				got := spawn.NeedsViewer(spawn.SpawnAgentPlan{Form: form, RequestedForm: requestedForm})
				parity.Same(t, call, got)
			case "viewerHost":
				args := parity.Arg[viewerHostArgs](t, call, 0)
				got, err := spawn.ViewerHost(spawn.SpawnSettings{Host: args.Host})
				parity.SameResult(t, call, got, err)
			case "attachCommand":
				key := parity.Arg[string](t, call, 0)
				got, err := spawn.AttachCommand(key)
				if err != nil {
					t.Fatal(err)
				}
				got[0] = "<entrypoint>"
				parity.Same(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
