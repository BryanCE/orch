import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { readFleet } from "../../../src/commands/fleet.ts";

const row = {
  id: "agent-a", name: "agent-a", label: null, harnessId: "pi", createdAt: 1, kind: "agent",
  spawnedBy: null, spawnedByName: null, rootAgentId: "agent-a", heldBy: null,
  environment: { plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null,
    host: { id: "host-local", name: "local", os: "linux" }, cwd: "/" },
  tuning: { model: null, thinking: null }, form: null, endedAt: null,
};
const calls: ParityCall[] = [];
for (const scenario of ["rows", "empty", "refuse"] as const) {
  const answer = scenario === "rows" ? { entities: [], presence: [], views: [row] }
    : scenario === "empty" ? { entities: [], presence: [], views: [] } : null;
  const run = await againstFake(answer === null ? {} : { fleet: answer }, async (services) => readFleet(services, scenario === "empty"));
  calls.push({ fn: "readFleet", args: [scenario], result: run.error === null ? run.value : { error: run.error } });
}
printCalls(calls);
