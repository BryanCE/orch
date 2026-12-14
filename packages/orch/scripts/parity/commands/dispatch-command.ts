import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdDispatch } from "../../../src/commands/control.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["worker", "do work", "--raw", "--keep-context"], answers: { self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null }, "resolve-target": { entity: { key: "agent-a", paneId: null, managed: true, name: "worker", tabLabel: null, agent: "pi", focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: { id: "host-a", name: "local", os: "linux" } }, view: null, holder: null, callerOwns: true }, "admit-model": { model: "pi/default", takesModel: false }, dispatch: { accepted: true, id: "delivery-a", ack: "queued", answered: false } } },
  { args: ["worker", "do work", "--raw", "--keep-context", "--json"], answers: { self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null }, "resolve-target": { entity: { key: "agent-a", paneId: null, managed: true, name: "worker", tabLabel: null, agent: "pi", focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: { id: "host-a", name: "local", os: "linux" } }, view: null, holder: null, callerOwns: true }, "admit-model": { model: "pi/default", takesModel: false }, dispatch: { accepted: true, id: "delivery-a", ack: "queued", answered: false } } },
  { args: ["worker", "do work", "--raw", "--keep-context"], answers: {} },
  { args: [], answers: { self: { id: null, kind: "operator", space: null, view: null, depth: 0, stored: null } } },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdDispatch(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdDispatch", args: [item.args, index], result });
}
printCalls(calls);
