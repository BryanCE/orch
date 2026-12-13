package acp

import (
	"encoding/json"
	"testing"
)

func TestIDRoundTripPreservesJSONType(t *testing.T) {
	for _, input := range []string{`7`, `"7"`} {
		var id ID
		if err := json.Unmarshal([]byte(input), &id); err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(id)
		if err != nil {
			t.Fatal(err)
		}
		if string(encoded) != input {
			t.Errorf("round trip = %s, want %s", encoded, input)
		}
	}
}

func TestDecodeMessageDistinguishesAbsentIDFromNull(t *testing.T) {
	withoutID, kind, err := decodeMessage([]byte(`{"jsonrpc":"2.0","method":"notify"}`))
	if err != nil || kind != messageNotification || withoutID.hasID {
		t.Fatalf("missing id classified as %v, hasID=%v, err=%v", kind, withoutID.hasID, err)
	}
	withNullID, kind, err := decodeMessage([]byte(`{"jsonrpc":"2.0","id":null,"method":"request"}`))
	if err != nil || kind != messageRequest || !withNullID.hasID || withNullID.ID == nil || withNullID.ID.String() != "null" {
		t.Fatalf("null id classified as %v, hasID=%v, id=%v, err=%v", kind, withNullID.hasID, withNullID.ID, err)
	}
}

func TestDecodeMessageDistinguishesAbsentResultFromNull(t *testing.T) {
	withoutResult, kind, err := decodeMessage([]byte(`{"jsonrpc":"2.0","id":1}`))
	if err == nil || kind != messageInvalid || withoutResult.hasResult {
		t.Fatalf("missing result classified as %v, hasResult=%v, err=%v", kind, withoutResult.hasResult, err)
	}
	withNullResult, kind, err := decodeMessage([]byte(`{"jsonrpc":"2.0","id":1,"result":null}`))
	if err != nil || kind != messageSuccess || !withNullResult.hasResult || string(withNullResult.Result) != "null" {
		t.Fatalf("null result classified as %v, hasResult=%v, result=%s, err=%v", kind, withNullResult.hasResult, withNullResult.Result, err)
	}
}

func TestErrorCodeValues(t *testing.T) {
	codes := map[string]int{
		"parse":                CodeParseError,
		"invalid request":      CodeInvalidRequest,
		"method not found":     CodeMethodNotFound,
		"invalid params":       CodeInvalidParams,
		"internal":             CodeInternalError,
		"cancelled":            CodeRequestCancelled,
		"authentication":       CodeAuthRequired,
		"resource":             CodeResourceNotFound,
		"unsupported protocol": CodeUnsupportedProtocol,
	}
	want := map[string]int{
		"parse":                -32700,
		"invalid request":      -32600,
		"method not found":     -32601,
		"invalid params":       -32602,
		"internal":             -32603,
		"cancelled":            -32800,
		"authentication":       -32000,
		"resource":             -32002,
		"unsupported protocol": -32022,
	}
	for name, code := range want {
		if got := codes[name]; got != code {
			t.Errorf("%s code = %d, want %d", name, got, code)
		}
	}
}
