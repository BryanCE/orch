import { call, printCalls } from "../calls.ts";
import { computeFleetCapacity, fleetCapacity, formatCapacityLine, liveSpawnCounts, packsUsed, scopeCapacity } from "../../../src/policy/capacity.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
import type { AgentView, PresenceEntry } from "../../../src/protocol/shapes/fleet.ts";
import type { HostIdentity } from "../../../src/protocol/shapes/host.ts";

const view = (id: string, rootAgentId: string, spawnedBy: string | null, space: string | null, hostId: string): AgentView => ({
  id, name: id, label: null, harnessId: "pi", createdAt: 0, kind: "agent", spawnedBy, spawnedByName: null,
  rootAgentId, heldBy: null,
  environment: { plexer: null, handle: null, space, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: { id: hostIdFrom(hostId), name: hostId, os: "linux" }, cwd: "/tmp" },
  tuning: { model: null, thinking: null }, form: null, endedAt: null,
});
const views = new Map([
  ["root", view("root", "root", null, "one", "local")],
  ["child", view("child", "root", "root", null, "remote")],
  ["solo", view("solo", "solo", null, "two", "local")],
  ["dead", view("dead", "dead", null, "one", "local")],
]);
const entry = (id: string, liveness: PresenceEntry["liveness"]): PresenceEntry => ({ key: id, status: null, result: null, liveness });
const presence = new Map<string, PresenceEntry>([
  ["root", entry("root", "alive")], ["child", entry("child", "alive")], ["solo", entry("solo", "alive")],
  ["dead", entry("dead", "dead")],
]);
const settings: Pick<OrchSettings, "fleet" | "spaces"> = {
  fleet: { ...SETTINGS_DEFAULTS.fleet, max_agents_per_space: { one: 4 }, max_agents_total: 8 },
  spaces: { one: "First space", two: "Second space" },
};
const host: HostIdentity = { id: hostIdFrom("local"), name: "Local host", os: "linux" };
const held = fleetCapacity(views, presence, settings, host);
const calls = [
  call("packsUsed", packsUsed, held),
  call("liveSpawnCounts", liveSpawnCounts, views, presence),
  call("fleetCapacity", fleetCapacity, views, presence, settings, host),
  call("scopeCapacity", scopeCapacity, held, {}),
  call("scopeCapacity", scopeCapacity, held, { packRootId: "root" }),
  call("scopeCapacity", scopeCapacity, held, { packSpace: "one" }),
  call("scopeCapacity", scopeCapacity, held, { packSpace: null }),
  call("computeFleetCapacity", computeFleetCapacity, views, presence, settings, host, { packSpace: "one" }),
  call("formatCapacityLine", formatCapacityLine, held, "root"),
  call("formatCapacityLine", formatCapacityLine, held, undefined),
];
printCalls(calls);
