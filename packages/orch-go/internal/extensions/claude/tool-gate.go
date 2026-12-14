package claude

import (
	"errors"
	"maps"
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

// GateRequest is what the hook asks orchd about one call. cwd is the session's directory, and env is the
// read-only env of its launch. The command is the call's command for a shell, and null for any other tool.
func GateRequest(key, cwd string, env map[string]string, call *Record) *Record {
	tool := callTool(call)
	var command any
	if line, ok := call.Get("command").(string); ok && slices.Contains(ClaudeTools.Shells, tool) {
		command = line
	}
	envRecord := NewRecord()
	for _, name := range slices.Sorted(maps.Keys(env)) {
		envRecord.Set(name, env[name])
	}
	request := NewRecord()
	request.Set("key", key)
	request.Set("cwd", cwd)
	request.Set("tool", tool)
	request.Set("input", call)
	request.Set("command", command)
	request.Set("env", envRecord)
	return request
}

// callTool is the name of the tool a call makes.
func callTool(call *Record) string {
	tool, _ := call.Get("tool").(string)
	return tool
}

// HookToolCall is the call a PreToolUse payload names: its tool, and its arguments beside it, as the mod sees a
// call. A payload with no tool name or no argument object names no call.
func HookToolCall(input *Record) (*Record, bool) {
	tool, ok := input.Get("tool_name").(string)
	args, argsOK := input.Get("tool_input").(*Record)
	if !ok || !argsOK {
		return nil, false
	}
	call := args.Clone()
	call.Set("tool", tool)
	return call, true
}

// ShellTimeoutWithWait is the shell timeout with the lock wait added, so waiting for the lock never eats the
// command's own time. A timeout that is no number counts as the default.
func ShellTimeoutWithWait(timeout any, lockWaitMs float64) float64 {
	own := float64(shellDefaultTimeoutMs)
	if number, ok := timeout.(float64); ok {
		own = number
	}
	return math.Min(shellMaxTimeoutMs, own+lockWaitMs)
}

// RuledCallKind says whether orch lets a tool call run or refuses it.
type RuledCallKind string

const (
	// RuledRuns is a call that runs, as the model made it or with the input orch rewrote.
	RuledRuns RuledCallKind = "runs"
	// RuledRefused is a call orch refuses, with the reason the model reads in place of its result.
	RuledRefused RuledCallKind = "refused"
)

// RuledCallResult is the call as orch lets it run, or the refusal in its place.
type RuledCallResult struct {
	Kind   RuledCallKind
	Reason string
	Call   *Record
}

// RuledCall is what orchd's ruling on a call means in Claude's terms. A run keeps the same call; a lock runs the
// call with its command replaced by the locked command and its timeout extended for the lock wait.
func RuledCall(call *Record, ruling orchd.ToolGateResult) (RuledCallResult, error) {
	kind, err := ruling.Kind()
	if err != nil {
		return RuledCallResult{}, err
	}
	switch kind {
	case orchd.ToolGateResultKindRefuse:
		refuse, err := ruling.AsRefuse()
		if err != nil {
			return RuledCallResult{}, err
		}
		return RuledCallResult{Kind: RuledRefused, Reason: refuse.Reason}, nil
	case orchd.ToolGateResultKindRun:
		return RuledCallResult{Kind: RuledRuns, Call: call}, nil
	case orchd.ToolGateResultKindLock:
		lock, err := ruling.AsLock()
		if err != nil {
			return RuledCallResult{}, err
		}
		locked := call.Clone()
		locked.Set("command", lock.Command)
		locked.Set("timeout", ShellTimeoutWithWait(call.Get("timeout"), lock.LockWaitMs))
		return RuledCallResult{Kind: RuledRuns, Call: locked}, nil
	default:
		// The TypeScript message names the ruling object, which String renders as [object Object].
		return RuledCallResult{}, errors.New("unknown ruling [object Object]")
	}
}

// hookOutput is what the PreToolUse hook prints: the decision under its hook event name.
func hookOutput(decision *Record) *Record {
	hookEvent := NewRecord()
	hookEvent.Set("hookEventName", "PreToolUse")
	output := NewRecord()
	output.Set("hookSpecificOutput", Spread(hookEvent, decision))
	return output
}

// PreToolUseOutput is what the PreToolUse hook prints for one call orchd ruled on, or nil to let the call run as
// it is. A refusal denies the call. A rewrite carries no permission decision, so the user's own rules still
// judge the new command. A call orchd gave no ruling on (a nil ruling) is refused.
func PreToolUseOutput(call *Record, ruling *orchd.ToolGateResult) (*Record, error) {
	ruled := RuledCallResult{Kind: RuledRefused, Reason: policy.NoRuling}
	if ruling != nil {
		result, err := RuledCall(call, *ruling)
		if err != nil {
			return nil, err
		}
		ruled = result
	}
	if ruled.Kind == RuledRefused {
		decision := NewRecord()
		decision.Set("permissionDecision", "deny")
		decision.Set("permissionDecisionReason", ruled.Reason)
		return hookOutput(decision), nil
	}
	if ruled.Call == call {
		return nil, nil
	}
	updated := ruled.Call.Clone()
	updated.Delete("tool")
	decision := NewRecord()
	decision.Set("updatedInput", updated)
	return hookOutput(decision), nil
}
