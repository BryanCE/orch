package format

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func ageValueOf(value any) AgeValue {
	switch typed := value.(type) {
	case float64:
		return AgeMilliseconds(typed)
	case int:
		return AgeInteger(typed)
	case json.Number:
		return AgeJSONNumber(typed)
	case string:
		return AgeDate(typed)
	default:
		return AgeOther{}
	}
}

func TestFormatParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/format.ts") {
		switch call.Fn {
		case "formatTimestamp":
			precision := "second"
			if len(call.Args) > 1 {
				precision = parity.Arg[string](t, call, 1)
			}
			parity.Same(t, call, FormatTimestamp(parity.Arg[float64](t, call, 0), precision))
		case "formatHostOffline":
			parity.Same(t, call, FormatHostOffline(parity.Arg[string](t, call, 0), parity.Arg[*float64](t, call, 1), parity.Arg[float64](t, call, 2)))
		case "formatAge":
			parity.Same(t, call, FormatAge(ageValueOf(parity.Arg[any](t, call, 0)), parity.Arg[float64](t, call, 1)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}
