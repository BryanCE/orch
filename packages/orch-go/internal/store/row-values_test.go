package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRowValuesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/store/row-values.ts") {
		switch call.Fn {
		case "nullableJsonText":
			var value *struct {
				Text string `json:"text"`
			}
			if len(call.Args) != 0 && string(call.Args[0]) != "null" {
				parsed := parity.Arg[struct {
					Text string `json:"text"`
				}](t, call, 0)
				value = &parsed
			}
			text, err := store.NullableJSONText(value)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, text)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
