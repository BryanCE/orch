package parity

import (
	"encoding/json"
	"testing"
)

// callWith is a recorded call with the given result JSON and no arguments.
func callWith(result string) Call {
	return Call{Fn: "test", Result: json.RawMessage(result)}
}

func TestSameDropsNullFields(t *testing.T) {
	type withNil struct {
		X *int `json:"x"`
	}
	Same(t, callWith(`{}`), withNil{})
	Same(t, callWith(`{"x":null}`), withNil{})
}

func TestSameComparesNumbersAndEmptySlices(t *testing.T) {
	Same(t, callWith(`1.0`), 1)
	Same(t, callWith(`[]`), []string{})
}

func TestSameReportsDifference(t *testing.T) {
	// A failing sub-test would fail this test too, so the comparison Same runs is checked directly.
	if report := mismatch(callWith(`{"a":2}`), map[string]int{"a": 1}); report == "" {
		t.Fatal(`mismatch passed {"a":1} against {"a":2}`)
	}
	if report := mismatch(callWith(`{"error":"boom"}`), errorResultOf(errBoom{})); report != "" {
		t.Fatalf("mismatch failed a Go error against its TypeScript error: %s", report)
	}
}

func TestArgReadsInt(t *testing.T) {
	c := Call{Fn: "test", Args: []json.RawMessage{json.RawMessage(`3`)}}
	if got := Arg[int](t, c, 0); got != 3 {
		t.Fatalf("Arg[int] = %d, want 3", got)
	}
}

type errBoom struct{}

func (errBoom) Error() string { return "boom" }
