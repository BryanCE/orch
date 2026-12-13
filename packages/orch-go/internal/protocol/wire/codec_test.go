package wire

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCodecParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/codec.ts") {
		switch call.Fn {
		case "decodeLine":
			parity.Same(t, call, DecodeLine(parity.Arg[string](t, call, 0)))
		case "parseRpcLine":
			parity.Same(t, call, ParseRpcLine(parity.Arg[any](t, call, 0)))
		case "encodeLine":
			parity.Same(t, call, EncodeLine(call.Args[0]))
		case "errorResponse":
			id := parity.Arg[*int64](t, call, 0)
			parity.Same(t, call, ErrorResponse(id, orchd.ErrorCode(parity.Arg[string](t, call, 1)), parity.Arg[string](t, call, 2)))
		case "encodeRequest":
			id := parity.Arg[int64](t, call, 0)
			method := parity.Arg[string](t, call, 1)
			params := json.RawMessage(nil)
			var once *string
			// The script's undefined params is left out of its recorded arguments, so a third argument is the once id.
			if len(call.Args) == 3 {
				value := parity.Arg[string](t, call, 2)
				once = &value
			}
			parity.Same(t, call, EncodeRequest(id, method, params, once))
		case "parseRequest":
			line := parity.Arg[string](t, call, 0)
			parity.Same(t, call, ParseRequest(line, Protocol()))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
