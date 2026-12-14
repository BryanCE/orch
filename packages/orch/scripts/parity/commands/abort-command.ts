import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdAbort } from "../../../src/commands/lifecycle/close.ts";

const calls: ParityCall[] = [];
const resolution = {
  entity: {
    key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null,
    agent: null, focused: false, backendStatus: null, backend: null, presence: null,
    sessionPath: null, presenceOnly: false, ended: false, space: null,
    host: { id: "host-local", name: "local", os: "linux" },
  },
  key: "agent-a", view: null, place: { kind: "here", plexer: null, handle: "handle-a" },
  holder: null, callerOwns: false,
};
const cases = [
  { args: ["agent-a"], answers: { "resolve-lifecycle": resolution, abort: { outcome: "aborted" } } },
  { args: ["agent-a", "--json"], answers: { "resolve-lifecycle": resolution, abort: { outcome: "aborted" } } },
  { args: ["agent-a"], answers: {} },
  { args: [], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdAbort(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdAbort", args: [item.args, index], result });
}
printCalls(calls);
