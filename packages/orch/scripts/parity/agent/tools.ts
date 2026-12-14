#!/usr/bin/env bun
/** Records this agent's own tool registrations against a fake harness. */
import { PI_IDENTITY } from "../../../extensions/pi/vocabulary.ts";
import { createAgentPresence } from "../../../src/agent/presence.ts";
import { registerAgentTools } from "../../../src/agent/tools.ts";
import { inMemorySettingsManager } from "../../../src/settings/manager.ts";
import { settingsPath } from "../../../src/settings/schema.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { stubDaemonLink } from "../../../test/helpers/daemon-client.ts";
import type { HarnessApi, HarnessTool } from "../../../src/types/agent.ts";
import { call, printCalls } from "../calls.ts";

function registeredTools(): { name: string; description: string; parameters: unknown }[] {
  const tools: HarnessTool[] = [];
  const harness: HarnessApi = {
    on: () => undefined,
    registerTool: (tool) => { tools.push(tool); },
    registerCommand: () => undefined,
    sendUserMessage: () => undefined,
    setModel: () => Promise.resolve(true),
    getThinkingLevel: () => undefined,
    setThinkingLevel: () => undefined,
    events: { on: () => undefined },
  };
  const daemon = stubDaemonLink();
  const presence = createAgentPresence({ harness, identity: PI_IDENTITY, extensionHash: "fixed", daemon });
  const settings = inMemorySettingsManager('{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"},"fleet":{"worker_peer_tools":false}}', settingsPath(orchDirAt("/work/project")));
  registerAgentTools(harness, {
    presence,
    daemon,
    identity: PI_IDENTITY,
    notify: () => undefined,
    refreshLabels: () => Promise.resolve(),
    readOnly: null,
    worker: true,
  }, settings);
  return tools.map((tool) => ({ name: tool.name, description: tool.description, parameters: tool.parameters }));
}

printCalls([call("registerAgentTools", registeredTools)]);
