import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { closeAgentQuietly } from "../../../../src/commands/lifecycle/close.ts";

const daemonStatus = {
  pid: 1, startedAt: "2020-01-01T00:00:00.000Z", uptimeSec: 0, codeHash: "test", socket: "test.sock",
  subsystems: { workLoop: "running", livenessTick: "running", settingsWatch: "running" }, held: 0,
};
const target = {
  key: "agent-a", name: "agent-a", handle: null, backendId: null, placeKnown: false,
  host: { id: "host-local", name: "local", os: "linux" }, recorded: null,
};
const calls: ParityCall[] = [];
for (const scenario of ["rows", "empty", "refuse"]) {
  const answers: Record<string, unknown> = {
    "daemon-status": daemonStatus,
    ...(scenario !== "refuse" ? { "close-targets": { refusal: null, targets: scenario === "rows" ? [target] : [] } } : {}),
    "agent-closed": { outcome: "signalled" },
  };
  const run = await againstFake(answers, async (services) => closeAgentQuietly(services, "agent-a"));
  calls.push({ fn: "closeAgentQuietly", args: ["agent-a", scenario], result: run.error === null ? run.value : { error: run.error } });
}
printCalls(calls);
