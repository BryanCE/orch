// parity: live
import { call, printCalls } from "../../calls.ts";
import { fleetNames } from "../../../../src/daemon/server/fleet-rows.ts";
import { statusRowFixture } from "../../../../test/helpers/status-row.ts";
import { agentViewFixture } from "../../../../test/helpers/views.ts";
import type { AgentView } from "../../../../src/protocol/shapes/fleet.ts";

const row = statusRowFixture({
  key: "a", agentId: "a", name: "a", managed: true, owned: true, model: "", state: "working", stateFallback: false, exited: false, alive: true,
  lease: { holderId: "holder", holderAlive: true }, leaseKnown: true, spawnedBy: "spawner", spaceId: "space", rootAgentId: "root",
});
const views = new Map([
  ["spawner", agentViewFixture("spawner", { name: "Spawner" })],
  ["root", agentViewFixture("root", { name: "Root" })],
  ["holder", agentViewFixture("holder", { name: "Holder" })],
]);
printCalls([
  call("fleetNames", fleetNames, [], new Map<string, AgentView>(), {}),
  call("fleetNames", fleetNames, [row], views, { space: "Espacio" }),
  call("fleetNames", fleetNames, [row, row], new Map([["spawner", agentViewFixture("spawner", { name: "模型" })]]), { space: "主空间" }),
]);
