import { call, printCalls } from "../calls.ts";
import { assertNameFree, assertValidAgentName } from "../../../src/policy/name.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { AgentView, PresenceEntry } from "../../../src/protocol/shapes/fleet.ts";

const view = (id: string, name: string, space: string | null): AgentView => ({
  id, name, label: null, harnessId: "pi", createdAt: 0, kind: "agent", spawnedBy: null, spawnedByName: null,
  rootAgentId: id, heldBy: null,
  environment: { plexer: null, handle: null, space, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: { id: hostIdFrom("local"), name: "local", os: "linux" }, cwd: "/tmp" },
  tuning: { model: null, thinking: null }, form: null, endedAt: null,
});
const presence = (liveness: PresenceEntry["liveness"]): PresenceEntry => ({ key: "a", status: null, result: null, liveness });
const views = new Map([["a", view("a", "taken", "one")], ["b", view("b", "free", null)]]);
const entries = new Map([["a", presence("alive")], ["b", presence("dead")]]);
const calls = [
  ...["a", "a1", "a_b-2", "", "A", "1a", "a".repeat(33), "é"].map((name) => call("assertValidAgentName", assertValidAgentName, name)),
  call("assertNameFree", assertNameFree, views, entries, "new", "one"),
  call("assertNameFree", assertNameFree, views, entries, "taken", "other"),
  call("assertNameFree", assertNameFree, views, entries, "taken", "one"),
  call("assertNameFree", assertNameFree, views, entries, "bad name", null),
];
printCalls(calls);
