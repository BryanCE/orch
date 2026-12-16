package codex

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NotifyStatus is the status a Codex notify event reports to orchd. Absent fields are left out of the JSON,
// as the TypeScript leaves undefined fields out.
type NotifyStatus struct {
	State       orchd.AgentState       `json:"state"`
	LastText    orchd.Optional[string] `json:"lastText,omitzero"`
	SessionPath orchd.Optional[string] `json:"sessionPath,omitzero"`
	Project     string                 `json:"project"`
	FinishedAt  int64                  `json:"finishedAt"`
}

// NotifyResult is the final result a Codex notify event reports to orchd, untruncated.
type NotifyResult struct {
	Text        string                 `json:"text"`
	SessionPath orchd.Optional[string] `json:"sessionPath,omitzero"`
	FinishedAt  int64                  `json:"finishedAt"`
}

// notifyReport is what one Codex notify event reports: its status always, and its result when the event carries a final text.
type notifyReport struct {
	Status NotifyStatus
	Result *NotifyResult
}

// NotifySessionPath returns the headless log path the backend recorded at spawn, read from ORCH_AGENT_LOG,
// or absent when the variable is unset or blank.
func NotifySessionPath(getenv func(string) string) orchd.Optional[string] {
	return text.TextString(getenv("ORCH_AGENT_LOG"))
}

// NotifyReports builds what a Codex notify event reports from its payload. The event settles a turn, so its
// exit code is always 0: that is what makes the state "done" rather than "idle". The status's final text is cut to
// reportTextChars characters, the ellipsis included.
func NotifyReports(output orchd.Optional[string], sessionPath orchd.Optional[string], project string, finishedAt int64, reportTextChars int64) notifyReport {
	exitCode := 0
	state := DetectCodexState(types.StateDetectionInput{Output: output, ExitCode: orchd.Some(exitCode)})
	resultText := ExtractCodexResult(CodexResultExtractionInput{Output: output})
	report := notifyReport{Status: NotifyStatus{
		State:       state,
		SessionPath: sessionPath,
		Project:     project,
		FinishedAt:  finishedAt,
	}}
	if resultText.Set {
		report.Status.LastText = text.TruncateStringOptional(resultText.Value, int(reportTextChars))
		report.Result = &NotifyResult{Text: resultText.Value, SessionPath: sessionPath, FinishedAt: finishedAt}
	}
	return report
}
