package server

import (
	"encoding/json"
	"errors"
	"maps"
	"math"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// encodedFields is one value's own JSON encoding, read back field by field. A record built by naming
// fields is compared with it, so a field the type gains and the record does not name fails a test.
func encodedFields(t *testing.T) func(encoded []byte, err error) map[string]json.RawMessage {
	t.Helper()
	return func(encoded []byte, err error) map[string]json.RawMessage {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}
		return fields
	}
}

func sameFields(t *testing.T, got, want map[string]json.RawMessage) {
	t.Helper()
	same := maps.EqualFunc(got, want, func(a, b json.RawMessage) bool { return string(a) == string(b) })
	if !same {
		t.Fatalf("fields\n got %s\nwant %s", got, want)
	}
}

func TestPresenceLineKeepsTheFirstFieldThatDidNotEncode(t *testing.T) {
	line := NewPresenceLine()
	line.Field("held")(json.Marshal("x"))
	line.Field("cost")(json.Marshal(math.NaN()))
	line.Field("turns")(json.Marshal(math.Inf(1)))
	_, err := line.Record()
	var unsupported *json.UnsupportedValueError
	if !errors.As(err, &unsupported) || err.Error() != "presence field cost: json: unsupported value: NaN" {
		t.Fatalf("err = %v", err)
	}
}

func TestLoggedFieldsNameEveryRowFieldButTheTwoTheLineSays(t *testing.T) {
	text, number := "<x>", 1.5
	rows := []orchd.AgentStatusRow{
		{AgentId: "a1", State: "working", UpdatedAt: 7},
		{
			AgentId: "a1", State: "done", UpdatedAt: 7, LastError: &text, ModelProvider: &text, ModelId: &text, Thinking: &text, Task: &text,
			DispatchId: &text, LastText: &text, CurrentFile: &text, FilesTouched: &text, TokensIn: &number, TokensOut: &number,
			CacheRead: &number, CacheWrite: &number, Cost: &number, ContextTokens: &number, ContextPercent: &number, Turns: &number,
			SessionPath: &text, SessionId: &text, Project: &text, ExtensionHash: &text, StartedAt: &number, FinishedAt: &number,
			BlockedMessage: &text,
		},
	}
	for _, row := range rows {
		want := encodedFields(t)(json.Marshal(row))
		delete(want, "agentId")
		delete(want, "updatedAt")
		got, err := loggedFields(row)
		if err != nil {
			t.Fatal(err)
		}
		sameFields(t, got, want)
	}
}

func TestControlOutcomeRecordIsTheReportAndItsTime(t *testing.T) {
	failure, thinking := "no <model>", types.ThinkingLevel("high")
	reports := []types.ControlOutcomeReport{
		{ControlOutcome: types.ControlOutcome{ID: "c1", Command: "model", Requested: types.ControlRequested{Model: "p/m"}}, Key: "a1"},
		{ControlOutcome: types.ControlOutcome{ID: "c2", Command: "model", Requested: types.ControlRequested{Model: "p/m"}, Applied: &types.ControlApplied{Model: "p/m", Thinking: orchd.Some(thinking)}, Error: failure}, Key: "a1"},
	}
	for _, report := range reports {
		want := encodedFields(t)(json.Marshal(report))
		want["ts"] = json.RawMessage("100")
		got, err := controlOutcomeRecord(report, 100)
		if err != nil {
			t.Fatal(err)
		}
		sameFields(t, got, want)
	}
}

func TestResultRecordIsTheReportItsTimeAndItsAgent(t *testing.T) {
	full := types.ResultReport{
		Model: orchd.PatchSet(orchd.ModelRef{Provider: "p", Id: "m"}), Thinking: orchd.PatchSet("high"), Task: orchd.PatchSet("<t>"),
		DispatchId: orchd.PatchSet("d1"), Tokens: orchd.PatchSet(orchd.ReportedTokens{Input: 1, Output: 2, CacheRead: 3, CacheWrite: 4}),
		Cost: orchd.PatchSet(1.5), Turns: orchd.PatchSet(3.0), SessionPath: orchd.PatchSet("/s"), Text: "all done", FinishedAt: 20,
	}
	reset := types.ResultReport{
		Model: orchd.PatchReset[orchd.ModelRef](), Thinking: orchd.PatchReset[string](), Task: orchd.PatchReset[string](),
		DispatchId: orchd.PatchReset[string](), Tokens: orchd.PatchReset[orchd.ReportedTokens](), Cost: orchd.PatchReset[float64](),
		Turns: orchd.PatchReset[float64](), SessionPath: orchd.PatchReset[string](), Text: "x", FinishedAt: 8,
	}
	for _, result := range []types.ResultReport{full, reset, {Text: "bare", FinishedAt: 1}} {
		want := encodedFields(t)(json.Marshal(result))
		want["ts"] = json.RawMessage("99")
		want["key"] = json.RawMessage(`"a1"`)
		got, err := resultRecord("a1", result, 99)
		if err != nil {
			t.Fatal(err)
		}
		sameFields(t, got, want)
	}
}
