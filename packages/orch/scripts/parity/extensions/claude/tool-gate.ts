import { call, printCalls } from "../../calls.ts";
import { gateRequest, hookToolCall, isGatedTool, preToolUseOutput, ruledCall } from "../../../../extensions/claude/tool-gate.ts";
import type { ToolCallInput } from "../../../../extensions/claude/mod-api.ts";
import type { ResultOf } from "../../../../src/protocol/methods.ts";

const bash: ToolCallInput = { tool: "Bash", command: "bun test" };
const lockRuling: ResultOf<"tool-gate"> = { ruling: "lock", command: "L", lockWaitMs: 180_000 };

printCalls([
  call("isGatedTool", isGatedTool, "Bash"),
  call("isGatedTool", isGatedTool, "Read"),
  call("gateRequest", gateRequest, "k", "/w", { ORCH_READ_ONLY: "1" }, bash),
  call("gateRequest", gateRequest, "k", "/w", {}, { tool: "Edit", file_path: "a.ts" }),
  call("hookToolCall", hookToolCall, { tool_name: "Bash", tool_input: { command: "ls" } }),
  call("hookToolCall", hookToolCall, { tool_name: "Bash" }),
  call("preToolUseOutput", preToolUseOutput, bash, { ruling: "run" }),
  call("preToolUseOutput", preToolUseOutput, bash, { ruling: "refuse", reason: "read-only" }),
  call("preToolUseOutput", preToolUseOutput, bash, lockRuling),
  call("preToolUseOutput", preToolUseOutput, { tool: "Edit", file_path: "a.ts" }, undefined),
  call("ruledCall", ruledCall, bash, { ruling: "run" }),
  call("ruledCall", ruledCall, bash, { ruling: "refuse", reason: "no" }),
  call("ruledCall", ruledCall, bash, { ruling: "lock", command: "orch lock -- 'bun test'", lockWaitMs: 180_000 }),
  call("ruledCall", ruledCall, { ...bash, timeout: 500_000 }, { ruling: "lock", command: "L", lockWaitMs: 180_000 }),
]);
