import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdLock } from "../../../src/commands/lock.ts";

const cases = [
  { args: ["unexpected"] },
  { args: ["--"] },
  { args: ["--", "echo", "ready"] },
] as const;
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const run = await againstFake({}, async (services) => cmdLock(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdLock", args: [item.args, index], result });
}
printCalls(calls);
