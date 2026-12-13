package settings

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestParseParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/parse.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "parseSettingValue":
				spec := parity.Arg[types.SettingSpec](t, call, 0)
				input := parity.Arg[string](t, call, 1)
				parity.Same(t, call, ParseSettingValue(spec, input))
			case "parseNumberSetting":
				kind := parity.Arg[types.SettingKind](t, call, 0)
				input := parity.Arg[string](t, call, 1)
				parity.Same(t, call, ParseNumberSetting(kind, input))
			case "numberNoun":
				kind := parity.Arg[types.SettingKind](t, call, 0)
				parity.Same(t, call, NumberNoun(kind))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
