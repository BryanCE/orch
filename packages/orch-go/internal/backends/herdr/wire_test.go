package herdr_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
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
	got, err := herdr.HerdrReply([]byte(`{"result":{"shown":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"shown":true}` {
		t.Fatalf("HerdrReply() = %s", got)
	}
}

func TestHerdrReplyPreservesBareReply(t *testing.T) {
	input := []byte(`{"shown":true}`)
	got, err := herdr.HerdrReply(input)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(input) {
		t.Fatalf("HerdrReply() = %s, want %s", got, input)
	}
}

// wireChecks maps each parity function of the wire script to the check that compares its Go result.
func wireChecks() map[string]func(*testing.T, parity.Call) {
	return map[string]func(*testing.T, parity.Call){
		"ParsePane":               checkParsedReply(herdr.ParsePane),
		"ParseTab":                checkParsedReply(herdr.ParseTab),
		"ParsePaneListReply":      checkParsedReply(herdr.ParsePaneListReply),
		"ParseTabListReply":       checkParsedReply(herdr.ParseTabListReply),
		"ParseAgentListReply":     checkParsedReply(herdr.ParseAgentListReply),
		"ParseProcessInfoReply":   checkParsedReply(herdr.ParseProcessInfoReply),
		"ParseNotificationAnswer": checkParsedReply(herdr.ParseNotificationAnswer),
		"ParseTabOpenReply":       checkParsedReply(herdr.ParseTabOpenReply),
		"ParseMoveReply":          checkParsedReply(herdr.ParseMoveReply),
		"ParsePaneOpenReply":      checkParsedReply(herdr.ParsePaneOpenReply),
		"ParseLayoutReply":        checkParsedReply(herdr.ParseLayoutReply),
		"ParseWorkspaceOpenReply": checkParsedReply(herdr.ParseWorkspaceOpenReply),
		"ParseWorkspaceListReply": checkParsedReply(herdr.ParseWorkspaceListReply),
		"ParseShownPanesReply":    checkParsedReply(herdr.ParseShownPanesReply),
		"readNotificationAnswer":  checkNotificationAnswer,
	}
}

// checkParsedReply compares the parse of a call's first argument with the call's recorded result.
func checkParsedReply[T any](parse func(json.RawMessage) (T, error)) func(*testing.T, parity.Call) {
	return func(t *testing.T, call parity.Call) {
		parity.Same(t, call, parsed(parity.Arg[json.RawMessage](t, call, 0), parse))
	}
}

// checkNotificationAnswer compares ReadNotificationAnswer of a call's first argument with the recorded result.
func checkNotificationAnswer(t *testing.T, call parity.Call) {
	parity.Same(t, call, herdr.ReadNotificationAnswer(parity.Arg[string](t, call, 0)))
}

func TestWireParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/herdr/wire.ts") {
		check, ok := wireChecks()[call.Fn]
		if !ok {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		check(t, call)
	}
}
