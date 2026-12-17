import { afterEach, describe, expect, test } from "bun:test";
import { gateToolCall as gateToolCallWithEnvironment } from "../src/daemon/server/handlers/tool-gate.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { OrchSettings } from "../src/types/settings.ts";
import { testServices } from "./helpers/services.ts";
import { chooseOrchGrants, testGuard } from "./helpers/signing.ts";
import { seedAgent, seedOrch } from "./helpers/agent.ts";
import { seedStatus } from "./helpers/presence.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const gateToolCall = (directory: OrchDir, settings: OrchSettings, request: Parameters<typeof gateToolCallWithEnvironment>[2]) => gateToolCallWithEnvironment(directory, settings, request, () => process.env.ORCH_GARM_BINARY, () => ({ ...process.env }));

const directories: OrchDir[] = [];
afterEach(() => {
  while (directories.length) removeTempDir(directories.pop()!);
});

function fixture(): { directory: OrchDir; key: string; settings: OrchSettings } {
  const directory = tempOrchDir("orch-tool-gate-rpc-");
  directories.push(directory);
  const key = mintAgentId();
  seedStatus(directory, key, { agent: "claude", pid: process.pid, state: "working" });
  const settings = testServices({ orchDir: directory, settings: { locked_commands: { commands: ["bun test"] }, gated_commands: ["git push"], denied_commands: { commands: ["bun check"], applies_to: ["slave"] } } }).settings.current();
  return { directory, key, settings };
}

describe("tool-gate RPC handler", () => {
  test("refuses an unknown agent before applying read-only rulings", () => {
    const { directory, settings } = fixture();
    const key = mintAgentId();
    expect(gateToolCall(directory, settings, { key, cwd: "/w", tool: "Write", input: { tool: "Write", file_path: "/w/a.md" }, command: null, env: { ORCH_READ_ONLY: "1" } })).toEqual({ ruling: "refuse", reason: `agent ${key} does not exist` });
  });

  test("runs an unlocked command without read-only env", () => {
    const { directory, key, settings } = fixture();
    expect(gateToolCall(directory, settings, { key, cwd: "/w", tool: "Bash", input: { tool: "Bash", command: "ls" }, command: "ls", env: {} })).toEqual({ ruling: "run" });
  });

  test("locks a matching command and uses configured lock wait", () => {
    const { directory, key, settings } = fixture();
    const ruling = gateToolCall(directory, settings, { key, cwd: "/w", tool: "Bash", input: { tool: "Bash", command: "bun test a.test.ts" }, command: "bun test a.test.ts", env: {} });
    expect(ruling.ruling).toBe("lock");
    if (ruling.ruling !== "lock") throw new Error("expected a lock ruling");
    expect(ruling.lockWaitMs).toBe(settings.timeouts.lock_wait_ms);
    expect(ruling.command.endsWith("lock -- 'bun test a.test.ts'")).toBe(true);
  });

  test("refuses read-only Bash", () => {
    const { directory, key, settings } = fixture();
    expect(gateToolCall(directory, settings, { key, cwd: "/w", tool: "Bash", input: { tool: "Bash", command: "ls" }, command: "ls", env: { ORCH_READ_ONLY: "1" } })).toEqual({ ruling: "refuse", reason: "orch refused this tool: this agent is read-only." });
  });

  test("allows read-only writes under the output directory and refuses other writes", () => {
    const { directory, key, settings } = fixture();
    const env = { ORCH_READ_ONLY: "1", ORCH_OUT_DIR: "/out" };
    expect(gateToolCall(directory, settings, { key, cwd: "/w", tool: "Write", input: { tool: "Write", file_path: "/out/a.md" }, command: null, env })).toEqual({ ruling: "run" });
    expect(gateToolCall(directory, settings, { key, cwd: "/w", tool: "Write", input: { tool: "Write", file_path: "/w/a.md" }, command: null, env }).ruling).toBe("refuse");
  });

  test("does not refuse reads for a read-only agent", () => {
    const { directory, key, settings } = fixture();
    expect(gateToolCall(directory, settings, { key, cwd: "/w", tool: "Read", input: { tool: "Read", file_path: "/w/a.md" }, command: null, env: { ORCH_READ_ONLY: "1" } })).toEqual({ ruling: "run" });
  });

  test("a gated command is refused until a human approves it, and the approval is spent once", () => {
    const { directory, key, settings } = fixture();
    const call = { key, cwd: "/w", tool: "Bash", input: { tool: "Bash", command: "git push" }, command: "git push", env: {} };
    const refused = gateToolCall(directory, settings, call);
    if (refused.ruling !== "refuse") throw new Error("expected a refusal");
    expect(gateToolCall(directory, settings, call)).toEqual(refused);
    const id = /orch grant (\S+)/.exec(refused.reason)?.[1] ?? "";
    chooseOrchGrants(directory);
    testGuard(directory).approve(id);
    expect(gateToolCall(directory, settings, call)).toEqual({ ruling: "run" });
    expect(gateToolCall(directory, settings, call).ruling).toBe("refuse");
  });

  test("with nothing chosen, a gated command stays refused: no plain approval reaches it", () => {
    const { directory, key, settings } = fixture();
    const call = { key, cwd: "/w", tool: "Bash", input: { tool: "Bash", command: "git push" }, command: "git push", env: {} };
    const refused = gateToolCall(directory, settings, call);
    if (refused.ruling !== "refuse") throw new Error("expected a refusal");
    const id = /orch grant (\S+)/.exec(refused.reason)?.[1] ?? "";
    expect(() => testGuard(directory).approve(id)).toThrow();
    expect(gateToolCall(directory, settings, call)).toEqual(refused);
  });

  test("a gated command sent through orch lock by hand still needs the grant", () => {
    const { directory, key, settings } = fixture();
    const command = "orch lock -- 'git push'";
    expect(gateToolCall(directory, settings, { key, cwd: "/w", tool: "Bash", input: { tool: "Bash", command }, command, env: {} }).ruling).toBe("refuse");
  });

  test("a denied command is refused for a covered role, with no grant, only as the whole command", () => {
    const { directory, settings } = fixture();
    const orchestrator = mintAgentId();
    const worker = mintAgentId();
    seedOrch(directory, orchestrator);
    seedAgent(worker, { spawnedBy: orchestrator }, directory);
    const shell = (key: string, command: string) => gateToolCall(directory, settings, { key, cwd: "/w", tool: "Bash", input: { tool: "Bash", command }, command, env: {} });
    expect(shell(worker, "bun check").ruling).toBe("refuse");
    expect(shell(worker, "cd x && bun check 2>&1 | tail -5").ruling).toBe("refuse");
    expect(shell(worker, "bun check src/a.ts")).toEqual({ ruling: "run" });
    expect(shell(orchestrator, "bun check")).toEqual({ ruling: "run" });
  });
});
