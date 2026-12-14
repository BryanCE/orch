import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdHost } from "../../../src/commands/host.ts";

const calls: ParityCall[] = [];
const cases = [
  ["--bogus"],
  ["key"],
  ["serve"],
] as const;
for (const [index, args] of cases.entries()) {
  const run = await againstFake({}, async (services) => cmdHost(services, [...args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdHost", args: [args, index], result });
}
printCalls(calls);
