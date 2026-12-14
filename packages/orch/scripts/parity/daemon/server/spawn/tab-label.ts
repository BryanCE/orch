import { call, printCalls } from "../../../calls.ts";
import { getBackend } from "../../../../../src/backends/registry.ts";
import { hostIdFrom } from "../../../../../src/host.ts";
import { TAB_LABEL_ATTEMPTS, freeTabLabel, liveTabLabels, rollTabLabel } from "../../../../../src/daemon/server/spawn/tab-label.ts";
import { TAB_FIRST_WORDS, TAB_SECOND_WORDS } from "../../../../../src/daemon/server/spawn/tab-words.ts";
import type { BackendTarget } from "../../../../../src/types/backend.ts";
import type { AgentView, PresenceEntry } from "../../../../../src/protocol/shapes/fleet.ts";
const sequence = (values: number[]) => { let i = 0; return () => values[i++] ?? 0; };
const roll = (values: number[]) => rollTabLabel(sequence(values));
const free = (taken: string[], values: number[]) => freeTabLabel(new Set(taken), sequence(values));
const view = (id: string, plexer: string | null, handle: string | null): AgentView => ({
  id, name: id, label: null, harnessId: "pi", createdAt: 0, kind: "agent",
  spawnedBy: null, spawnedByName: null, rootAgentId: id, heldBy: null,
  environment: { plexer, handle, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: { id: hostIdFrom("local"), name: "local", os: "linux" }, cwd: "/tmp" },
  tuning: { model: null, thinking: null }, form: null, endedAt: null,
});
const presence = (key: string, liveness: PresenceEntry["liveness"]): PresenceEntry => ({ key, status: null, result: null, liveness });
const live = (views: AgentView[], presences: [string, PresenceEntry][], inventory: BackendTarget[]) => {
  const registered = getBackend("tmux");
  if (registered === undefined) throw new Error("missing tmux backend");
  const backend = { ...registered, placementInventory: { current: () => null, list: () => inventory, coordinateOf: () => null } };
  return liveTabLabels(backend, new Map(views.map((entry) => [entry.id, entry])), new Map(presences));
};
printCalls([
  call("tabWords", () => ({ first: TAB_FIRST_WORDS, second: TAB_SECOND_WORDS })),
  call("TAB_LABEL_ATTEMPTS", () => TAB_LABEL_ATTEMPTS),
  call("RollTabLabel", roll, [0, 0, 0]),
  call("RollTabLabel", roll, [0.999, 0.999, 0.999]),
  call("FreeTabLabel", free, [], [0, 0, 0]),
  call("FreeTabLabel", free, ["elk-glacier-01"], [0, 0, 0, 0.02, 0, 0]),
  call("FreeTabLabel", free, Array.from({length: 100}, (_, i) => `elk-glacier-${String(i + 1).padStart(2, "0")}`), [0, 0, 0]),
  call("LiveTabLabels", live, [view("alive", "tmux", "%1"), view("dead", "tmux", "%2"), view("other", "screen", "%3")], [["alive", presence("alive", "alive")], ["dead", presence("dead", "dead")]], [{ handle: "%1", groupLabel: "tab-a", workspace: null, group: null, name: null, agent: null, focused: false, status: null, sessionPath: null }, { handle: "%2", groupLabel: "tab-dead", workspace: null, group: null, name: null, agent: null, focused: false, status: null, sessionPath: null }, { handle: "%3", groupLabel: "tab-other", workspace: null, group: null, name: null, agent: null, focused: false, status: null, sessionPath: null }, { handle: "%1", groupLabel: null, workspace: null, group: null, name: null, agent: null, focused: false, status: null, sessionPath: null }]),
]);
