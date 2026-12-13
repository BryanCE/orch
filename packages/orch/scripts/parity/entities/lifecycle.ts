import { call, printCalls } from "../calls.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { AgentView, PresenceEntry } from "../../../src/protocol/shapes/fleet.ts";
import { agentTargetMatches, resolveAgentView } from "../../../src/entities/lifecycle.ts";

function view(id: string, name: string): AgentView {
  return {
    id, name, label: null, harnessId: "pi", createdAt: 1, kind: "agent", spawnedBy: null,
    spawnedByName: null, rootAgentId: id, heldBy: null,
    environment: {
      plexer: "tmux", handle: `pane-${id}`, space: null, worktree: null, branch: null,
      worktreeBase: null, worktreeProvider: null,
      host: { id: hostIdFrom("host-local"), name: "local", os: "linux" }, cwd: "/tmp",
    },
    tuning: { model: null, thinking: null }, form: "tui", endedAt: null,
  };
}

function presence(key: string, liveness: "alive" | "dead"): PresenceEntry {
  return { key, liveness, result: null, status: null };
}

const alpha = view("agent-alpha", "alpha");
const beta = view("agent-beta", "beta");
const panes = new Map([[alpha.id, { plexer: "tmux", handle: "pane-alpha" }]]);
const cases = [
  call("agentTargetMatches", agentTargetMatches, alpha, panes, alpha.id),
  call("agentTargetMatches", agentTargetMatches, alpha, panes, "pane-alpha"),
  call("agentTargetMatches", agentTargetMatches, alpha, panes, "not-a-match"),
  call("resolveAgentView", resolveAgentView, [alpha], panes, new Map([[alpha.id, presence(alpha.id, "alive")]]), "alpha"),
  call("resolveAgentView", resolveAgentView, [alpha], panes, new Map([[alpha.id, presence(alpha.id, "dead")]]), alpha.id),
  call("resolveAgentView", resolveAgentView, [alpha, beta], panes, new Map(), "agent-beta"),
  call("resolveAgentView", resolveAgentView, [alpha, view("agent-beta", "alpha")], panes, new Map(), "alpha"),
];
printCalls(cases);
