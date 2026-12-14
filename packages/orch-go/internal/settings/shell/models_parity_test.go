package shell

import (
	"context"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellModelsParity(t *testing.T) {
	offers := offersOf(map[types.AdapterId][]orchd.HarnessModel{
		"claude":  {{Spec: "opus"}, {Spec: "sonnet"}},
		"codex":   {{Spec: "gpt"}},
		orchd.Omp: nil, orchd.Opencode: nil, orchd.Pi: nil,
	})
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/models.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			text := parity.Arg[string](t, call, 0)
			focus := parity.Arg[string](t, call, 1)
			keys := parity.Arg[[]string](t, call, 2)
			parity.Same(t, call, driven(t, layersOver(text), &focus, keys, func(ctx context.Context, session *Session) (any, error) {
				opened := openFocused(session)
				if opened == nil {
					t.Fatalf("%s did not open", focus)
				}
				return nil, editModels(ctx, session, offers, *opened)
			}))
		})
	}
}
