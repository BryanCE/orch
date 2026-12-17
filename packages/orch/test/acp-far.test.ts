// An agent a linked host's orchd holds in the acp form, driven and read from this host's orchd over
// the real link.
import { afterEach, describe, expect, test } from "bun:test";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { methods } from "@agentclientprotocol/sdk";
import { rpcCall } from "../src/daemon/client/rpc.ts";
import { abortAnywhere } from "../src/daemon/server/handlers/drive.ts";
import { spawnHeadless } from "../src/daemon/server/handlers/lifecycle.ts";
import { dispatch, message } from "../src/daemon/server/handlers/write.ts";
import { endSessionAgents } from "../src/daemon/server/session-agents.ts";
import type { DaemonState } from "../src/daemon/server/state.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { agentView } from "../src/store/agent-view.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { selectAgentStatus } from "../src/store/status-rows.ts";
import type { HostGreeting } from "../src/protocol/shapes/host.ts";
import { stampGovernance } from "../src/daemon/server/governance.ts";
import type { Governance } from "../src/protocol/shapes/caller.ts";
import { acpProgram, chunk, defaultFakeScript, fakeAcpAgent, modelSelector, permission, turn, type FakeAcpScript } from "./helpers/fake-acp-agent.ts";
import { HELD_FAR_CATALOGUE, nearOrchd, type NearOrchd } from "./helpers/held-far.ts";
import { testHost } from "./helpers/host.ts";
import { startFarOrchd, type FarOrchd } from "./helpers/far-orchd.ts";
import { operatorCaller, TERMINAL_CREDENTIAL } from "./helpers/agent.ts";
import { until } from "./helpers/until.ts";
import { TEST_HOST } from "./helpers/host.ts";

const fars: FarOrchd[] = [];
const nears: NearOrchd[] = [];
const previousCodexHome = process.env.CODEX_HOME;


function asOperator<P extends Governance, R>(near: NearOrchd, verb: (state: DaemonState, params: P) => R, params: P): R {
  return verb(near.state, stampGovernance(near.state, { ...params, caller: TERMINAL_CREDENTIAL }));
}

function greeting(id: string): HostGreeting {
  return { host: testHost(id, `machine-${id}`), commit: null, version: "0.1.0" };
}

async function acpThere(id: string, turns: FakeAcpScript["turns"]) {
  const agent = fakeAcpAgent(defaultFakeScript({ turns, configOptions: [modelSelector(["gpt-5.6-luna"])] }));
  const program = acpProgram(agent);
  const far = await startFarOrchd(greeting(id), { models: HELD_FAR_CATALOGUE, pipes: program.pipes });
  fars.push(far);
  process.env.CODEX_HOME = far.orchDir;
  const key = mintAgentId();
  await spawnHeadless(far.state, { project: "/fleet/project",
      readOnly: null, role: "worker", lane: null,
    form: "acp", key, name: "acp-far", spawner: null, adapter: "codex", model: "gpt-5.6-luna", thinking: "medium", prompt: null, cwd: far.orchDir,
  }, TEST_HOST.id);
  const near = await nearOrchd(far, key, {
    name: "acp-far", form: "acp", harness: "codex", model: "gpt-5.6-luna", followEvents: true, serve: true,
  });
  nears.push(near);
  return { far, near, key, agent };
}

afterEach(async () => {
  for (const near of nears.splice(0)) await near.close();
  while (fars.length) await fars.pop()!.close();
  await endSessionAgents();
  closeAllStores();
  if (previousCodexHome === undefined) delete process.env.CODEX_HOME;
  else process.env.CODEX_HOME = previousCodexHome;
});

describe("an acp agent held on a linked host, from here", () => {
  test("dispatch from here runs a turn there, and result here names the host", async () => {
    const { far, near, key } = await acpThere("acp-far-result", [turn({ updates: [chunk("far acp done")] })]);
    const sent = await asOperator(near, dispatch, { target: key, text: "do it" });
    await until("the far agent", () => selectAgentStatus(far.orchDir, key)?.state === "done");

    expect(agentView(far.orchDir, key)?.form).toBe("acp");
    expect(await rpcCall(near.orchDir, "agent-read", { caller: TERMINAL_CREDENTIAL, key, read: { kind: "result" } }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name])).toMatchObject({
      host: "box", reading: { kind: "result", lookup: { kind: "found", payload: "far acp done" } },
    });
    expect(sent).toMatchObject({ accepted: true });
  });

  test("tail and peek here read the far transcript and name the host", async () => {
    const { far, near, key } = await acpThere("acp-far-tail", [turn({ updates: [chunk("far acp done")] })]);
    await asOperator(near, dispatch, { target: key, text: "do it" });
    await until("the far agent", () => selectAgentStatus(far.orchDir, key)?.state === "done");

    for (const read of [{ kind: "tail", lines: 10 }, { kind: "screen", lines: 50 }] as const) {
      const reply = await rpcCall(near.orchDir, "agent-read", { caller: TERMINAL_CREDENTIAL, key, read }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
      expect(reply.host).toBe("box");
      expect(JSON.stringify(reply.reading)).toContain("far acp done");
    }
  });

  test("a permission ask there is a question here, and message 2 from here selects the second option", async () => {
    const { far, near, key, agent } = await acpThere("acp-far-permission", [turn({ permissions: [permission("call-1")], waitForCancel: true, stopReason: "cancelled" })]);
    await asOperator(near, dispatch, { target: key, text: "do it" });
    await until("the far agent", () => selectAgentStatus(far.orchDir, key)?.state === "asking");
    const { questions } = await rpcCall(near.orchDir, "questions", { caller: TERMINAL_CREDENTIAL }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
    expect(questions).toHaveLength(1);
    expect(questions[0]).toMatchObject({ key, question: "Run call-1" });

    operatorCaller(near.orchDir);
    expect(await asOperator(near, message, { target: key, text: "2" })).toMatchObject({ accepted: true, answered: true });
    await until("the far agent", () => agent.permissions.length === 1);
    expect(agent.permissions[0]).toMatchObject({
      toolCallId: "call-1", response: { outcome: { outcome: "selected", optionId: "call-1-always" } },
    });
  });

  test("abort from here cancels the turn there", async () => {
    let started = false;
    const { far, near, key, agent } = await acpThere("acp-far-abort", [turn({
      waitForCancel: true, stopReason: "cancelled", onStarted: () => { started = true; },
    })]);
    await asOperator(near, dispatch, { target: key, text: "do it" });
    await until("the far agent", () => started);
    await asOperator(near, abortAnywhere, { target: key });
    await until("the far agent", () => selectAgentStatus(far.orchDir, key)?.state === "aborted");

    expect(agent.received.map((entry) => entry.method)).toContain(methods.agent.session.cancel);
  });
});
