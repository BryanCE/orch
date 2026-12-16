package shell_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellModelsParity(t *testing.T) {
	offers := offersOf(map[types.AdapterId][]orchd.HarnessModel{
		"claude":  {{Spec: "opus"}, {Spec: "sonnet"}},
		"codex":   {{Spec: "gpt"}},
		orchd.Omp: nil, orchd.Opencode: nil, orchd.Pi: nil,
	})
	parity.EachCall(t, parity.Calls(t, "scripts/parity/settings/shell/models.ts"), func(t *testing.T, call parity.Call) {
		text := parity.Arg[string](t, call, 0)
		focus := parity.Arg[string](t, call, 1)
		keys := parity.Arg[[]string](t, call, 2)
		reg, err := settings.LoadRegistry()
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, driven(t, layersOver(reg, text), &focus, keys, func(ctx context.Context, session *shell.Session) (any, error) {
			opened := shell.XOpenFocused(session)
			if opened == nil {
				t.Fatalf("%s did not open", focus)
			}
			return nil, shell.XEditModels(ctx, session, offers, *opened)
		}))
	})
}
