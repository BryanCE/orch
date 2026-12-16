package shell_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellSinksParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/sinks.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			text := parity.Arg[string](t, call, 0)
			focus := parity.Arg[string](t, call, 1)
			keys := parity.Arg[[]string](t, call, 2)
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, driven(t, layersOver(reg, text), &focus, keys, func(ctx context.Context, session *shell.Session) (any, error) {
				opened := shell.XOpenFocused(session)
				if opened == nil || opened.Focused.Spec.Type.Kind != types.SettingKindSinks {
					t.Fatalf("%s is not a row of sinks that opens", focus)
				}
				return nil, shell.XEditSinks(ctx, session, *opened, opened.Focused.Spec.Type)
			}))
		})
	}
}
