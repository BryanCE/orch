package format_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func formatAgeOf(value any, now float64) string {
	switch typed := value.(type) {
	case float64:
		return format.FormatAge(format.AgeMilliseconds(typed), now)
	case int:
		return format.FormatAge(format.AgeInteger(typed), now)
	case json.Number:
		return format.FormatAge(format.AgeJSONNumber(typed), now)
	case string:
		return format.FormatAge(format.AgeDate(typed), now)
	default:
		return format.FormatAge(format.AgeOther{}, now)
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
			parity.Same(t, call, format.FormatTimestamp(parity.Arg[float64](t, call, 0), precision))
		case "formatHostOffline":
			parity.Same(t, call, format.FormatHostOffline(parity.Arg[string](t, call, 0), parity.Arg[orchd.Optional[float64]](t, call, 1), parity.Arg[float64](t, call, 2)))
		case "formatAge":
			parity.Same(t, call, formatAgeOf(parity.Arg[any](t, call, 0), parity.Arg[float64](t, call, 1)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}
