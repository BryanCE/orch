package shell_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// offersOf answers for each harness asked with the models listed for it, and none for the others.
func offersOf(models map[types.AdapterId][]orchd.HarnessModel) composition.HarnessOffers {
	return func(_ context.Context, harnesses []types.AdapterId) ([]composition.HarnessOffer, error) {
		result := make([]composition.HarnessOffer, 0, len(harnesses))
		for _, id := range harnesses {
			listed := models[id]
			if listed == nil {
				listed = []orchd.HarnessModel{}
			}
			result = append(result, composition.HarnessOffer{Id: id, Models: listed, Compaction: true})
		}
		return result, nil
	}
}

func TestSettingsShellLineupParity(t *testing.T) {
	offers := offersOf(map[types.AdapterId][]orchd.HarnessModel{
		"claude":       {{Spec: "opus"}, {Spec: "sonnet"}},
		orchd.Codex:    nil,
		orchd.Omp:      nil,
		orchd.Opencode: nil,
		orchd.Pi:       nil,
	})
	parity.EachCall(t, parity.Calls(t, "scripts/parity/settings/shell/lineup.ts"), func(t *testing.T, call parity.Call) {
		text := parity.Arg[string](t, call, 0)
		focus := "council.models"
		keys := parity.Arg[[]string](t, call, 1)
		reg, err := settings.LoadRegistry()
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, driven(t, layersOver(reg, text), &focus, keys, func(ctx context.Context, session *shell.Session) (any, error) {
			opened := shell.XOpenFocused(session)
			if opened == nil {
				t.Fatal("the lineup row did not open")
			}
			return nil, shell.XEditLineup(ctx, session, offers, *opened)
		}))
	})
}
