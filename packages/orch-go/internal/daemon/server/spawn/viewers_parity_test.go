package spawn

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type viewerFormArgs struct {
	Form          *types.FormId `json:"form"`
	RequestedForm *types.FormId `json:"requestedForm"`
}

type viewerHostArgs struct {
	Host *types.SpawnHost `json:"host"`
}

func TestViewersDirectParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/viewers.ts")
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "needsViewer":
				args := parity.Arg[viewerFormArgs](t, call, 0)
				got := NeedsViewer(SpawnAgentPlan{Form: args.Form, RequestedForm: args.RequestedForm})
				parity.Same(t, call, got)
			case "viewerHost":
				args := parity.Arg[viewerHostArgs](t, call, 0)
				got, err := ViewerHost(SpawnSettings{Host: args.Host})
				parity.SameResult(t, call, got, err)
			case "attachCommand":
				key := parity.Arg[string](t, call, 0)
				got, err := AttachCommand(key)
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
