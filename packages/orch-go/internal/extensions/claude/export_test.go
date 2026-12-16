package claude

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

type HookPayload = hookPayload
type ToolCall = toolCall
type CallRefused = callRefused
type CallRewritten = callRewritten
type CallRuns = callRuns
type TranscriptUsageTotals = transcriptUsageTotals

const ClassicEventPrefix = classicEventPrefix

var IsEnvelopeField = isEnvelopeField

var EventSummary = eventSummary
var GateRequest = gateRequest
var HookToolCall = hookToolCall
var IsGatedTool = isGatedTool
var PreToolUseOutput = preToolUseOutput
var RuledCall = ruledCall
var StopWakesLater = stopWakesLater
var TranscriptUsage = transcriptUsage

type CallRuling = callRuling
type Record = record

// JSON is the record as JSON.stringify writes it.
func (r *record) JSON() []byte { return r.json() }

type BoolValue = boolValue

var CliEvent = cliEvent
var EventName = eventName
var FromSchema = fromSchema

type ListValue = listValue

var NewRecord = newRecord

type NullValue = nullValue
type NumberValue = numberValue

var PayloadOf = payloadOf

type TextValue = textValue

// Model is the model the payload names, or nil when it names none.
func (p hookPayload) Model() *orchd.ModelRef { return p.model }

// WriteJSON writes the number as JSON.stringify does.
func (v numberValue) WriteJSON(b *strings.Builder) { v.writeJSON(b) }

// Delete removes key from the record.
func (r *record) Delete(key string) { r.delete(key) }
