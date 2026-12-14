import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdDaemon } from "../../../src/commands/daemon.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["status", "unexpected"], answers: {} },
  { args: ["status", "--unknown"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdDaemon(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdDaemon", args: [item.args, index], result });
}
printCalls(calls);
