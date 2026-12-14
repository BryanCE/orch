import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdLogs } from "../../../src/commands/logs.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["--unknown"], answers: {} },
  { args: ["extra"], answers: {} },
  { args: ["--level", "invalid"], answers: {} },
  { args: ["--since", "invalid"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdLogs(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdLogs", args: [item.args, index], result });
}
printCalls(calls);
