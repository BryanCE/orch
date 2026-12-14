import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { cmdStatusVerb } from "../../../../src/commands/status/verb.ts";

const cases = [
  { args: ["--json"] },
  { args: [] },
  { args: ["unexpected"] },
  { args: ["--agent="] },
] as const;
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const run = await againstFake({}, async (services) => cmdStatusVerb(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdStatusVerb", args: [item.args, index], result });
}
printCalls(calls);
