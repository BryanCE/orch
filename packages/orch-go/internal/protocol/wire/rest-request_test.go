package wire_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRestRequestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/rest-request.ts") {
		if call.Fn != "RestRequestFor" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		method := parity.Arg[string](t, call, 0)
		params := parity.Arg[json.RawMessage](t, call, 1)
		route := parity.Arg[wire.Route](t, call, 2)
		// The raw params keep the key order, which the caller header carries.
		if string(params) == "null" {
			params = nil
		}
		got, err := wire.RestRequestFor(method, params, route)
		if err != nil {
			parity.SameError(t, call, err)
			continue
		}
		parity.Same(t, call, got)
	}
}
