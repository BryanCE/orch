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
		case "DecodeLine":
			parity.Same(t, call, DecodeLine(parity.Arg[string](t, call, 0)))
		case "ParseRpcLine":
			parity.Same(t, call, ParseRpcLine(parity.Arg[any](t, call, 0)))
		case "EncodeLine":
			parity.Same(t, call, EncodeLine(call.Args[0]))
		case "ErrorResponse":
			id := parity.Arg[*int64](t, call, 0)
			parity.Same(t, call, ErrorResponse(id, orchd.ErrorCode(parity.Arg[string](t, call, 1)), parity.Arg[string](t, call, 2)))
		case "EncodeRequest":
			id := parity.Arg[int64](t, call, 0)
			method := parity.Arg[string](t, call, 1)
			params := json.RawMessage(nil)
			var once *string
			if len(call.Args) == 3 {
				value := parity.Arg[string](t, call, 2)
				once = &value
			}
			parity.Same(t, call, EncodeRequest(id, method, params, once))
		case "ParseRequest":
			line := parity.Arg[string](t, call, 0)
			parity.Same(t, call, ParseRequest(line, Protocol()))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
