import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdDoctor } from "../../../src/commands/doctor.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["--unknown"], answers: {} },
  { args: ["unexpected"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdDoctor(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdDoctor", args: [item.args, index], result });
}
printCalls(calls);
