import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { callAsync, printCalls, type ParityCall } from "../../calls.ts";
import { serveAnswers } from "../../daemon/client/fake-orchd.ts";
import { clearSession } from "../../../../src/commands/lifecycle/reset.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { testServices } from "../../../../test/helpers/services.ts";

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
const base = mkdtempSync(join(tmpdir(), "orch-parity-lifecycle-reset-"));
try {
  const calls: ParityCall[] = [];
  for (const [index, scenario] of ["success", "resolve-refuse", "clear-refuse"].entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const answers: Record<string, unknown> = {
      "daemon-status": daemonStatus,
      self,
      ...(scenario !== "resolve-refuse" ? { "resolve-lifecycle": lifecycle } : {}),
      ...(scenario !== "clear-refuse" ? { "clear-session": { ok: true } } : {}),
    };
    const fake = await serveAnswers(dir, answers);
    try {
      calls.push(await callAsync(
        "clearSession",
        (target: string, steal: boolean, _scenario: string) => clearSession(services, target, steal),
        "agent-a",
        false,
        scenario,
      ));
    } finally {
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
