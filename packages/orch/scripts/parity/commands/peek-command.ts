import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdPeek } from "../../../src/commands/panes.ts";

const calls: ParityCall[] = [];
const answers = {
  "resolve-lifecycle": { entity: { key: "agent-a", paneId: null, managed: true, name: "worker", tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: { id: "host-a", name: "local", os: "linux" } }, key: "agent-a", view: null, place: { kind: "here", plexer: null, handle: "pane-a" }, holder: null, callerOwns: true },
  "agent-read": { host: null, reading: { kind: "screen", lookup: { kind: "found", handle: "pane-a", text: "screen text" } } },
};
const cases = [
  { args: ["agent-a", "-n", "2"], answers },
  { args: ["agent-a", "-n", "2", "--json"], answers },
  { args: ["agent-a", "-n", "2"], answers: {} },
  { args: [], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdPeek(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdPeek", args: [item.args, index], result });
}
printCalls(calls);
