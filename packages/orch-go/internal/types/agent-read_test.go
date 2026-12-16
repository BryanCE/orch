package types_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
)

func TestParseResultLookup(t *testing.T) {
	got, err := types.ParseResultLookup(json.RawMessage(`{"kind":"found","source":"presence","payload":"done"}`))
	if err != nil {
		t.Fatal(err)
	}
	switch found := got.(type) {
	case types.FoundResultLookup:
		if found.Source != types.ResultSourcePresence {
			t.Fatalf("got %#v", got)
		}
	default:
		t.Fatalf("got %#v", got)
	}
	got, err = types.ParseResultLookup(json.RawMessage(`{"kind":"missing","reason":"none"}`))
	switch missing := got.(type) {
	case types.MissingResultLookup:
		if err != nil || missing.Reason != "none" {
			t.Fatalf("got %#v, %v", got, err)
		}
	default:
		t.Fatalf("got %#v, %v", got, err)
	}
	if _, err := types.ParseResultLookup(json.RawMessage(`{"kind":"other"}`)); err == nil {
		t.Fatal("expected an error for an unknown kind")
	}
	if _, err := types.ParseResultLookup(json.RawMessage(`{"kind":"found","source":"nowhere","payload":1}`)); err == nil {
		t.Fatal("expected an error for an unknown source")
	}
}

func TestParseTailLookup(t *testing.T) {
	got, err := types.ParseTailLookup(json.RawMessage(`{"kind":"missing","reason":"no session"}`))
	switch missing := got.(type) {
	case types.MissingTailLookup:
		if err != nil || missing.Reason != "no session" {
			t.Fatalf("got %#v, %v", got, err)
		}
	default:
		t.Fatalf("got %#v, %v", got, err)
	}
	if _, err := types.ParseTailLookup(json.RawMessage(`[]`)); err == nil {
		t.Fatal("expected an error for a non-object")
	}
}

func TestParseSessionLookup(t *testing.T) {
	got, err := types.ParseSessionLookup(json.RawMessage(`{"kind":"found","sessionPath":"/s","view":null}`))
	if err != nil {
		t.Fatal(err)
	}
	switch found := got.(type) {
	case types.FoundSessionLookup:
		if found.SessionPath != "/s" || found.View != nil {
			t.Fatalf("got %#v", got)
		}
	default:
		t.Fatalf("got %#v", got)
	}
	if _, err := types.ParseSessionLookup(json.RawMessage(`{"kind":"x"}`)); err == nil {
		t.Fatal("expected an error for an unknown kind")
	}
}
