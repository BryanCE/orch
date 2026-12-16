package acp

import (
	"encoding/json"
	"reflect"
	"testing"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// entryMaps is the JSON form of entries, one map each.
func entryMaps(t *testing.T, entries []orchd.SessionViewEntry) []map[string]any {
	t.Helper()
	encoded, err := json.Marshal(entries)
	if err != nil {
		t.Fatalf("marshal entries: %v", err)
	}
	var out []map[string]any
	if err := json.Unmarshal(encoded, &out); err != nil {
		t.Fatalf("unmarshal entries: %v", err)
	}
	return out
}

// wantEntries fails the test unless entries carry every member of want, entry by entry.
func wantEntries(t *testing.T, entries []orchd.SessionViewEntry, want ...map[string]any) {
	t.Helper()
	got := entryMaps(t, entries)
	if len(got) != len(want) {
		t.Fatalf("got %d entries %v, want %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		for key, value := range want[i] {
			if !reflect.DeepEqual(got[i][key], value) {
				t.Errorf("entry %d member %q = %#v, want %#v", i, key, got[i][key], value)
			}
		}
	}
}

func agentChunk(text string, id *acpgo.MessageId) acpgo.SessionUpdate {
	return acpgo.AgentMessageChunk{ContentChunk: acpgo.ContentChunk{Content: acpgo.TextContent{Text: text}, MessageID: id}}
}

func userChunk(text string) acpgo.SessionUpdate {
	return acpgo.UserMessageChunk{ContentChunk: acpgo.ContentChunk{Content: acpgo.TextContent{Text: text}}}
}

func TestAcpEntryBuilderJoinsChunksOfOneMessage(t *testing.T) {
	builder := newAcpEntryBuilder()
	first := acpgo.MessageId("m1")
	if entries := builder.Push(agentChunk("hel", &first)); len(entries) != 0 {
		t.Fatalf("first chunk returned %v", entries)
	}
	if entries := builder.Push(agentChunk("lo", &first)); len(entries) != 0 {
		t.Fatalf("second chunk returned %v", entries)
	}
	wantEntries(t, builder.Flush(), map[string]any{"role": "assistant", "text": "hello"})
	if entries := builder.Flush(); len(entries) != 0 {
		t.Fatalf("second flush returned %v", entries)
	}
}

func TestAcpEntryBuilderSplitsOnRoleAndMessageId(t *testing.T) {
	builder := newAcpEntryBuilder()
	first, second := acpgo.MessageId("m1"), acpgo.MessageId("m2")
	builder.Push(agentChunk("a", &first))
	wantEntries(t, builder.Push(agentChunk("b", &second)), map[string]any{"role": "assistant", "text": "a"})
	wantEntries(t, builder.Push(userChunk("c")), map[string]any{"role": "assistant", "text": "b"})
	wantEntries(t, builder.Flush(), map[string]any{"role": "user", "text": "c"})
}

func TestAcpEntryBuilderIgnoresNonTextChunks(t *testing.T) {
	builder := newAcpEntryBuilder()
	image := acpgo.AgentMessageChunk{ContentChunk: acpgo.ContentChunk{Content: acpgo.ImageContent{Data: "x", MimeType: "image/png"}}}
	if entries := builder.Push(image); len(entries) != 0 {
		t.Fatalf("image chunk returned %v", entries)
	}
	if entries := builder.Flush(); len(entries) != 0 {
		t.Fatalf("image chunk left a pending message %v", entries)
	}
}

func TestAcpEntryBuilderToolCallLifecycle(t *testing.T) {
	builder := newAcpEntryBuilder()
	builder.Push(agentChunk("thinking", nil))
	started := acpgo.ToolCallStarted{ToolCall: acpgo.ToolCall{ToolCallID: "t1", Title: "Run ls", RawInput: json.RawMessage(`{"cmd":"ls"}`)}}
	entries := builder.Push(started)
	wantEntries(t, entries,
		map[string]any{"role": "assistant", "text": "thinking"},
		map[string]any{"role": "assistant", "toolCalls": []any{map[string]any{"name": "Run ls", "arg": `{"cmd":"ls"}`}}},
	)
	progress := acpgo.ToolCallUpdated{ToolCallUpdate: acpgo.ToolCallUpdate{ToolCallID: "t1", Status: acpgo.Some(acpgo.ToolCallStatusInProgress)}}
	if entries := builder.Push(progress); len(entries) != 0 {
		t.Fatalf("progress update returned %v", entries)
	}
	content := []acpgo.ToolCallContent{
		acpgo.ContentToolCallContent{Content: acpgo.Content{Content: acpgo.TextContent{Text: "one"}}},
		acpgo.ContentToolCallContent{Content: acpgo.Content{Content: acpgo.TextContent{Text: "two"}}},
	}
	done := acpgo.ToolCallUpdated{ToolCallUpdate: acpgo.ToolCallUpdate{ToolCallID: "t1", Name: acpgo.Some("bash"), Status: acpgo.Some(acpgo.ToolCallStatusCompleted), Content: acpgo.Some(content)}}
	wantEntries(t, builder.Push(done), map[string]any{"role": "tool", "tool": "bash", "text": "one\ntwo"})
}

func TestAcpEntryBuilderFailedToolFallsBackToRawOutput(t *testing.T) {
	builder := newAcpEntryBuilder()
	failed := acpgo.ToolCallUpdated{ToolCallUpdate: acpgo.ToolCallUpdate{ToolCallID: "t2", Title: acpgo.Some("Edit"), Status: acpgo.Some(acpgo.ToolCallStatusFailed), RawOutput: acpgo.Some(json.RawMessage(`"boom"`))}}
	wantEntries(t, builder.Push(failed), map[string]any{"role": "tool", "tool": "Edit", "text": "boom", "isError": true})
	structured := acpgo.ToolCallUpdated{ToolCallUpdate: acpgo.ToolCallUpdate{ToolCallID: "t3", Status: acpgo.Some(acpgo.ToolCallStatusCompleted), RawOutput: acpgo.Some(json.RawMessage(`{"ok": true}`))}}
	wantEntries(t, builder.Push(structured), map[string]any{"role": "tool", "tool": "t3", "text": `{"ok":true}`})
	nothing := acpgo.ToolCallUpdated{ToolCallUpdate: acpgo.ToolCallUpdate{ToolCallID: "t4", Status: acpgo.Some(acpgo.ToolCallStatusCompleted)}}
	wantEntries(t, builder.Push(nothing), map[string]any{"role": "tool", "tool": "t4"})
	cleared := acpgo.ToolCallUpdated{ToolCallUpdate: acpgo.ToolCallUpdate{ToolCallID: "t5", Status: acpgo.Some(acpgo.ToolCallStatusCompleted), RawOutput: acpgo.Null[json.RawMessage]()}}
	wantEntries(t, builder.Push(cleared), map[string]any{"role": "tool", "text": "null"})
}

func TestAcpEntryBuilderPlanAndSilentUpdates(t *testing.T) {
	builder := newAcpEntryBuilder()
	plan := acpgo.PlanUpdate{Plan: acpgo.Plan{Entries: []acpgo.PlanEntry{
		{Content: "write", Priority: acpgo.PlanEntryPriorityHigh, Status: acpgo.PlanEntryStatusCompleted},
		{Content: "test", Priority: acpgo.PlanEntryPriorityLow, Status: acpgo.PlanEntryStatusPending},
	}}}
	wantEntries(t, builder.Push(plan), map[string]any{"role": "assistant", "text": "completed write\npending test"})
	thought := acpgo.AgentThoughtChunk{ContentChunk: acpgo.ContentChunk{Content: acpgo.TextContent{Text: "hmm"}}}
	if entries := builder.Push(thought); len(entries) != 0 {
		t.Fatalf("thought chunk returned %v", entries)
	}
	if entries := builder.Push(acpgo.UsageUpdated{}); len(entries) != 0 {
		t.Fatalf("usage update returned %v", entries)
	}
	if entries := builder.Push(acpgo.UnknownSessionUpdate{Kind: "future"}); len(entries) != 0 {
		t.Fatalf("unknown update returned %v", entries)
	}
}

func TestAcpEntryBuilderFlushesPendingBeforeOtherUpdates(t *testing.T) {
	builder := newAcpEntryBuilder()
	builder.Push(agentChunk("partial", nil))
	wantEntries(t, builder.Push(acpgo.UsageUpdated{}), map[string]any{"role": "assistant", "text": "partial"})
}

func TestOutcomeOf(t *testing.T) {
	cases := []struct {
		stop  acpgo.StopReason
		state string
		err   string
	}{
		{acpgo.StopReasonEndTurn, "done", ""},
		{acpgo.StopReasonCancelled, "aborted", ""},
		{acpgo.StopReasonRefusal, "error", "refusal"},
		{acpgo.StopReasonMaxTokens, "error", "max_tokens"},
		{acpgo.StopReasonMaxTurnRequests, "error", "max_turn_requests"},
	}
	for _, c := range cases {
		outcome := OutcomeOf(c.stop)
		if string(outcome.State) != c.state {
			t.Errorf("OutcomeOf(%q) state = %q, want %q", c.stop, outcome.State, c.state)
		}
		switch {
		case c.err == "" && outcome.Error.Set:
			t.Errorf("OutcomeOf(%q) error = %q, want none", c.stop, outcome.Error.Value)
		case c.err != "" && (!outcome.Error.Set || outcome.Error.Value != c.err):
			t.Errorf("OutcomeOf(%q) error = %v, want %q", c.stop, outcome.Error, c.err)
		}
	}
}

func TestRawText(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{`"plain"`, "plain"},
		{`{ "a": [1, 2] }`, `{"a":[1,2]}`},
		{"null", "null"},
		{"12", "12"},
	}
	for _, c := range cases {
		if got := rawText(json.RawMessage(c.raw)); got != c.want {
			t.Errorf("rawText(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
}

func TestSameMessageID(t *testing.T) {
	a, b, a2 := "a", "b", "a"
	if !js.SameOptional[string](nil, nil) || !js.SameOptional(&a, &a2) {
		t.Error("equal ids reported different")
	}
	if js.SameOptional(nil, &a) || js.SameOptional(&a, nil) || js.SameOptional(&a, &b) {
		t.Error("different ids reported equal")
	}
}
