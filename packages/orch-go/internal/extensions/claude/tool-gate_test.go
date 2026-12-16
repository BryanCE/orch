package claude_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

// rulingOf reads orchd's ruling from its JSON for a test.
func rulingOf(t *testing.T, data string) orchd.ToolGateResult {
	t.Helper()
	var ruling orchd.ToolGateResult
	if err := json.Unmarshal([]byte(data), &ruling); err != nil {
		t.Fatalf("ruling %s: %v", data, err)
	}
	return ruling
}

// callOf reads a call as the mod sees it, a record with its tool's name under "tool".
func callOf(t *testing.T, data string) claude.ToolCall {
	t.Helper()
	return callFromRecord(claude.RecordOf(t, data))
}

func callFromRecord(input *claude.Record) claude.ToolCall {
	tool, _ := input.Text("tool")
	return claude.ToolCall{Tool: tool, Input: input}
}

// ruledJSON is a CallRuling as the TypeScript RuledCall object reads.
func ruledJSON(call claude.ToolCall, ruling claude.CallRuling) any {
	switch ruling := ruling.(type) {
	case claude.CallRefused:
		return map[string]any{"kind": "refused", "reason": ruling.Reason}
	case claude.CallRewritten:
		return map[string]any{"kind": "runs", "call": ruling.Call.Input}
	default:
		return map[string]any{"kind": "runs", "call": call.Input}
	}
}

