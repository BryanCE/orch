package server_test

import (
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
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
	line := server.NewPresenceLine()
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
			AgentId: "a1", State: "done", UpdatedAt: 7, LastError: orchd.Some(text), ModelProvider: orchd.Some(text), ModelId: orchd.Some(text), Thinking: orchd.Some(text), Task: orchd.Some(text),
			DispatchId: orchd.Some(text), LastText: orchd.Some(text), CurrentFile: orchd.Some(text), FilesTouched: orchd.Some(text), TokensIn: orchd.Some(number), TokensOut: orchd.Some(number),
			CacheRead: orchd.Some(number), CacheWrite: orchd.Some(number), Cost: orchd.Some(number), ContextTokens: orchd.Some(number), ContextPercent: orchd.Some(number), Turns: orchd.Some(number),
			SessionPath: orchd.Some(text), SessionId: orchd.Some(text), Project: orchd.Some(text), ExtensionHash: orchd.Some(text), StartedAt: orchd.Some(number), FinishedAt: orchd.Some(number),
			BlockedMessage: orchd.Some(text),
		},
	}
	for _, row := range rows {
		want := encodedFields(t)(json.Marshal(row))
		delete(want, "agentId")
		delete(want, "updatedAt")
		got, err := server.LoggedFields(row)
		if err != nil {
			t.Fatal(err)
		}
		sameFields(t, got, want)
	}
}

func TestControlOutcomeRecordIsTheReportAndItsTime(t *testing.T) {
	failure, thinking := "no <model>", types.ThinkingLevel("high")
	pending := types.ControlOutcomeReport{ControlOutcomeBody: orchd.ControlOutcomeBody{Id: "c1", Command: "model"}, Key: "a1"}
	pending.Requested.Model = "p/m"
	failed := types.ControlOutcomeReport{ControlOutcomeBody: orchd.ControlOutcomeBody{Id: "c2", Command: "model", Error: failure}, Key: "a1"}
	failed.Requested.Model = "p/m"
	failed.Applied = &struct {
		Model    string              `json:"model"`
		Thinking orchd.ThinkingLevel `json:"thinking,omitempty"`
	}{Model: "p/m", Thinking: thinking}
	reports := []types.ControlOutcomeReport{pending, failed}
	for _, report := range reports {
		want := encodedFields(t)(json.Marshal(report))
		want["ts"] = json.RawMessage("100")
		got, err := server.ControlOutcomeRecord(report, 100)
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
		got, err := server.ResultRecord("a1", result, 99)
		if err != nil {
			t.Fatal(err)
		}
		sameFields(t, got, want)
	}
}
