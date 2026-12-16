package format

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func formatAgeOf(value any, now float64) string {
	switch typed := value.(type) {
	case float64:
		return formatAge(ageMilliseconds(typed), now)
	case int:
		return formatAge(ageInteger(typed), now)
	case json.Number:
		return formatAge(ageJSONNumber(typed), now)
	case string:
		return formatAge(ageDate(typed), now)
	default:
		return formatAge(ageOther{}, now)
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
			parity.Same(t, call, FormatHostOffline(parity.Arg[string](t, call, 0), orchd.OfPointer(parity.Arg[*float64](t, call, 1)), parity.Arg[float64](t, call, 2)))
		case "formatAge":
			parity.Same(t, call, formatAgeOf(parity.Arg[any](t, call, 0), parity.Arg[float64](t, call, 1)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}
