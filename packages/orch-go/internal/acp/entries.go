package acp

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// pendingMessage is a message whose chunks are still arriving.
type pendingMessage struct {
	role      orchd.SessionViewEntryRole
	text      string
	messageID types.Null[string]
}

// toolState is what the builder remembers of a tool call between its updates.
type toolState struct {
	name      string
	content   []acpgo.ToolCallContent
	rawOutput json.RawMessage
}

// entryBuilder builds transcript entries. A mutex guards it because updates and flushes arrive from
// different goroutines.
type entryBuilder struct {
	mu      sync.Mutex
	pending *pendingMessage
	tools   map[string]*toolState
}

// newAcpEntryBuilder builds normalized transcript entries without exposing protocol details.
func newAcpEntryBuilder() *entryBuilder {
	return &entryBuilder{tools: map[string]*toolState{}}
}

// messageIDOf turns the id of a chunk into the text the builder compares.
func messageIDOf(id *acpgo.MessageId) types.Null[string] {
	if id == nil {
		return types.Null[string]{}
	}
	return types.Null[string]{Set: true, Value: string(*id)}
}

func sameMessageID(a, b types.Null[string]) bool {
	return a.Set == b.Set && (!a.Set || a.Value == b.Value)
}

// rawText is a raw JSON value as text: a string as itself, anything else as compact JSON, and an
// absent value as the empty string.
func rawText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if raw[0] == '"' && json.Unmarshal(raw, &text) == nil {
		return text
	}
	var compact bytes.Buffer
	if json.Compact(&compact, raw) == nil {
		return compact.String()
	}
	return string(raw)
}

func (b *entryBuilder) flush() []orchd.SessionViewEntry {
	if b.pending == nil {
		return nil
	}
	pending := b.pending
	b.pending = nil
	text := pending.text
	return []orchd.SessionViewEntry{orchd.SessionViewEntry{Role: pending.role, Text: text}}
}

// Flush returns the message still being joined, if any.
func (b *entryBuilder) Flush() []orchd.SessionViewEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.flush()
}

// chunk joins one message chunk into the pending message. A chunk of another role or message
// first completes the pending one.
func (b *entryBuilder) chunk(role orchd.SessionViewEntryRole, chunk acpgo.ContentChunk) []orchd.SessionViewEntry {
	messageID := messageIDOf(chunk.MessageID)
	var entries []orchd.SessionViewEntry
	if b.pending != nil && (b.pending.role != role || !sameMessageID(b.pending.messageID, messageID)) {
		entries = b.flush()
	}
	switch block := chunk.Content.(type) {
	case acpgo.TextContent:
		if b.pending == nil {
			b.pending = &pendingMessage{role: role, text: block.Text, messageID: messageID}
		} else {
			b.pending.text += block.Text
		}
	}
	return entries
}

// toolUpdate folds one tool call update into what is remembered of the call, and completes the
// call when the update says it finished.
func (b *entryBuilder) toolUpdate(entries []orchd.SessionViewEntry, update acpgo.ToolCallUpdate) []orchd.SessionViewEntry {
	key := string(update.ToolCallID)
	tool := b.foldTool(key, update)
	if !update.Status.Set || update.Status.Null {
		return entries
	}
	status := update.Status.Value
	if status != acpgo.ToolCallStatusCompleted && status != acpgo.ToolCallStatusFailed {
		return entries
	}
	failed := status == acpgo.ToolCallStatusFailed
	entries = append(entries, orchd.SessionViewEntry{Role: orchd.Tool, Tool: tool.name, Text: tool.text(), IsError: orchd.Some(failed)})
	delete(b.tools, key)
	return entries
}

// foldTool merges the fields an update sets into the remembered call named key and remembers it.
func (b *entryBuilder) foldTool(key string, update acpgo.ToolCallUpdate) *toolState {
	tool := b.tools[key]
	if tool == nil {
		name := key
		if update.Title.Set && !update.Title.Null {
			name = update.Title.Value
		}
		tool = &toolState{name: name}
	}
	if update.Name.Set && !update.Name.Null {
		tool.name = update.Name.Value
	}
	if update.Content.Set {
		tool.content = nil
		if !update.Content.Null {
			tool.content = update.Content.Value
		}
	}
	if update.RawOutput.Set {
		tool.rawOutput = json.RawMessage("null")
		if !update.RawOutput.Null {
			tool.rawOutput = update.RawOutput.Value
		}
	}
	b.tools[key] = tool
	return tool
}

// text is what a finished call shows: its text content, else its raw output.
func (tool *toolState) text() string {
	var texts []string
	for _, item := range tool.content {
		switch content := item.(type) {
		case acpgo.ContentToolCallContent:
			switch block := content.Content.Content.(type) {
			case acpgo.TextContent:
				texts = append(texts, block.Text)
			}
		}
	}
	if len(texts) > 0 {
		return strings.Join(texts, "\n")
	}
	return rawText(tool.rawOutput)
}

// Push takes one update and returns the entries it completes.
func (b *entryBuilder) Push(update acpgo.SessionUpdate) []orchd.SessionViewEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch chunk := update.(type) {
	case acpgo.AgentMessageChunk:
		return b.chunk(orchd.Assistant, chunk.ContentChunk)
	case acpgo.UserMessageChunk:
		return b.chunk(orchd.User, chunk.ContentChunk)
	}
	entries := b.flush()
	switch u := update.(type) {
	case acpgo.ToolCallStarted:
		name := u.Title
		if u.Name != nil {
			name = *u.Name
		}
		b.tools[string(u.ToolCallID)] = &toolState{name: name, content: u.Content, rawOutput: u.RawOutput}
		entries = append(entries, orchd.SessionViewEntry{Role: orchd.Assistant, ToolCalls: []orchd.SessionToolCall{{Name: name, Arg: rawText(u.RawInput)}}})
	case acpgo.ToolCallUpdated:
		entries = b.toolUpdate(entries, u.ToolCallUpdate)
	case acpgo.PlanUpdate:
		lines := make([]string, len(u.Entries))
		for i, item := range u.Entries {
			lines[i] = string(item.Status) + " " + item.Content
		}
		text := strings.Join(lines, "\n")
		entries = append(entries, orchd.SessionViewEntry{Role: orchd.Assistant, Text: text})
	}
	return entries
}

// outcomeOf maps every protocol stop reason to a presence outcome.
func outcomeOf(stop acpgo.StopReason) types.TurnOutcome {
	switch stop {
	case acpgo.StopReasonEndTurn:
		return types.TurnOutcome{State: orchd.AgentState("done")}
	case acpgo.StopReasonCancelled:
		return types.TurnOutcome{State: orchd.AgentState("aborted")}
	case acpgo.StopReasonMaxTokens, acpgo.StopReasonMaxTurnRequests, acpgo.StopReasonRefusal:
		return failedOutcome(stop)
	}
	return failedOutcome(stop)
}

// failedOutcome is the error outcome that names the stop reason, for a known reason or an unknown one off the wire.
func failedOutcome(stop acpgo.StopReason) types.TurnOutcome {
	return types.TurnOutcome{State: orchd.AgentState("error"), Error: orchd.Some(string(stop))}
}
