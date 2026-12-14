import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdWhoami } from "../../../src/commands/whoami.ts";

const empty = { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null };
const row = {
  id: "agent-a", kind: "agent", depth: 1, space: null,
  stored: { process: null, sessionToken: null, claimedAt: null },
  view: {
    id: "agent-a", name: "agent-a", label: null, harnessId: "pi", createdAt: 1, kind: "agent",
    spawnedBy: null, spawnedByName: null, rootAgentId: "agent-a", heldBy: null,
    environment: { plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null,
      host: { id: "host-local", name: "local", os: "linux" }, cwd: "/" },
    tuning: { model: null, thinking: null }, form: null, endedAt: null,
  },
};
const calls: ParityCall[] = [];
for (const self of [row, empty, null]) {
  const run = await againstFake(self === null ? {} : { self }, async (services) => {
    await cmdWhoami(services, ["--json"]);
  });
  // Recorded as the value the text holds: the order of an object's keys is not part of the answer.
  const shown: unknown = run.error === null ? JSON.parse(run.output.replace(/"pid":\s*\d+/g, '"pid":0')) : { error: run.error };
  calls.push({ fn: "cmdWhoami", args: [self], result: shown });
}
printCalls(calls);
