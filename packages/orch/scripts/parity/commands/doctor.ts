import { callAsync, printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { askDoctor } from "../../../src/commands/doctor.ts";

const finding = { id: "check-a", label: "Check A", status: "warn", detail: "needs attention" };
const status = {
  codeHash: "hash", held: 0, pid: 1, socket: "orchd.sock", startedAt: "started",
  subsystems: { livenessTick: "running", settingsWatch: "running", workLoop: "running" },
  uptimeSec: 1,
};
const calls: ParityCall[] = [];
  const cases = ["rows", "empty", "refuse"] as const;
  for (const scenario of cases) {
    const run = await againstFake({
      "daemon-status": status,
      ...(scenario === "refuse" ? {} : { doctor: scenario === "rows" ? { results: [finding], changes: [] } : { results: [], changes: [] } }),
    }, async (services) => askDoctor(services, { fix: false, project: "/" }));
    calls.push({ fn: "askDoctor", args: [{ fix: false, project: "/" }, scenario], result: run.error === null ? run.value : { error: run.error } });
}
printCalls(calls);
