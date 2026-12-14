import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdDetach } from "../../../src/commands/lease.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["agent-a"], answers: { self: { id: "operator-a", kind: "operator", space: null, view: null, depth: 0, stored: null }, detach: { id: "agent-a", name: "Agent A", released: true } } },
  { args: ["agent-a", "--json"], answers: { self: { id: "operator-a", kind: "operator", space: null, view: null, depth: 0, stored: null }, detach: { id: "agent-a", name: "Agent A", released: false } } },
  { args: ["agent-a"], answers: {} },
  { args: [], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdDetach(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdDetach", args: [item.args, index], result });
}
printCalls(calls);
