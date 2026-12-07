import { describe, expect, test } from "bun:test";
import { gateRequest, gateRuling, hookToolCall, isGatedTool, preToolUseOutput, ruledCall } from "../extensions/claude/tool-gate.ts";
import { NO_RULING } from "../src/policy/tool-gate-text.ts";
import type { ToolCallInput } from "../extensions/claude/mod-api.ts";

describe("Claude tool gate mapping", () => {
  test("gates only tools orch rules", () => {
    expect(isGatedTool("Bash")).toBe(true);
    expect(isGatedTool("Edit")).toBe(true);
    expect(isGatedTool("Write")).toBe(true);
    expect(isGatedTool("Read")).toBe(false);
  });

  test("builds requests with Bash command and environment", () => {
    const call: ToolCallInput = { tool: "Bash", command: "bun test" };
    expect(gateRequest("k", "/w", { ORCH_READ_ONLY: "1" }, call)).toEqual({
      key: "k",
      cwd: "/w",
      tool: "Bash",
      input: call,
      command: "bun test",
      env: { ORCH_READ_ONLY: "1" },
    });
    expect(gateRequest("k", "/w", {}, { tool: "Edit", file_path: "a.ts" }).command).toBeNull();
  });

  test("maps run, refuse, and lock rulings", () => {
    const call: ToolCallInput = { tool: "Bash", command: "bun test" };
    expect(ruledCall(call, { ruling: "run" })).toEqual({ kind: "runs", call });
    expect(ruledCall(call, { ruling: "refuse", reason: "no" })).toEqual({ kind: "refused", reason: "no" });
    expect(ruledCall(call, { ruling: "lock", command: "orch lock -- 'bun test'", lockWaitMs: 180_000 })).toEqual({
      kind: "runs",
      call: { tool: "Bash", command: "orch lock -- 'bun test'", timeout: 300_000 },
    });
    expect(ruledCall({ ...call, timeout: 500_000 }, { ruling: "lock", command: "L", lockWaitMs: 180_000 })).toEqual({
      kind: "runs",
      call: { tool: "Bash", command: "L", timeout: 600_000 },
    });
  });

  test("a PreToolUse payload becomes the call the mod sees, and one without a tool is no call", () => {
    expect(hookToolCall({ tool_name: "Bash", tool_input: { command: "ls" } })).toEqual({ tool: "Bash", command: "ls" });
    expect(hookToolCall({ tool_name: "Bash" })).toBeUndefined();
    expect(hookToolCall({ tool_input: { command: "ls" } })).toBeUndefined();
  });

  test("the hook prints a refusal, a rewritten input, or nothing to let the call run", () => {
    const call: ToolCallInput = { tool: "Bash", command: "bun test" };
    expect(preToolUseOutput(call, { ruling: "run" })).toBeUndefined();
    expect(preToolUseOutput(call, { ruling: "refuse", reason: "read-only" })).toEqual({ hookSpecificOutput: { hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: "read-only" } });
    expect(preToolUseOutput(call, { ruling: "lock", command: "L", lockWaitMs: 180_000 })).toEqual({ hookSpecificOutput: { hookEventName: "PreToolUse", updatedInput: { command: "L", timeout: 300_000 } } });
  });

  test("a call orchd gives no ruling on is refused", () => {
    expect(gateRuling({ ruling: "lock", command: "L" })).toBeUndefined();
    expect(preToolUseOutput({ tool: "Edit", file_path: "a.ts" }, gateRuling(undefined))).toEqual({ hookSpecificOutput: { hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: NO_RULING } });
  });
});
