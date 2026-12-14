import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdClose } from "../../../src/commands/lifecycle/close.ts";

const calls: ParityCall[] = [];
const target = { key: "agent-a", name: "Agent A", handle: null, backendId: null, placeKnown: false, host: { id: "host-local", name: "local", os: "linux" }, recorded: null };
const cases = [
  { args: ["agent-a"], answers: { "close-targets": { refusal: null, targets: [target] }, "agent-closed": { outcome: "signalled" } } },
  { args: ["agent-a", "--json"], answers: { "close-targets": { refusal: null, targets: [target] }, "agent-closed": { outcome: "signalled" } } },
  { args: ["agent-a"], answers: {} },
  { args: [], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdClose(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdClose", args: [item.args, index], result });
}
printCalls(calls);
