import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { callAsync, printCalls, type ParityCall } from "../calls.ts";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { scopeFromFlags } from "../../../src/commands/queue.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";
import type { QueueScopeFlags } from "../../../src/types/command.ts";

const base = mkdtempSync(join(tmpdir(), "orch-parity-queue-scope-"));
try {
  const flags: QueueScopeFlags[] = [{}, { space: "space-a" }, { agent: "agent-a" }, { pack: "member-a" }, { agent: "agent-a", pack: "root-a" }];
  const calls: ParityCall[] = [];
  for (const [index, item] of flags.entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const fake = await serveAnswers(dir, {
      "resolve-target": {
        callerOwns: true,
        holder: null,
        entity: { key: "agent-a", paneId: null, managed: true, name: "agent-a", tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: { id: "host-local", name: "local", os: "linux" } },
        view: { id: "agent-a", name: "agent-a", label: null, harnessId: "pi", createdAt: 1, kind: "agent", spawnedBy: null, spawnedByName: null, rootAgentId: "root-a", heldBy: null, environment: { plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null, host: { id: "host-local", name: "local", os: "linux" }, cwd: "/" }, tuning: { model: null, thinking: null }, form: null, endedAt: null },
      },
    });
    try {
      calls.push(await callAsync("scopeFromFlags", (input: QueueScopeFlags) => scopeFromFlags(services, input), item));
    } finally {
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
