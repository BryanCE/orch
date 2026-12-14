import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdWait } from "../../../src/commands/lifecycle/index.ts";

const lifecycle = {
  callerOwns: true, holder: null, key: "agent-a",
  entity: {
    key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false,
    backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false,
    space: null, host: { id: "host-local", name: "local", os: "linux" },
  },
  place: { kind: "host", host: "remote" }, view: null,
};
const calls: ParityCall[] = [];
const cases = [
  { args: ["agent-a", "--timeout", "1s"], answers: { "resolve-lifecycle": lifecycle, "agent-wait": { reached: true, state: "done" } } },
  { args: ["agent-a", "--timeout", "1s", "--json"], answers: { "resolve-lifecycle": lifecycle, "agent-wait": { reached: true, state: "done" } } },
  { args: ["agent-a", "--timeout", "1s"], answers: {} },
  { args: ["agent-a", "--status", "invalid"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdWait(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdWait", args: [item.args, index], result });
}
printCalls(calls);
