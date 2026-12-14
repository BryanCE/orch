import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { clearSession } from "../../../../src/commands/lifecycle/reset.ts";

const daemonStatus = {
  pid: 1, startedAt: "2020-01-01T00:00:00.000Z", uptimeSec: 0, codeHash: "test", socket: "test.sock",
  subsystems: { workLoop: "running", livenessTick: "running", settingsWatch: "running" }, held: 0,
};
const lifecycle = {
  callerOwns: true, holder: null, key: "agent-a",
  entity: {
    key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false,
    backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false,
    space: null, host: { id: "host-local", name: "local", os: "linux" },
  },
  place: { kind: "here", handle: "%1", plexer: "tmux" }, view: null,
};
const self = { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null };
const calls: ParityCall[] = [];
for (const scenario of ["success", "resolve-refuse", "clear-refuse"]) {
  const answers: Record<string, unknown> = {
    "daemon-status": daemonStatus,
    self,
    ...(scenario !== "resolve-refuse" ? { "resolve-lifecycle": lifecycle } : {}),
    ...(scenario !== "clear-refuse" ? { "clear-session": { ok: true } } : {}),
  };
  const run = await againstFake(answers, async (services) => clearSession(services, "agent-a", false));
  calls.push({ fn: "clearSession", args: ["agent-a", false, scenario], result: run.error === null ? run.value : { error: run.error } });
}
printCalls(calls);
