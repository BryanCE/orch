package types

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/types/host.ts") {
		var value orchd.JsonValue
		if err := json.Unmarshal(c.Args[0], &value); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, c, IsHostId(value))
	}
}
