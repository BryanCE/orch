package settings

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

func TestUnknownKeysParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/unknown-keys.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "withKeys":
				root := decodeParityValue(t, call.Args[0])
				keys := parity.Arg[[]UnknownKey](t, call, 1)
				parity.Same(t, call, WithKeys(root, keys))
			case "checkSettingsKeys":
				raw := decodeParityValue(t, call.Args[0])
				parity.Same(t, call, CheckSettingsKeys(raw))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

func decodeParityValue(t *testing.T, raw []byte) *schema.Value {
	t.Helper()
	value, err := schema.Decode(raw)
	if err != nil {
		t.Fatalf("decode parity value: %v", err)
	}
	return value
}
