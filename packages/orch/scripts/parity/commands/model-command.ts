import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdModel } from "../../../src/commands/control.ts";

const calls: ParityCall[] = [];
const entity = {
  key: "agent-a",
  paneId: "pane-a",
  managed: true,
  name: "worker",
  tabLabel: null,
  agent: null,
  focused: false,
  backendStatus: null,
  backend: null,
  presence: null,
  sessionPath: null,
  presenceOnly: false,
  ended: false,
  space: null,
  host: { id: "host-local", name: "local", os: "linux" },
};
const view = {
  id: "agent-a",
  name: "worker",
  label: null,
  harnessId: "pi",
  createdAt: 1,
  kind: "agent",
  spawnedBy: null,
  spawnedByName: null,
  rootAgentId: "agent-a",
  heldBy: null,
  environment: { plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: { id: "host-local", name: "local", os: "linux" }, cwd: "/" },
  tuning: { model: null, thinking: null },
  form: null,
  endedAt: null,
};
const answers = {
  self: { id: "operator", kind: "operator", space: null, view: null, depth: 0, stored: null },
  "resolve-target": { entity, view, holder: null, callerOwns: true },
  "admit-model": { model: "model-a", takesModel: false },
  "agent-status": { status: null },
  "set-model": { ok: true, applied: "model-a" },
};
const cases = [
  { args: ["agent-a", "model-a"], answers },
  { args: ["agent-a", "model-a", "--json"], answers },
  { args: ["agent-a", "model-a"], answers: {} },
  { args: [], answers: { self: answers.self } },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdModel(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdModel", args: [item.args, index], result });
}
printCalls(calls);
