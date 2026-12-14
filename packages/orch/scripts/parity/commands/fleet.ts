import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { callAsync, printCalls, type ParityCall } from "../calls.ts";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { readFleet } from "../../../src/commands/fleet.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

const row = {
  id: "agent-a", name: "agent-a", label: null, harnessId: "pi", createdAt: 1, kind: "agent",
  spawnedBy: null, spawnedByName: null, rootAgentId: "agent-a", heldBy: null,
  environment: { plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null,
    host: { id: "host-local", name: "local", os: "linux" }, cwd: "/" },
  tuning: { model: null, thinking: null }, form: null, endedAt: null,
};
const base = mkdtempSync(join(tmpdir(), "orch-parity-fleet-"));
try {
  const calls: ParityCall[] = [];
  const cases = ["rows", "empty", "refuse"] as const;
  for (const [index, scenario] of cases.entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const answer = scenario === "rows" ? { entities: [], presence: [], views: [row] }
      : scenario === "empty" ? { entities: [], presence: [], views: [] }
        : null;
    const fake = await serveAnswers(dir, answer === null ? {} : { fleet: answer });
    try {
      calls.push(await callAsync("readFleet", (caseName: string) => readFleet(services, caseName === "empty"), scenario));
    } finally {
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