// jsonOf is the JSON text of a value for a test to compare.
func jsonOf(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestIsGatedTool(t *testing.T) {
	tests := map[string]bool{"Bash": true, "PowerShell": true, "Edit": true, "Write": true, "Read": false}
	for tool, want := range tests {
		if got := claude.IsGatedTool(tool); got != want {
			t.Errorf("IsGatedTool(%s) = %v, want %v", tool, got, want)
		}
	}
}

func TestGateRequest(t *testing.T) {
	got, err := claude.GateRequest("k", "/w", map[string]string{"ORCH_READ_ONLY": "1"}, callOf(t, `{"tool":"Bash","command":"bun test"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"key":"k","cwd":"/w","tool":"Bash","input":{"tool":"Bash","command":"bun test"},"command":"bun test","env":{"ORCH_READ_ONLY":"1"}}`
	if text := jsonOf(t, got); text != want {
		t.Fatalf("GateRequest = %s, want %s", text, want)
	}
	edit, err := claude.GateRequest("k", "/w", map[string]string{}, callOf(t, `{"tool":"Edit","file_path":"a.ts"}`))
	if err != nil {
		t.Fatal(err)
	}
	wantEdit := `{"key":"k","cwd":"/w","tool":"Edit","input":{"tool":"Edit","file_path":"a.ts"},"command":null,"env":{}}`
	if text := jsonOf(t, edit); text != wantEdit {
		t.Fatalf("GateRequest = %s, want %s", text, wantEdit)
	}
}

func TestHookToolCall(t *testing.T) {
	call, ok := claude.HookToolCall(claude.PayloadFrom(t, `{"tool_name":"Bash","tool_input":{"command":"ls"}}`))
	if !ok {
		t.Fatal("HookToolCall named no call")
	}
	if text := string(call.Input.JSON()); text != `{"command":"ls","tool":"Bash"}` || call.Tool != "Bash" {
		t.Fatalf("HookToolCall = %s for %s", text, call.Tool)
	}
	if _, ok := claude.HookToolCall(claude.PayloadFrom(t, `{"tool_name":"Bash"}`)); ok {
		t.Error("a payload with no arguments named a call")
	}
	if _, ok := claude.HookToolCall(claude.PayloadFrom(t, `{"tool_input":{"command":"ls"}}`)); ok {
		t.Error("a payload with no tool name named a call")
	}
}

// rewrittenCall runs a ruling that must rewrite the call, and returns the rewritten call.
func rewrittenCall(t *testing.T, call claude.ToolCall, ruling orchd.ToolGateResult) claude.CallRewritten {
	t.Helper()
	result, err := claude.RuledCall(call, ruling)
	if err != nil {
		t.Fatal(err)
	}
	var rewritten claude.CallRewritten
	switch held := result.(type) {
	case claude.CallRewritten:
		rewritten = held
	default:
		t.Fatalf("ruling = %T, want callRewritten", result)
	}
	return rewritten
}

func TestRuledCallRunsOrRefuses(t *testing.T) {
	call := callOf(t, `{"tool":"Bash","command":"bun test"}`)
	run, err := claude.RuledCall(call, rulingOf(t, `{"ruling":"run"}`))
	if err != nil || run != (claude.CallRuns{}) {
		t.Fatalf("run = %+v, %v", run, err)
	}
	refused, err := claude.RuledCall(call, rulingOf(t, `{"ruling":"refuse","reason":"no"}`))
	if err != nil || refused != (claude.CallRefused{Reason: "no"}) {
		t.Fatalf("refuse = %+v, %v", refused, err)
	}
}

func TestRuledCallRewritesLock(t *testing.T) {
	call := callOf(t, `{"tool":"Bash","command":"bun test"}`)
	locked := rewrittenCall(t, call, rulingOf(t, `{"ruling":"lock","command":"orch lock -- 'bun test'","lockWaitMs":180000}`))
	if text := string(locked.Call.Input.JSON()); text != `{"tool":"Bash","command":"orch lock -- 'bun test'","timeout":300000}` {
		t.Fatalf("lock call = %s", text)
	}
	long := callOf(t, `{"tool":"Bash","command":"bun test","timeout":500000}`)
	capped := rewrittenCall(t, long, rulingOf(t, `{"ruling":"lock","command":"L","lockWaitMs":180000}`))
	if text := string(capped.Call.Input.JSON()); text != `{"tool":"Bash","command":"L","timeout":600000}` {
		t.Fatalf("capped lock call = %s", text)
	}
}

func TestPreToolUseOutput(t *testing.T) {
	call := callOf(t, `{"tool":"Bash","command":"bun test"}`)
	run := rulingOf(t, `{"ruling":"run"}`)
	if out, err := claude.PreToolUseOutput(call, &run); err != nil || out != nil {
		t.Fatalf("run printed %v, %v", out, err)
	}
	refuse := rulingOf(t, `{"ruling":"refuse","reason":"read-only"}`)
	out, err := claude.PreToolUseOutput(call, &refuse)
	if err != nil {
		t.Fatal(err)
	}
	if text := jsonOf(t, out); text != `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"read-only"}}` {
		t.Fatalf("refusal = %s", text)
	}
	lock := rulingOf(t, `{"ruling":"lock","command":"L","lockWaitMs":180000}`)
	out, err = claude.PreToolUseOutput(call, &lock)
	if err != nil {
		t.Fatal(err)
	}
	if text := jsonOf(t, out); text != `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"L","timeout":300000}}}` {
		t.Fatalf("rewrite = %s", text)
	}
	out, err = claude.PreToolUseOutput(callOf(t, `{"tool":"Edit","file_path":"a.ts"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"` + policy.NoRuling + `"}}`
	if text := jsonOf(t, out); text != want {
		t.Fatalf("no ruling = %s, want %s", text, want)
	}
}

func TestToolGateParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/extensions/claude/tool-gate.ts") {
		switch c.Fn {
		case "isGatedTool":
			checkIsGated(t, c)
		case "gateRequest":
			checkGateRequest(t, c)
		case "hookToolCall":
			checkHookToolCall(t, c)
		case "preToolUseOutput":
			checkPreToolUseOutput(t, c)
		case "ruledCall":
			checkRuledCall(t, c)
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}

func checkIsGated(t *testing.T, c parity.Call) {
	parity.Same(t, c, claude.IsGatedTool(parity.Arg[string](t, c, 0)))
}

func checkGateRequest(t *testing.T, c parity.Call) {
	request, err := claude.GateRequest(parity.Arg[string](t, c, 0), parity.Arg[string](t, c, 1), parity.Arg[map[string]string](t, c, 2), callFromRecord(parity.Arg[*claude.Record](t, c, 3)))
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, c, request)
}

func checkHookToolCall(t *testing.T, c parity.Call) {
	call, ok := claude.HookToolCall(parity.Arg[claude.HookPayload](t, c, 0))
	if !ok {
		parity.Same(t, c, json.RawMessage("null"))
		return
	}
	parity.Same(t, c, call.Input)
}

func checkPreToolUseOutput(t *testing.T, c parity.Call) {
	var ruling *orchd.ToolGateResult
	if len(c.Args) > 1 {
		ruling = parity.Arg[*orchd.ToolGateResult](t, c, 1)
	}
	output, err := claude.PreToolUseOutput(callFromRecord(parity.Arg[*claude.Record](t, c, 0)), ruling)
	if err != nil {
		parity.SameError(t, c, err)
		return
	}
	parity.Same(t, c, output)
}

func checkRuledCall(t *testing.T, c parity.Call) {
	call := callFromRecord(parity.Arg[*claude.Record](t, c, 0))
	result, err := claude.RuledCall(call, parity.Arg[orchd.ToolGateResult](t, c, 1))
	if err != nil {
		parity.SameError(t, c, err)
		return
	}
	parity.Same(t, c, ruledJSON(call, result))
}
