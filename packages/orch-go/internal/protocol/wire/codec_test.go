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

func TestDecodeReplyIdShapes(t *testing.T) {
	nullID, ok := DecodeLine(`{"kind":"reply","id":null,"result":{"ok":true}}`).(orchd.ServerLineReply)
	if !ok {
		t.Fatalf("a reply with a null id did not decode")
	}
	if nullID.Id != nil {
		t.Fatalf("a null reply id decoded as %d, want nil", *nullID.Id)
	}
	numeric, ok := DecodeLine(`{"kind":"reply","id":7,"result":{"ok":true}}`).(orchd.ServerLineReply)
	if !ok {
		t.Fatalf("a reply with a numeric id did not decode")
	}
	if numeric.Id == nil || *numeric.Id != 7 {
		t.Fatalf("a numeric reply id decoded as %v, want 7", numeric.Id)
	}
	if DecodeLine(`{"kind":"reply","result":{"ok":true}}`) != nil {
		t.Fatalf("a reply with no id key decoded, want nil")
	}
}

func TestParseRpcLineIdShapes(t *testing.T) {
	for _, input := range []string{
		`{"kind":"reply","id":9007199254740992,"result":{}}`,
		`{"kind":"error","id":9007199254740992,"error":{"code":"INVALID_REQUEST","message":"bad"}}`,
		`{"kind":"error","error":{"code":"INVALID_REQUEST","message":"bad"}}`,
	} {
		var value any
		if err := json.Unmarshal([]byte(input), &value); err != nil {
			t.Fatalf("json.Unmarshal(%s): %v", input, err)
		}
		if got := ParseRpcLine(value); got != nil {
			t.Fatalf("ParseRpcLine(%s) = %v, want nil", input, got)
		}
	}
	for _, input := range []string{
		`{"kind":"reply","id":9007199254740991,"result":{}}`,
		`{"kind":"error","id":-9007199254740991,"error":{"code":"INVALID_REQUEST","message":"bad"}}`,
	} {
		var value any
		if err := json.Unmarshal([]byte(input), &value); err != nil {
			t.Fatalf("json.Unmarshal(%s): %v", input, err)
		}
		if got := ParseRpcLine(value); got == nil {
			t.Fatalf("ParseRpcLine(%s) = nil, want valid line", input)
		}
	}
}

func TestParseRequestIdRange(t *testing.T) {
	for _, line := range []string{
		`{"id":9007199254740991,"method":"daemon-status"}`,
		`{"id":-9007199254740991,"method":"daemon-status"}`,
	} {
		if _, ok := ParseRequest(line, Protocol()).(map[string]any); !ok {
			t.Fatalf("ParseRequest(%s) rejected a safe id", line)
		}
	}
	for _, line := range []string{
		`{"id":9007199254740992,"method":"daemon-status"}`,
		`{"id":-9007199254740992,"method":"daemon-status"}`,
	} {
		got, ok := ParseRequest(line, Protocol()).(orchd.ServerLineError)
		if !ok {
			t.Fatalf("ParseRequest(%s) accepted an unsafe id", line)
		}
		want := ErrorResponse(nil, orchd.ErrorCode("INVALID_REQUEST"), "Request id must be a number or null")
		if got.Id != nil || got.Error != want.Error {
			t.Fatalf("ParseRequest(%s) = %+v, want %+v", line, got, want)
		}
	}
}
