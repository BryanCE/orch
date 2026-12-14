package shell

import (
	"context"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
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
			parity.Same(t, call, driven(t, layersOver(base), focus, keys, func(ctx context.Context, session *Session) (any, error) {
				switch call.Fn {
				case "BrowseOnce":
					return BrowseOnce(ctx, session)
				case "EditFocused":
					return nil, EditFocused(ctx, session, offers)
				default:
					t.Fatalf("unknown parity function %q", call.Fn)
					return nil, nil
				}
			}))
		})
	}
}
