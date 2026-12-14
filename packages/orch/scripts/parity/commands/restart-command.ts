import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdRestart } from "../../../src/commands/lifecycle/reload.ts";

const daemonStatus = {
  pid: 1, startedAt: "2020-01-01T00:00:00.000Z", uptimeSec: 0, codeHash: "test", socket: "test.sock",
  subsystems: { workLoop: "running", livenessTick: "running", settingsWatch: "running" }, held: 0,
};
const self = { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null };
const lifecycle = {
  callerOwns: true, holder: null, key: "agent-a",
  entity: {
    key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false,
    backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false,
    space: null, host: { id: "host-local", name: "local", os: "linux" },
  },
  place: { kind: "here", handle: "%1", plexer: "tmux" }, view: null,
};
const outcome = { ok: true, reason: null, command: null, relaunched: null, bridge: false, form: null };
const cases = [
  { args: ["agent-a"], answers: { "daemon-status": daemonStatus, self, "resolve-lifecycle": lifecycle, lifecycle: outcome } },
  { args: ["agent-a", "--json"], answers: { "daemon-status": daemonStatus, self, "resolve-lifecycle": lifecycle, lifecycle: outcome } },
  { args: ["agent-a"], answers: { "daemon-status": daemonStatus, self, "resolve-lifecycle": lifecycle } },
  { args: ["--bogus"], answers: {} },
] as const;
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdRestart(services, [...item.args]));
  const result = run.error === null
    ? { exitCode: run.exitCode, output: run.output, sent: run.sent }
    : { error: run.error, exitCode: run.exitCode, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdRestart", args: [item.args, index], result });
}
printCalls(calls);
