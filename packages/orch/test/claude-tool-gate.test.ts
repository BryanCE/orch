import { describe, expect, test } from "bun:test";
import { gateRequest, isGatedTool, ruledCall } from "../extensions/claude/tool-gate.ts";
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
});
