package text

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTextParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/text.ts") {
		switch call.Fn {
		case "textValue":
			var value orchd.JsonValue
			if err := json.Unmarshal(call.Args[0], &value); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, TextValue(value))
		case "truncate":
			parity.Same(t, call, Truncate(parity.Arg[string](t, call, 0), parity.Arg[int](t, call, 1)))
		case "truncateOptional":
			var value orchd.JsonValue
			if err := json.Unmarshal(call.Args[0], &value); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, TruncateOptional(value, parity.Arg[int](t, call, 1)))
		case "firstNonEmptyText":
			values := make([]*string, len(call.Args))
			for i := range call.Args {
				values[i] = parity.Arg[*string](t, call, i)
			}
			parity.Same(t, call, FirstNonEmptyText(values...))
		case "nonEmpty":
			value := parity.Arg[string](t, call, 0)
			result := NonEmpty(&value)
			if result == nil {
				parity.Same(t, call, nil)
			} else {
				parity.Same(t, call, *result)
			}
		case "isNameUnderAny":
			parity.Same(t, call, IsNameUnderAny(parity.Arg[string](t, call, 0), parity.Arg[[]string](t, call, 1), parity.Arg[string](t, call, 2)))
		default:
			t.Errorf("unknown parity function %q", call.Fn)
		}
	}
}

func TestNonEmpty(t *testing.T) {
	if NonEmpty(nil) != nil {
		t.Fatal("nil should stay nil")
	}
	empty := ""
	if NonEmpty(&empty) != nil {
		t.Fatal("empty should be nil")
	}
	value := "value"
	if got := NonEmpty(&value); got == nil || *got != value {
		t.Fatalf("NonEmpty(%q) = %v", value, got)
	}
}
