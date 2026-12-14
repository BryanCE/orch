import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { callAsync, printCalls, type ParityCall } from "../calls.ts";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { currentSigning } from "../../../src/commands/signer.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

const status = {
  codeHash: "hash", held: 0, pid: 1, socket: "socket", startedAt: "started", uptimeSec: 0,
  subsystems: { livenessTick: "running", settingsWatch: "running", workLoop: "running" },
};
const cases = [
  { name: "rows", answer: { signing: { kind: "garm", keyName: "key-a" } } },
  { name: "empty", answer: { signing: null } },
  { name: "refuse", answer: null },
] as const;
const base = mkdtempSync(join(tmpdir(), "orch-parity-signer-"));
try {
  const calls: ParityCall[] = [];
  for (const [index, scenario] of cases.entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const fake = await serveAnswers(dir, {
      "daemon-status": status,
      ...(scenario.answer === null ? {} : { "grant-signer": scenario.answer }),
    });
    try {
      const recorded = await callAsync("currentSigning", () => currentSigning(services));
      const result = typeof recorded.result === "object" && recorded.result !== null && "error" in recorded.result
        ? recorded.result
        : { value: recorded.result };
      calls.push({ fn: recorded.fn, args: [scenario.name], result: { ...result, sent: fake.sent().map((line) => {
        const request: unknown = JSON.parse(line);
        return typeof request === "object" && request !== null && "method" in request ? request.method : "";
      }), output: "" } });
    } finally {
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
