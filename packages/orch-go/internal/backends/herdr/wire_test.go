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

func parsed[T any](data json.RawMessage, parse func(json.RawMessage) (T, error)) parseResult[T] {
	value, err := parse(data)
	if err != nil {
		return parseResult[T]{Success: false}
	}
	return parseResult[T]{Success: true, Data: &value}
}

func TestHerdrReplyUnwrapsResultEnvelope(t *testing.T) {
	got, err := herdrReply([]byte(`{"result":{"shown":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"shown":true}` {
		t.Fatalf("HerdrReply() = %s", got)
	}
}

func TestHerdrReplyPreservesBareReply(t *testing.T) {
	input := []byte(`{"shown":true}`)
	got, err := herdrReply(input)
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
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parsePane))
		case "ParseTab":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseTab))
		case "ParsePaneListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parsePaneListReply))
		case "ParseTabListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseTabListReply))
		case "ParseAgentListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseAgentListReply))
		case "ParseProcessInfoReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseProcessInfoReply))
		case "ParseNotificationAnswer":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseNotificationAnswer))
		case "ParseTabOpenReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseTabOpenReply))
		case "ParseMoveReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseMoveReply))
		case "ParsePaneOpenReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parsePaneOpenReply))
		case "ParseLayoutReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseLayoutReply))
		case "ParseWorkspaceOpenReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseWorkspaceOpenReply))
		case "ParseWorkspaceListReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseWorkspaceListReply))
		case "ParseShownPanesReply":
			parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parseShownPanesReply))
		case "readNotificationAnswer":
			parity.Same(t, call, ReadNotificationAnswer(parity.Arg[string](t, call, 0)))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
