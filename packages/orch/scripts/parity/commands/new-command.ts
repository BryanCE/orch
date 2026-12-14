import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdNew } from "../../../src/commands/lifecycle/reset.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["--harness", "pi", "--model", "model-a", "agent-a"], answers: { self: { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null }, "resolve-lifecycle": { callerOwns: true, holder: null, key: "agent-a", entity: { key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: { id: "host-local", name: "local", os: "linux" } }, place: { kind: "here", handle: "%1", plexer: "tmux" }, view: null }, "admit-model": { model: "model-a", takesModel: false }, "clear-session": { ok: true } } },
  { args: ["--harness", "pi", "--model", "model-a", "agent-a", "--json"], answers: { self: { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null }, "resolve-lifecycle": { callerOwns: true, holder: null, key: "agent-a", entity: { key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: { id: "host-local", name: "local", os: "linux" } }, place: { kind: "here", handle: "%1", plexer: "tmux" }, view: null }, "admit-model": { model: "model-a", takesModel: false }, "clear-session": { ok: true } } },
  { args: ["--harness", "pi", "--model", "model-a", "agent-a"], answers: {} },
  { args: [], answers: { self: { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null } } },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdNew(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdNew", args: [item.args, index], result });
}
printCalls(calls);
