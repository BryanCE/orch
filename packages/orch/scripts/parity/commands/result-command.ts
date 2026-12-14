import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdResult } from "../../../src/commands/results.ts";

const calls: ParityCall[] = [];
const answers = {
  self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null },
  "resolve-target": {
    entity: {
      key: "agent-a", paneId: null, managed: true, name: "worker", tabLabel: null,
      agent: null, focused: false, backendStatus: null, backend: null, presence: null,
      sessionPath: null, presenceOnly: false, ended: false, space: null,
      host: { id: "host-a", name: "local", os: "linux" },
    },
    view: null, holder: null, callerOwns: true,
  },
  "agent-read": {
    host: null,
    reading: { kind: "result", lookup: { kind: "found", source: "dispatch", payload: "finished" } },
  },
} as const;
const cases = [
  { args: ["worker"], answers },
  { args: ["worker", "--json"], answers },
  { args: ["worker"], answers: {} },
  { args: [], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdResult(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdResult", args: [item.args, index], result });
}
printCalls(calls);
