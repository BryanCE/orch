package shell

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellSignerParity(t *testing.T) {
	const base = `{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}`
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/signer.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			shown := parity.Arg[string](t, call, 0)
			fails := parity.Arg[bool](t, call, 1)
			keys := parity.Arg[[]string](t, call, 2)
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			layers := layersOver(reg, base)
			set := []types.SigningChoice{}
			layers.Signer = &SignerRow{
				Shown: SignerChoice(shown),
				Set: func(choice types.SigningChoice) (string, error) {
					set = append(set, choice)
					if fails {
						return "", errors.New("signer failed")
					}
					return "signer set", nil
				},
			}
			focus := grantSignerKey
			result := driven(t, layers, &focus, keys, func(ctx context.Context, session *Session) (any, error) {
				return nil, editSigner(ctx, session)
			})
			result["set"] = set
			parity.Same(t, call, result)
		})
	}
}
