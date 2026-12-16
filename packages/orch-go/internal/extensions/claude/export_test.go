package claude

var RecordOf = recordOf
var RecordFromJSON = recordFromJSON
var PayloadFrom = payloadFrom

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
