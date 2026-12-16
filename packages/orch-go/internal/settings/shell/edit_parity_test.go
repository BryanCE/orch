package shell_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellEditParity(t *testing.T) {
	const base = `{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}`
	offers := func(context.Context, []types.AdapterId) ([]composition.HarnessOffer, error) { return nil, nil }
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/edit.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			focus := parity.Arg[*string](t, call, 0)
			keys := parity.Arg[[]string](t, call, 1)
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, driven(t, layersOver(reg, base), focus, keys, func(ctx context.Context, session *shell.Session) (any, error) {
				switch call.Fn {
				case "BrowseOnce":
					return shell.XBrowseOnce(ctx, session)
				case "EditFocused":
					return nil, shell.XEditFocused(ctx, session, offers)
				default:
					t.Fatalf("unknown parity function %q", call.Fn)
					return nil, nil
				}
			}))
		})
	}
}
