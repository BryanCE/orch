package admission_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/admission"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type parityModelCatalogue struct{}

func (parityModelCatalogue) Read(bin string, _ []string, _ *string) string {
	if bin == "pi" {
		return "provider model context max-out thinking images\nopenai gpt-5.6-luna 400K 128K yes yes\n"
	}
	return ""
}

func (parityModelCatalogue) Warm(context.Context, string, []string, *string) error { return nil }
func (parityModelCatalogue) Forget()                                               {}

func TestAdmitLaunchModelParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/spawn/models.ts", t.TempDir())
	ctx, state := servertest.IdleState(t, t.TempDir())
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "admitLaunchModel":
				settings, err := server.GlobalSettings(ctx, state)
				if err != nil {
					t.Fatal(err)
				}
				harness := parity.Arg[string](t, call, 1)
				model := parity.Arg[string](t, call, 2)
				got, err := admission.AdmitLaunchModel(settings, types.AdapterId(harness), parityModelCatalogue{}, model, state.PackageRoot(), state.Store.Get(), state.Presence)
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
