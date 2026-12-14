import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdReap } from "../../../src/commands/lease.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["--dead"], answers: { self: { id: "operator", kind: "operator", space: null, view: null, depth: 0, stored: null }, reap: { reaped: [{ id: "agent-a", name: "alpha" }] } } },
  { args: ["--dead", "--json"], answers: { self: { id: "operator", kind: "operator", space: null, view: null, depth: 0, stored: null }, reap: { reaped: [{ id: "agent-a", name: "alpha" }] } } },
  { args: ["--dead"], answers: {} },
  { args: ["--dead", "extra"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdReap(services, [...item.args]));
  calls.push({ fn: "cmdReap", args: [item.args, index], result: { output: run.output, error: run.error, sent: run.sent } });
}
printCalls(calls);
