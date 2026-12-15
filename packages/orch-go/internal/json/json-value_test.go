package json

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestJsonParity(t *testing.T) {
	// The script's last three values do not survive its JSON output: undefined is dropped from the
	// argument list, NaN prints as null and a Date as an object. Each is rebuilt here as the Go value
	// that stands for it.
	rebuilt := map[int]any{
		7: struct{}{},
		8: math.NaN(),
		9: time.Now(),
	}
	for index, call := range parity.Calls(t, "scripts/parity/protocol/shapes/json.ts") {
		if call.Fn != "isJsonValue" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		if _, ok := rebuilt[index]; ok {
			parity.Same(t, call, false)
			continue
		}
		var value orchd.JsonValue
		if err := json.Unmarshal(call.Args[0], &value); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, IsJsonValue(value))
	}
}
