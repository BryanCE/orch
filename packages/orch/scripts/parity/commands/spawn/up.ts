import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { callAsync, printCalls, type ParityCall } from "../../calls.ts";
import { serveAnswers } from "../../daemon/client/fake-orchd.ts";
import { agentCameUp } from "../../../../src/commands/spawn/up.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { testServices } from "../../../../test/helpers/services.ts";
import type { StartupSignal } from "../../../../src/protocol/shapes/spawn.ts";

const base = mkdtempSync(join(tmpdir(), "orch-parity-spawn-up-"));
try {
  const cases: { readonly reached: boolean; readonly state: "exited" | null; readonly startup: StartupSignal }[] = [
    { reached: true, state: null, startup: "bridge" },
    { reached: false, state: "exited", startup: "bridge" },
    { reached: false, state: null, startup: "bridge" },
  ];
  const calls: ParityCall[] = [];
  for (const [index, item] of cases.entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir), settings: { timeouts: { spawn_attach_ms: 100 }, links: { connect_timeout_s: 1, request_timeout_ms: 100 } } });
    const fake = await serveAnswers(dir, { "agent-wait": { reached: item.reached, state: item.state } });
    try {
      calls.push(await callAsync("agentCameUp", (key: string, input: { readonly startup: StartupSignal; readonly reached: boolean; readonly state: "exited" | null }) => agentCameUp(services, key, input.startup), `agent-${index}`, item));
    } finally {
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
