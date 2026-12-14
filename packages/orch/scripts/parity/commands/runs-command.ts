import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdRuns } from "../../../src/commands/runs.ts";

const calls: ParityCall[] = [];
const runs = [{ dispatchId: "dispatch-a", agentKey: "agent-a", model: "model-a", task: "task-a", state: "done", startedAt: 0, finishedAt: 3000, tokensIn: 10, tokensOut: 5, cost: 0.5 }];
const cases = [
  { args: [], answers: { runs: { runs } } },
  { args: ["--json"], answers: { runs: { runs } } },
  { args: [], answers: {} },
  { args: ["agent-a", "agent-b"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdRuns(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdRuns", args: [item.args, index], result });
}
printCalls(calls);
