import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { currentSigning } from "../../../src/commands/signer.ts";

const status = {
  codeHash: "hash", held: 0, pid: 1, socket: "socket", startedAt: "started", uptimeSec: 0,
  subsystems: { livenessTick: "running", settingsWatch: "running", workLoop: "running" },
};
const cases = [
  { name: "rows", answer: { signing: { kind: "garm", keyName: "key-a" } } },
  { name: "empty", answer: { signing: null } },
  { name: "refuse", answer: null },
] as const;
const calls: ParityCall[] = [];
  for (const scenario of cases) {
    const run = await againstFake({
      "daemon-status": status,
      ...(scenario.answer === null ? {} : { "grant-signer": scenario.answer }),
    }, async (services) => currentSigning(services));
    const result = run.error === null ? { value: run.value } : { error: run.error };
    calls.push({ fn: "currentSigning", args: [scenario.name], result: { ...result, sent: run.sent.map((line) => {
      const request: unknown = JSON.parse(line);
      return typeof request === "object" && request !== null && "method" in request ? request.method : "";
    }), output: "" } });
}
printCalls(calls);
