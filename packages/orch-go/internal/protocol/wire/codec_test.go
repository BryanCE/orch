package wire_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// The script records undefined params as null and places once in the fourth argument.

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
