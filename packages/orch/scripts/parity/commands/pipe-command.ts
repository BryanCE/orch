import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdPipe } from "../../../src/commands/control.ts";

const calls: ParityCall[] = [];
const entity = {
  key: "agent-a",
  paneId: null,
  managed: true,
  name: "worker",
  tabLabel: null,
  agent: null,
  focused: false,
  backendStatus: null,
  backend: null,
  presence: null,
  sessionPath: null,
  presenceOnly: false,
  ended: false,
  space: null,
  host: { id: "host-a", name: "local", os: "linux" },
};
const answers = {
  self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null },
  "resolve-target": { entity, view: null, holder: null, callerOwns: true },
  "agent-read": {
    host: null,
    reading: { kind: "result", lookup: { kind: "found", source: "dispatch", payload: "finished" } },
  },
  message: { accepted: true, id: "delivery-a", ack: "queued", answered: false },
};
const cases = [
  { args: ["source", "destination", "summarize"], answers },
  { args: ["source", "destination", "summarize", "--json"], answers },
  { args: ["source", "destination"], answers: {} },
  { args: [], answers: { self: answers.self } },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdPipe(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdPipe", args: [item.args, index], result });
}
printCalls(calls);
