package json_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestJsonParity(t *testing.T) {
	// The script's last three values do not survive its JSON output: undefined is dropped from the
	// argument list, NaN prints as null and a Date as an object. Each is given here as its JavaScript text.
	notJSON := map[int]string{
		7: "undefined",
		8: "NaN",
		9: "new Date()",
	}
	for index, call := range parity.Calls(t, "scripts/parity/protocol/shapes/json.ts") {
		if call.Fn != "isJsonValue" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		text, rebuilt := notJSON[index]
		if !rebuilt {
			text = string(call.Args[0])
		}
		var value orchd.JsonValue
		if err := value.UnmarshalJSON([]byte(text)); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, json.IsJsonValue(value))
	}
}
