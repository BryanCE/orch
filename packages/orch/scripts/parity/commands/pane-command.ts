import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdPane } from "../../../src/commands/panes.ts";

const calls: ParityCall[] = [];
const answers = {
  self: { id: "operator", kind: "operator", space: null, view: null, depth: 0, stored: null },
  fleet: { views: [], presence: [], entities: [] },
};
const cases = [
  { args: ["list"], answers },
  { args: ["list", "--json"], answers },
  { args: ["list"], answers: {} },
  { args: ["list", "extra"], answers },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdPane(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdPane", args: [item.args, index], result });
}
printCalls(calls);
