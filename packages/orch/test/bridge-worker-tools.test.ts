import { PI_IDENTITY } from "../extensions/pi/vocabulary.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { createAgentPresence } from "../src/agent/presence.ts";
import { registerAgentTools } from "../src/agent/tools.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { stubDaemonLink } from "./helpers/daemon-client.ts";
import { testServices } from "./helpers/services.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { HarnessApi } from "../src/types/agent.ts";

const roots: OrchDir[] = [];

afterEach(() => {
  for (const root of roots.splice(0)) removeTempDir(root);
});

/** The names of the tools a bridge registers for a session launched as a worker or a lead. */
function toolNames(worker: boolean, workerPeerTools: boolean): string[] {
  const root = tempOrchDir("orch-bridge-worker-tools-");
  roots.push(root);
  const names: string[] = [];
  const harness: HarnessApi = {
    on: () => undefined,
    registerTool: (tool) => { names.push(tool.name); },
    registerCommand: () => undefined,
    sendUserMessage: () => undefined,
    setModel: () => Promise.resolve(true),
    getThinkingLevel: () => undefined,
    setThinkingLevel: () => undefined,
    events: { on: () => undefined },
  };
  const daemon = stubDaemonLink();
  const presence = createAgentPresence({ now: Date.now, harness, identity: PI_IDENTITY, extensionHash: "test", daemon });
  const settings = testServices({ orchDir: root, settings: { fleet: { worker_peer_tools: workerPeerTools } } }).settings;
  registerAgentTools(harness, { now: Date.now, presence, daemon, identity: PI_IDENTITY, notify: () => undefined, refreshLabels: () => Promise.resolve(), readOnly: null, worker }, settings);
  presence.stopPresence();
  return names;
}

const LEAD_TOOLS = ["orch_ask", "orch_agents", "orch_read"];

function missingLeadTools(names: string[]): string[] {
  return LEAD_TOOLS.filter((tool) => !names.includes(tool));
}

describe("bridge tools by role", () => {
  test("a lead gets the peer tools", () => {
    expect(missingLeadTools(toolNames(false, false))).toEqual([]);
  });

  test("a worker gets orch_ask and no peer tool", () => {
    const names = toolNames(true, false);
    expect(names).toContain("orch_ask");
    for (const peer of ["orch_agents", "orch_send", "orch_read"]) expect(names).not.toContain(peer);
  });

  test("a worker gets the peer tools when the settings give them to workers", () => {
    expect(missingLeadTools(toolNames(true, true))).toEqual([]);
  });
});
