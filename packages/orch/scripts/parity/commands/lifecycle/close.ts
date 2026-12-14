import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { callAsync, printCalls, type ParityCall } from "../../calls.ts";
import { serveAnswers } from "../../daemon/client/fake-orchd.ts";
import { closeAgentQuietly } from "../../../../src/commands/lifecycle/close.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { testServices } from "../../../../test/helpers/services.ts";

const daemonStatus = {
  pid: 1, startedAt: "2020-01-01T00:00:00.000Z", uptimeSec: 0, codeHash: "test", socket: "test.sock",
  subsystems: { workLoop: "running", livenessTick: "running", settingsWatch: "running" }, held: 0,
};
const target = {
  key: "agent-a", name: "agent-a", handle: null, backendId: null, placeKnown: false,
  host: { id: "host-local", name: "local", os: "linux" }, recorded: null,
};
const base = mkdtempSync(join(tmpdir(), "orch-parity-lifecycle-close-"));
try {
  const calls: ParityCall[] = [];
  for (const [index, scenario] of ["rows", "empty", "refuse"].entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const answers: Record<string, unknown> = {
      "daemon-status": daemonStatus,
      ...(scenario !== "refuse" ? { "close-targets": { refusal: null, targets: scenario === "rows" ? [target] : [] } } : {}),
      "agent-closed": { outcome: "signalled" },
    };
    const fake = await serveAnswers(dir, answers);
    try {
      calls.push(await callAsync("closeAgentQuietly", (key: string, _scenario: string) => closeAgentQuietly(services, key), "agent-a", scenario));
    } finally {
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
