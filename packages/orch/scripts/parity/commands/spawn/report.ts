import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { reportHeadlessSpawn, type Spawned } from "../../../../src/commands/spawn/report.ts";

const agent: Spawned["agents"][number] = { key: "agent-a", handle: "agent-a", name: "worker", cwd: "/work/project", branch: null, harness: "pi", model: "m", thinking: "off" };
const fleet = (host: string | null): Spawned => ({
  outcome: "spawned",
  backend: "headless",
  headless: true,
  host,
  tab: null,
  requested: 1,
  agents: [agent],
  panes: [],
  harnesses: [{ id: "pi", startup: null, takesModel: false }],
  notes: [],
});
const cases = [
  { json: true, host: null },
  { json: false, host: null },
  { json: true, host: "host-a" },
  { json: false, host: "host-a" },
];
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const spawned = fleet(item.host);
  const run = await againstFake({}, async (services) => reportHeadlessSpawn(services, { json: item.json }, spawned));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "reportHeadlessSpawn", args: [{ json: item.json }, spawned, index], result });
}
printCalls(calls);
