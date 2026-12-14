package claude

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

// Claude's shell timeouts in milliseconds: two minutes when a call sets none, ten minutes at most.
const (
	shellDefaultTimeoutMs = 120000
	shellMaxTimeoutMs     = 600000
)

// IsGatedTool reports whether orch rules on a tool: the shells, and the tools that write.
func IsGatedTool(tool string) bool {
	return slices.Contains(ClaudeTools.Shells, tool) || slices.Contains(ClaudeTools.Writes, tool)
}

// ToolCall is one tool call: its tool's name, and the call as the mod sees it, the call's arguments with the
// tool's name under "tool".
type ToolCall struct {
	Tool  string
	Input *Record
}

// GateRequest is what the hook asks orchd about one call. cwd is the session's directory, and env is the
// read-only env of its launch. The command is the call's command for a shell, and null for any other tool.
func GateRequest(key, cwd string, env map[string]string, call ToolCall) (orchd.ToolGateRequest, error) {
	var input orchd.JsonValue
	if err := input.UnmarshalJSON(call.Input.JSON()); err != nil {
		return orchd.ToolGateRequest{}, err
	}
	var command *string
	if line, ok := call.Input.Text("command"); ok && slices.Contains(ClaudeTools.Shells, call.Tool) {
		command = &line
	}
	return orchd.ToolGateRequest{Key: key, Cwd: cwd, Tool: call.Tool, Input: &input, Command: command, Env: env}, nil
}

// HookToolCall is the call a PreToolUse payload names: its tool, and its arguments beside it, as the mod sees a
// call. A payload with no tool name or no argument object names no call.
func HookToolCall(input hookPayload) (ToolCall, bool) {
	if input.toolName == nil || input.toolInput == nil {
		return ToolCall{}, false
	}
	call := input.toolInput.Clone()
	call.Set("tool", textValue(*input.toolName))
	return ToolCall{Tool: *input.toolName, Input: call}, true
}

// ShellTimeoutWithWait is the shell timeout with the lock wait added, so waiting for the lock never eats the
// command's own time. A call with no timeout counts as the default.
func ShellTimeoutWithWait(timeout *float64, lockWaitMs float64) float64 {
	own := float64(shellDefaultTimeoutMs)
	if timeout != nil {
		own = *timeout
	}
	return math.Min(shellMaxTimeoutMs, own+lockWaitMs)
}

// CallRuling is what orch decides about a tool call: CallRuns, CallRewritten or CallRefused.
type CallRuling interface{ callRuling() }

// CallRuns is a call that runs as the model made it.
type CallRuns struct{}

// CallRewritten is a call that runs with the input orch rewrote.
type CallRewritten struct{ Call ToolCall }

// CallRefused is a call orch refuses, with the reason the model reads in place of its result.
type CallRefused struct{ Reason string }

func (CallRuns) callRuling()      {}
func (CallRewritten) callRuling() {}
func (CallRefused) callRuling()   {}

// RuledCall is what orchd's ruling on a call means in Claude's terms. A run keeps the same call; a lock runs the
// call with its command replaced by the locked command and its timeout extended for the lock wait.
func RuledCall(call ToolCall, ruling orchd.ToolGateResult) (CallRuling, error) {
	kind, err := ruling.Kind()
	if err != nil {
		return nil, err
	}
	switch kind {
	case orchd.ToolGateResultKindRefuse:
		refuse, err := ruling.AsRefuse()
		if err != nil {
			return nil, err
		}
		return CallRefused{Reason: refuse.Reason}, nil
	case orchd.ToolGateResultKindRun:
		return CallRuns{}, nil
	case orchd.ToolGateResultKindLock:
		lock, err := ruling.AsLock()
		if err != nil {
			return nil, err
		}
		locked := call.Input.Clone()
		locked.Set("command", textValue(lock.Command))
		var own *float64
		if number, ok := call.Input.Number("timeout"); ok {
			own = &number
		}
		locked.Set("timeout", numberValue(ShellTimeoutWithWait(own, lock.LockWaitMs)))
		return CallRewritten{Call: ToolCall{Tool: call.Tool, Input: locked}}, nil
	default:
		// The TypeScript message names the ruling object, which String renders as [object Object].
		return nil, errors.New("unknown ruling [object Object]")
	}
}

// HookOutput is what the PreToolUse hook prints: a refusal or a rewrite.
type HookOutput interface{ hookOutput() }

type refusalOutput struct {
	HookSpecificOutput refusal `json:"hookSpecificOutput"`
}

type refusal struct {
	HookEventName            string `json:"hookEventName"`
	PermissionDecision       string `json:"permissionDecision"`
	PermissionDecisionReason string `json:"permissionDecisionReason"`
}

type rewriteOutput struct {
	HookSpecificOutput rewrite `json:"hookSpecificOutput"`
}

type rewrite struct {
	HookEventName string  `json:"hookEventName"`
	UpdatedInput  *Record `json:"updatedInput"`
}

func (refusalOutput) hookOutput() {}
func (rewriteOutput) hookOutput() {}

func denyOutput(reason string) HookOutput {
	return refusalOutput{refusal{HookEventName: "PreToolUse", PermissionDecision: "deny", PermissionDecisionReason: reason}}
}

// PreToolUseOutput is what the PreToolUse hook prints for one call orchd ruled on, or nil to let the call run as
// it is. A refusal denies the call. A rewrite carries no permission decision, so the user's own rules still
// judge the new command. A call orchd gave no ruling on (a nil ruling) is refused.
func PreToolUseOutput(call ToolCall, ruling *orchd.ToolGateResult) (HookOutput, error) {
	if ruling == nil {
		return denyOutput(policy.NoRuling), nil
	}
	ruled, err := RuledCall(call, *ruling)
	if err != nil {
		return nil, err
	}
	switch ruled := ruled.(type) {
	case CallRefused:
		return denyOutput(ruled.Reason), nil
	case CallRuns:
		return nil, nil
	case CallRewritten:
		updated := ruled.Call.Input.Clone()
		updated.Delete("tool")
		return rewriteOutput{rewrite{HookEventName: "PreToolUse", UpdatedInput: updated}}, nil
	default:
		return nil, fmt.Errorf("claude: call ruling %T is not handled", ruled)
	}
}
