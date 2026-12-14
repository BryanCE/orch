import { call, printCalls } from "../calls.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { addressOf, indexPresenceById, viewForKey } from "../../../src/shared/lookup.ts";
import type { AgentView, PresenceEntry } from "../../../src/protocol/shapes/fleet.ts";

function view(id: string, name: string): AgentView {
  return {
    id,
    name,
    label: null,
    harnessId: "pi",
    createdAt: 1,
    kind: "agent",
    spawnedBy: null,
    spawnedByName: null,
    rootAgentId: id,
    heldBy: null,
    environment: {
      plexer: null,
      handle: null,
      space: null,
      worktree: null,
      branch: null,
      worktreeBase: null,
      worktreeProvider: null,
      host: { id: hostIdFrom("host-a"), name: "Host A", os: "linux" },
      cwd: "/repo",
    },
    tuning: { model: null, thinking: null },
    form: null,
    endedAt: null,
  };
}

function presence(key: string): PresenceEntry {
  return { key, status: null, result: null, liveness: "unknown" };
}

const agentA = view("agent-a", "alpha");
const agentB = view("模型-id", "模型");
const calls = [
  call("viewForKey", viewForKey, new Map([["pane-a", agentA]]), "pane-a"),
  call("viewForKey", viewForKey, new Map([["pane-a", agentA]]), "missing"),
  call("viewForKey", viewForKey, new Map([["模型-pane", agentB]]), "模型-pane"),
  call("viewForKey", viewForKey, new Map<string, AgentView>(), ""),
  call("addressOf", addressOf, agentA, new Map([["agent-a", presence("host/pane-a")]])),
  call("addressOf", addressOf, agentA, new Map<string, PresenceEntry>()),
  call("addressOf", addressOf, agentB, new Map([["模型-id", presence("host/模型")]])),
  call("addressOf", addressOf, view("", "empty"), new Map([["", presence("")]])),
  call("indexPresenceById", indexPresenceById, [presence("pane-a")]),
  call("indexPresenceById", indexPresenceById, []),
  call("indexPresenceById", indexPresenceById, [presence("first"), presence("second"), presence("first")]),
  call("indexPresenceById", indexPresenceById, [presence("模型-pane")]),
];

printCalls(calls);
