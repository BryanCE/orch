package shell

import (
	"context"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellCompactionParity(t *testing.T) {
	models := map[types.AdapterId][]orchd.HarnessModel{
		"claude":  {{Spec: "opus-latest", Resolved: stringPointer("opus")}, {Spec: "sonnet"}},
		"codex":   {{Spec: "gpt-latest", Resolved: stringPointer("gpt")}},
		orchd.Omp: nil, orchd.Opencode: nil, orchd.Pi: nil,
	}
	offers := offersOf(models)
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/compaction.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			text := parity.Arg[string](t, call, 0)
			focus := "workers.compact_at_tokens"
			keys := parity.Arg[[]string](t, call, 1)
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, driven(t, layersOver(reg, text), &focus, keys, func(ctx context.Context, session *Session) (any, error) {
				opened := openFocused(session)
				if opened == nil {
					t.Fatal("the compaction row did not open")
				}
				return nil, editCompaction(ctx, session, offers, *opened)
			}))
		})
	}
}
