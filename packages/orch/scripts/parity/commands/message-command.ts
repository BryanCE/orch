import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdMessage } from "../../../src/commands/control.ts";

const calls: ParityCall[] = [];
const answers = {
  self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null },
  "resolve-target": {
    entity: { key: "agent-a", paneId: null, managed: true, name: null, tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: true, ended: false, space: null, host: { id: "host-a", name: "host", os: "linux" } },
    view: null,
    holder: null,
    callerOwns: false,
  },
  message: { accepted: true, id: "delivery-a", ack: "queued", answered: false },
};
const cases = [
  { args: ["agent-a", "hello"], answers },
  { args: ["agent-a", "hello", "--json"], answers },
  { args: ["agent-a", "hello"], answers: {} },
  { args: ["agent-a"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdMessage(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdMessage", args: [item.args, index], result });
}
printCalls(calls);
