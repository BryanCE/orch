import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdRename } from "../../../src/commands/lifecycle/rename.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["agent-a", "new-name"], answers: { self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null }, "resolve-lifecycle": { entity: { key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: null }, key: "agent-a", view: null, place: { kind: "here", plexer: null, handle: "pane-a" }, holder: null, callerOwns: true }, rename: { id: "agent-a", name: "new-name", chrome: "renamed", chromeError: null } } },
  { args: ["agent-a", "new-name", "--json"], answers: { self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null }, "resolve-lifecycle": { entity: { key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: null }, key: "agent-a", view: null, place: { kind: "here", plexer: null, handle: "pane-a" }, holder: null, callerOwns: true }, rename: { id: "agent-a", name: "new-name", chrome: "renamed", chromeError: null } } },
  { args: ["agent-a", "new-name"], answers: {} },
  { args: ["agent-a"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdRename(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdRename", args: [item.args, index], result });
}
printCalls(calls);
