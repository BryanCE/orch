import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdQuestions } from "../../../src/commands/results.ts";

const calls: ParityCall[] = [];
const self = { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null };
const cases = [
  { args: [], answers: { self, questions: { questions: [] } } },
  { args: ["--json"], answers: { self, questions: { questions: [] } } },
  { args: [], answers: {} },
  { args: ["--unknown"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdQuestions(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdQuestions", args: [item.args, index], result });
}
printCalls(calls);
