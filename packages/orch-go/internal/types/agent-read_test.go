package types

import (
	"encoding/json"
	"testing"
)

func TestParseResultLookup(t *testing.T) {
	got, err := ParseResultLookup(json.RawMessage(`{"kind":"found","source":"presence","payload":"done"}`))
	if err != nil {
		t.Fatal(err)
	}
	switch found := got.(type) {
	case FoundResultLookup:
		if found.Source != ResultSourcePresence {
			t.Fatalf("got %#v", got)
		}
	default:
		t.Fatalf("got %#v", got)
	}
	got, err = ParseResultLookup(json.RawMessage(`{"kind":"missing","reason":"none"}`))
	switch missing := got.(type) {
	case MissingResultLookup:
		if err != nil || missing.Reason != "none" {
			t.Fatalf("got %#v, %v", got, err)
		}
	default:
		t.Fatalf("got %#v, %v", got, err)
	}
	if _, err := ParseResultLookup(json.RawMessage(`{"kind":"other"}`)); err == nil {
		t.Fatal("expected an error for an unknown kind")
	}
	if _, err := ParseResultLookup(json.RawMessage(`{"kind":"found","source":"nowhere","payload":1}`)); err == nil {
		t.Fatal("expected an error for an unknown source")
	}
}

func TestParseTailLookup(t *testing.T) {
	got, err := ParseTailLookup(json.RawMessage(`{"kind":"missing","reason":"no session"}`))
	switch missing := got.(type) {
	case MissingTailLookup:
		if err != nil || missing.Reason != "no session" {
			t.Fatalf("got %#v, %v", got, err)
		}
	default:
		t.Fatalf("got %#v, %v", got, err)
	}
	if _, err := ParseTailLookup(json.RawMessage(`[]`)); err == nil {
		t.Fatal("expected an error for a non-object")
	}
}

func TestParseSessionLookup(t *testing.T) {
	got, err := ParseSessionLookup(json.RawMessage(`{"kind":"found","sessionPath":"/s","view":null}`))
	if err != nil {
		t.Fatal(err)
	}
	switch found := got.(type) {
	case FoundSessionLookup:
		if found.SessionPath != "/s" || found.View != nil {
			t.Fatalf("got %#v", got)
		}
	default:
		t.Fatalf("got %#v", got)
	}
	if _, err := ParseSessionLookup(json.RawMessage(`{"kind":"x"}`)); err == nil {
		t.Fatal("expected an error for an unknown kind")
	}
}
