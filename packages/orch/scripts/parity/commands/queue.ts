import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { scopeFromFlags } from "../../../src/commands/queue.ts";
import type { QueueScopeFlags } from "../../../src/types/command.ts";

const flags: QueueScopeFlags[] = [{}, { space: "space-a" }, { agent: "agent-a" }, { pack: "member-a" }, { agent: "agent-a", pack: "root-a" }];
const calls: ParityCall[] = [];
for (const item of flags) {
  const run = await againstFake({
    "resolve-target": {
      callerOwns: true, holder: null,
      entity: { key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: { id: "host-local", name: "local", os: "linux" } },
      view: { id: "agent-a", name: "agent-a", label: null, harnessId: "pi", createdAt: 1, kind: "agent", spawnedBy: null, spawnedByName: null, rootAgentId: "root-a", heldBy: null, environment: { plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: { id: "host-local", name: "local", os: "linux" }, cwd: "/" }, tuning: { model: null, thinking: null }, form: null, endedAt: null },
    },
  }, async (services) => scopeFromFlags(services, item));
  calls.push({ fn: "scopeFromFlags", args: [item], result: run.error === null ? run.value : { error: run.error } });
}
printCalls(calls);
