package herdr

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type parseResult[T any] struct {
	Success bool `json:"success"`
	Data    *T   `json:"data,omitempty"`
}

func parsed[T any](data []byte, parse func([]byte) (T, error)) parseResult[T] {
	value, err := parse(data)
	if err != nil {
		return parseResult[T]{Success: false}
	}
	return parseResult[T]{Success: true, Data: &value}
}

func TestHerdrReplyUnwrapsResultEnvelope(t *testing.T) {
	got, err := HerdrReply([]byte(`{"result":{"shown":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"shown":true}` {
		t.Fatalf("HerdrReply() = %s", got)
	}
}

func TestHerdrReplyPreservesBareReply(t *testing.T) {
	input := []byte(`{"shown":true}`)
	got, err := HerdrReply(input)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(input) {
		t.Fatalf("HerdrReply() = %s, want %s", got, input)
	}
}

func TestWireParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/wire.ts") {
		switch call.Fn {
		case "ParsePane":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParsePane))
		case "ParseTab":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseTab))
		case "ParsePaneListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParsePaneListReply))
		case "ParseTabListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseTabListReply))
		case "ParseAgentListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseAgentListReply))
		case "ParseProcessInfoReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseProcessInfoReply))
		case "ParseNotificationAnswer":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseNotificationAnswer))
		case "ParseTabOpenReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseTabOpenReply))
		case "ParseMoveReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseMoveReply))
		case "ParsePaneOpenReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParsePaneOpenReply))
		case "ParseLayoutReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseLayoutReply))
		case "ParseWorkspaceOpenReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseWorkspaceOpenReply))
		case "ParseWorkspaceListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseWorkspaceListReply))
		case "ParseShownPanesReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), ParseShownPanesReply))
		case "readNotificationAnswer":
			parity.Same(t, call, ReadNotificationAnswer(parity.Arg[string](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
