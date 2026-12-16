package wire_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCodecParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/codec.ts") {
		checkCodecCall(t, call)
	}
}

func checkCodecCall(t *testing.T, call parity.Call) {
	switch call.Fn {
	case "decodeLine":
		parity.Same(t, call, wire.DecodeLine(parity.Arg[string](t, call, 0)))
	case "parseRpcLine":
		parity.Same(t, call, wire.ParseRpcLine(parity.Arg[json.RawMessage](t, call, 0)))
	case "encodeLine":
		checkEncodeLine(t, call)
	case "errorResponse":
		id := parity.Arg[orchd.Optional[int64]](t, call, 0)
		parity.Same(t, call, wire.ErrorResponse(id, orchd.ErrorCode(parity.Arg[string](t, call, 1)), parity.Arg[string](t, call, 2)))
	case "encodeRequest":
		checkEncodeRequest(t, call)
	case "parseRequest":
		checkParseRequest(t, call)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

func checkEncodeLine(t *testing.T, call parity.Call) {
	data, err := json.Marshal(call.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	line := wire.ParseRpcLine(data)
	if line == nil {
		t.Fatal("encodeLine fixture is not a server line")
	}
	parity.Same(t, call, wire.EncodeLine(line))
}

func checkEncodeRequest(t *testing.T, call parity.Call) {
	id := parity.Arg[int64](t, call, 0)
	method := parity.Arg[string](t, call, 1)
	params := json.RawMessage(nil)
	var once orchd.Optional[string]
	// The script records undefined params as null and places once in the fourth argument.
	if len(call.Args) == 4 {
		tag := parity.Arg[string](t, call, 3)
		once = orchd.Some(tag)
	}
	parity.Same(t, call, wire.EncodeRequest(id, method, params, once))
}

func checkParseRequest(t *testing.T, call parity.Call) {
	line := parity.Arg[string](t, call, 0)
	request, refusal := wire.ParseRequest(line, wire.Protocol())
	if refusal != nil {
		parity.Same(t, call, *refusal)
		return
	}
	parity.Same(t, call, request)
}

func TestDecodeReplyIdShapes(t *testing.T) {
	switch line := wire.DecodeLine(`{"kind":"reply","id":null,"result":{"ok":true}}`).(type) {
	case wire.ReplyLine:
		if line.Id.Set {
			t.Fatalf("a null reply id decoded as %d, want nil", line.Id.Value)
		}
	default:
		t.Fatalf("a reply with a null id did not decode")
	}
	switch line := wire.DecodeLine(`{"kind":"reply","id":7,"result":{"ok":true}}`).(type) {
	case wire.ReplyLine:
		if !line.Id.Set || line.Id.Value != 7 {
			t.Fatalf("a numeric reply id decoded as %v, want 7", line.Id)
		}
	default:
		t.Fatalf("a reply with a numeric id did not decode")
	}
	if wire.DecodeLine(`{"kind":"reply","result":{"ok":true}}`) != nil {
		t.Fatalf("a reply with no id key decoded, want nil")
	}
}

func TestParseRpcLineIdShapes(t *testing.T) {
	for _, input := range []string{
		`{"kind":"reply","id":9007199254740992,"result":{}}`,
		`{"kind":"error","id":9007199254740992,"error":{"code":"INVALID_REQUEST","message":"bad"}}`,
		`{"kind":"error","error":{"code":"INVALID_REQUEST","message":"bad"}}`,
	} {
		if got := wire.ParseRpcLine([]byte(input)); got != nil {
			t.Fatalf("ParseRpcLine(%s) = %v, want nil", input, got)
		}
	}
	for _, input := range []string{
		`{"kind":"reply","id":9007199254740991,"result":{}}`,
		`{"kind":"error","id":-9007199254740991,"error":{"code":"INVALID_REQUEST","message":"bad"}}`,
	} {
		if got := wire.ParseRpcLine([]byte(input)); got == nil {
			t.Fatalf("ParseRpcLine(%s) = nil, want valid line", input)
		}
	}
}

func TestParseRequestIdRange(t *testing.T) {
	for _, line := range []string{
		`{"id":9007199254740991,"method":"daemon-status"}`,
		`{"id":-9007199254740991,"method":"daemon-status"}`,
	} {
		if _, refusal := wire.ParseRequest(line, wire.Protocol()); refusal != nil {
			t.Fatalf("ParseRequest(%s) rejected a safe id", line)
		}
	}
	for _, line := range []string{
		`{"id":9007199254740992,"method":"daemon-status"}`,
		`{"id":-9007199254740992,"method":"daemon-status"}`,
	} {
		_, refusal := wire.ParseRequest(line, wire.Protocol())
		if refusal == nil {
			t.Fatalf("ParseRequest(%s) accepted an unsafe id", line)
		}
		got := *refusal
		want := wire.ErrorResponse(orchd.Optional[int64]{}, orchd.ErrorCode("INVALID_REQUEST"), "Request id must be a number or null")
		if got.Id.Set || got.Error != want.Error {
			t.Fatalf("ParseRequest(%s) = %+v, want %+v", line, got, want)
		}
	}
}
