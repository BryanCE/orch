import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdQueue } from "../../../src/commands/queue.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["list"], answers: { "queue-list": { tasks: [] } } },
  { args: ["list", "--json"], answers: { "queue-list": { tasks: [] } } },
  { args: ["list"], answers: {} },
  { args: ["list", "extra"], answers: { "queue-list": { tasks: [] } } },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdQueue(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdQueue", args: [item.args, index], result });
}
printCalls(calls);
