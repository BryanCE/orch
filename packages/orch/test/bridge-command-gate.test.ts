import { PI_IDENTITY } from "../extensions/pi/vocabulary.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { createAgentPresence } from "../src/agent/presence.ts";
import { registerAgentTools } from "../src/agent/tools.ts";
import { NO_RULING } from "../src/policy/tool-gate-text.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { askFrom, stubDaemonLink } from "./helpers/daemon-client.ts";
import { testServices } from "./helpers/services.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { HarnessApi, HarnessContext, HarnessEventHandler } from "../src/types/agent.ts";
import type { ParamsOf, ResultOf } from "../src/protocol/methods.ts";

const roots: OrchDir[] = [];

afterEach(() => {
  for (const root of roots.splice(0)) removeTempDir(root);
});

function harnessContext(): HarnessContext {
  return {
    hasUI: false,
    sessionManager: { getSessionFile: () => undefined, getSessionId: () => "test-session", getBranch: () => [] },
    modelRegistry: { find: () => undefined },
    ui: { notify: () => undefined, setStatus: () => undefined, setWidget: () => undefined },
    isIdle: () => true,
    getContextUsage: () => undefined,
  };
}

/** What one tool call came to: what the handler returned, the input the tool runs with, and what orchd was asked. */
interface GatedCall {
  readonly answer: unknown;
  readonly input: Record<string, unknown>;
  readonly asked: readonly ParamsOf<"tool-gate">[];
}

/** Fire one tool_call at a bridge whose orchd answers `ruling`, as the agent `key` ("" when orchd does not know it). */
async function gatedCall(ruling: ResultOf<"tool-gate"> | undefined, toolName: string, input: Record<string, unknown>, key = "agent-1"): Promise<GatedCall> {
  const root = tempOrchDir("orch-bridge-gate-");
  roots.push(root);
  const settings = testServices({ orchDir: root }).settings;
  const handlers = new Map<string, HarnessEventHandler[]>();
  const harness: HarnessApi = {
    on: (name, handler) => { handlers.set(name, [...(handlers.get(name) ?? []), handler]); },
    registerTool: () => undefined,
    registerCommand: () => undefined,
    sendUserMessage: () => undefined,
    setModel: () => Promise.resolve(true),
    getThinkingLevel: () => undefined,
    setThinkingLevel: () => undefined,
    events: { on: () => undefined },
  };
  const asked: ParamsOf<"tool-gate">[] = [];
  const stub = stubDaemonLink();
  const daemon = ruling === undefined ? stub : { ...stub, ask: askFrom({ "tool-gate": (params) => { asked.push(params); return ruling; } }) };
  const presence = createAgentPresence({ now: Date.now, harness, identity: PI_IDENTITY, extensionHash: "test", daemon });
  presence.state.key = key;
  registerAgentTools(harness, { now: Date.now, presence, daemon, identity: PI_IDENTITY, notify: () => undefined, refreshLabels: () => Promise.resolve(), readOnly: null, worker: false }, settings);
  try {
    const event = { toolName, input: { ...input } };
    let answer: unknown;
    for (const handler of handlers.get("tool_call") ?? []) answer = await handler(event, harnessContext());
    return { answer, input: event.input, asked };
  } finally {
    presence.stopPresence();
  }
}

describe("bridge command gate", () => {
  test("every shell call of a known agent asks orchd's tool gate, bash and powershell alike", async () => {
    for (const tool of ["bash", "powershell"]) {
      const call = await gatedCall({ ruling: "run" }, tool, { command: "ssh -V" });
      expect(call.asked).toEqual([{ key: "agent-1", cwd: process.cwd(), tool, input: { command: "ssh -V" }, command: "ssh -V", env: {} }]);
      expect(call.answer).toBeUndefined();
    }
  });

  test("a refusal blocks the call with orchd's reason", async () => {
    const call = await gatedCall({ ruling: "refuse", reason: "ask the human to run: orch grant abc" }, "bash", { command: "ssh -V" });
    expect(call.answer).toEqual({ block: true, reason: "ask the human to run: orch grant abc" });
  });

  test("no answer from orchd blocks the call: a gate that cannot rule lets nothing through", async () => {
    expect((await gatedCall(undefined, "bash", { command: "ssh -V" })).answer).toEqual({ block: true, reason: NO_RULING });
  });

  test("a lock ruling runs orchd's command, its timeout grown by the lock wait; no timeout stays none", async () => {
    const lock: ResultOf<"tool-gate"> = { ruling: "lock", command: "orch lock -- 'bun test'", lockWaitMs: 180_000 };
    expect((await gatedCall(lock, "bash", { command: "bun test", timeout: 30 })).input).toEqual({ command: "orch lock -- 'bun test'", timeout: 210 });
    expect((await gatedCall(lock, "bash", { command: "bun test" })).input).toEqual({ command: "orch lock -- 'bun test'" });
  });

  test("a tool that runs no shell, or a session orchd does not know, asks nothing", async () => {
    expect((await gatedCall({ ruling: "refuse", reason: "no" }, "read", { command: "ssh -V" })).asked).toEqual([]);
    const unknown = await gatedCall({ ruling: "refuse", reason: "no" }, "bash", { command: "ssh -V" }, "");
    expect(unknown.asked).toEqual([]);
    expect(unknown.answer).toBeUndefined();
  });
});
