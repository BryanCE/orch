package codex

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// notifyMaxText is the most characters of the final text a notify status carries, the ellipsis included.
const notifyMaxText = 400

// NotifyStatus is the status a Codex notify event reports to orchd. Absent fields are left out of the JSON,
// as the TypeScript leaves undefined fields out.
type NotifyStatus struct {
	State       orchd.AgentState `json:"state"`
	LastText    *string          `json:"lastText,omitempty"`
	SessionPath *string          `json:"sessionPath,omitempty"`
	Project     string           `json:"project"`
	FinishedAt  int64            `json:"finishedAt"`
}

// NotifyResult is the final result a Codex notify event reports to orchd, untruncated.
type NotifyResult struct {
	Text        string  `json:"text"`
	SessionPath *string `json:"sessionPath,omitempty"`
	FinishedAt  int64   `json:"finishedAt"`
}

// NotifyReport is what one Codex notify event reports: its status always, and its result when the event carries a final text.
type NotifyReport struct {
	Status NotifyStatus
	Result *NotifyResult
}

// NotifySessionPath returns the headless log path the backend recorded at spawn, read from ORCH_AGENT_LOG,
// or nil when the variable is unset or blank.
func NotifySessionPath(getenv func(string) string) *string {
	return text.TextValue(getenv("ORCH_AGENT_LOG"))
}

// NotifyReports builds what a Codex notify event reports from its payload. The event settles a turn, so its
// exit code is always 0: that is what makes the state "done" rather than "idle".
func NotifyReports(output *string, sessionPath *string, project string, finishedAt int64) NotifyReport {
	exitCode := 0
	state := DetectCodexState(types.StateDetectionInput{Output: output, ExitCode: &exitCode})
	resultText := ExtractCodexResult(CodexResultExtractionInput{Output: output})
	report := NotifyReport{Status: NotifyStatus{
		State:       state,
		SessionPath: sessionPath,
		Project:     project,
		FinishedAt:  finishedAt,
	}}
	if resultText != nil {
		report.Status.LastText = text.TruncateOptional(*resultText, notifyMaxText)
		report.Result = &NotifyResult{Text: *resultText, SessionPath: sessionPath, FinishedAt: finishedAt}
	}
	return report
}
