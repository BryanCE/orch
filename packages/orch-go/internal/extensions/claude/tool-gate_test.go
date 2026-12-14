package claude

import (
	"encoding/json"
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

// ruledJSON is a RuledCallResult as the TypeScript RuledCall object reads.
func ruledJSON(result RuledCallResult) any {
	if result.Kind == RuledRefused {
		return map[string]any{"kind": "refused", "reason": result.Reason}
	}
	return map[string]any{"kind": "runs", "call": result.Call}
}

// stringifyOf is the JSON text of a Record for a test to compare.
func stringifyOf(t *testing.T, value any) string {
	t.Helper()
	text, err := Stringify(value)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestIsGatedTool(t *testing.T) {
	tests := map[string]bool{"Bash": true, "PowerShell": true, "Edit": true, "Write": true, "Read": false}
	for tool, want := range tests {
		if got := IsGatedTool(tool); got != want {
			t.Errorf("IsGatedTool(%s) = %v, want %v", tool, got, want)
		}
	}
}

func TestGateRequest(t *testing.T) {
	got := GateRequest("k", "/w", map[string]string{"ORCH_READ_ONLY": "1"}, recordOf(t, `{"tool":"Bash","command":"bun test"}`))
	want := `{"key":"k","cwd":"/w","tool":"Bash","input":{"tool":"Bash","command":"bun test"},"command":"bun test","env":{"ORCH_READ_ONLY":"1"}}`
	if text := stringifyOf(t, got); text != want {
		t.Fatalf("GateRequest = %s, want %s", text, want)
	}
	edit := GateRequest("k", "/w", map[string]string{}, recordOf(t, `{"tool":"Edit","file_path":"a.ts"}`))
	wantEdit := `{"key":"k","cwd":"/w","tool":"Edit","input":{"tool":"Edit","file_path":"a.ts"},"command":null,"env":{}}`
	if text := stringifyOf(t, edit); text != wantEdit {
		t.Fatalf("GateRequest = %s, want %s", text, wantEdit)
	}
}

func TestHookToolCall(t *testing.T) {
	call, ok := HookToolCall(recordOf(t, `{"tool_name":"Bash","tool_input":{"command":"ls"}}`))
	if !ok {
		t.Fatal("HookToolCall named no call")
	}
	if text := stringifyOf(t, call); text != `{"command":"ls","tool":"Bash"}` {
		t.Fatalf("HookToolCall = %s", text)
	}
	if _, ok := HookToolCall(recordOf(t, `{"tool_name":"Bash"}`)); ok {
		t.Error("a payload with no arguments named a call")
	}
	if _, ok := HookToolCall(recordOf(t, `{"tool_input":{"command":"ls"}}`)); ok {
		t.Error("a payload with no tool name named a call")
	}
}

func TestRuledCall(t *testing.T) {
	call := recordOf(t, `{"tool":"Bash","command":"bun test"}`)
	run, err := RuledCall(call, rulingOf(t, `{"ruling":"run"}`))
	if err != nil || run.Kind != RuledRuns || run.Call != call {
		t.Fatalf("run = %+v, %v", run, err)
	}
	refused, err := RuledCall(call, rulingOf(t, `{"ruling":"refuse","reason":"no"}`))
	if err != nil || refused.Kind != RuledRefused || refused.Reason != "no" {
		t.Fatalf("refuse = %+v, %v", refused, err)
	}
	locked, err := RuledCall(call, rulingOf(t, `{"ruling":"lock","command":"orch lock -- 'bun test'","lockWaitMs":180000}`))
	if err != nil {
		t.Fatal(err)
	}
	if text := stringifyOf(t, locked.Call); text != `{"tool":"Bash","command":"orch lock -- 'bun test'","timeout":300000}` {
		t.Fatalf("lock call = %s", text)
	}
	long := recordOf(t, `{"tool":"Bash","command":"bun test","timeout":500000}`)
	capped, err := RuledCall(long, rulingOf(t, `{"ruling":"lock","command":"L","lockWaitMs":180000}`))
	if err != nil {
		t.Fatal(err)
	}
	if text := stringifyOf(t, capped.Call); text != `{"tool":"Bash","command":"L","timeout":600000}` {
		t.Fatalf("capped lock call = %s", text)
	}
}

func TestPreToolUseOutput(t *testing.T) {
	call := recordOf(t, `{"tool":"Bash","command":"bun test"}`)
	run := rulingOf(t, `{"ruling":"run"}`)
	if out, err := PreToolUseOutput(call, &run); err != nil || out != nil {
		t.Fatalf("run printed %v, %v", out, err)
	}
	refuse := rulingOf(t, `{"ruling":"refuse","reason":"read-only"}`)
	out, err := PreToolUseOutput(call, &refuse)
	if err != nil {
		t.Fatal(err)
	}
	if text := stringifyOf(t, out); text != `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"read-only"}}` {
		t.Fatalf("refusal = %s", text)
	}
	lock := rulingOf(t, `{"ruling":"lock","command":"L","lockWaitMs":180000}`)
	out, err = PreToolUseOutput(call, &lock)
	if err != nil {
		t.Fatal(err)
	}
	if text := stringifyOf(t, out); text != `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"L","timeout":300000}}}` {
		t.Fatalf("rewrite = %s", text)
	}
	out, err = PreToolUseOutput(recordOf(t, `{"tool":"Edit","file_path":"a.ts"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"` + policy.NoRuling + `"}}`
	if text := stringifyOf(t, out); text != want {
		t.Fatalf("no ruling = %s, want %s", text, want)
	}
}

func TestToolGateParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/extensions/claude/tool-gate.ts") {
		switch c.Fn {
		case "isGatedTool":
			parity.Same(t, c, IsGatedTool(parity.Arg[string](t, c, 0)))
		case "gateRequest":
			parity.Same(t, c, GateRequest(parity.Arg[string](t, c, 0), parity.Arg[string](t, c, 1), parity.Arg[map[string]string](t, c, 2), parity.Arg[*Record](t, c, 3)))
		case "hookToolCall":
			call, ok := HookToolCall(parity.Arg[*Record](t, c, 0))
			if !ok {
				parity.Same(t, c, nil)
			} else {
				parity.Same(t, c, call)
			}
		case "preToolUseOutput":
			var ruling *orchd.ToolGateResult
			if len(c.Args) > 1 {
				ruling = parity.Arg[*orchd.ToolGateResult](t, c, 1)
			}
			output, err := PreToolUseOutput(parity.Arg[*Record](t, c, 0), ruling)
			if err != nil {
				parity.Same(t, c, err)
			} else {
				parity.Same(t, c, output)
			}
		case "ruledCall":
			result, err := RuledCall(parity.Arg[*Record](t, c, 0), parity.Arg[orchd.ToolGateResult](t, c, 1))
			if err != nil {
				parity.Same(t, c, err)
			} else {
				parity.Same(t, c, ruledJSON(result))
			}
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
