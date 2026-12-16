package verbs_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestModelsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/models.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "buildSections":
				targets := parity.Arg[[]types.AdapterId](t, call, 0)
				settings := parity.Arg[types.OrchSettings](t, call, 1)
				filters := parity.Arg[types.ModelFilters](t, call, 2)
				offered := parity.Arg[map[string][]types.HarnessModel](t, call, 3)
				reader := func(id types.AdapterId) []types.HarnessModel { return offered[string(id)] }
				parity.Same(t, call, verbs.BuildSections(targets, settings, filters, reader))
			case "renderSections":
				sections := parity.Arg[[]orchd.ModelsHarnessOutput](t, call, 0)
				parity.Same(t, call, verbs.RenderSections(sections))
			case "pickedSpec":
				sections := parity.Arg[[]orchd.ModelsHarnessOutput](t, call, 0)
				pick := parity.Arg[string](t, call, 1)
				got, err := verbs.PickedSpec(sections, pick)
				if err != nil {
					parity.SameError(t, call, err)
				} else {
					parity.Same(t, call, got)
				}
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
