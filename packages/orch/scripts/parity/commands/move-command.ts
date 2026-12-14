import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdMove } from "../../../src/commands/panes.ts";

const calls: ParityCall[] = [];
const resolution = {
  entity: {
    key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null,
    agent: null, focused: false, backendStatus: null, backend: null, presence: null,
    sessionPath: null, presenceOnly: false, ended: false, space: null, host: null,
  },
  key: "agent-a", view: null, place: { kind: "here", plexer: null, handle: "handle-a" },
  holder: null, callerOwns: true,
};
const answers = {
  self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null },
  "resolve-lifecycle": resolution,
  "agent-pane": { kind: "done", handle: "handle-a", group: "tab-a" },
};
const cases = [
  { args: ["agent-a", "--tab", "tab-a"], answers },
  { args: ["agent-a", "--tab", "tab-a", "--json"], answers },
  { args: ["agent-a", "--tab", "tab-a"], answers: {} },
  { args: ["agent-a"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdMove(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdMove", args: [item.args, index], result });
}
printCalls(calls);
