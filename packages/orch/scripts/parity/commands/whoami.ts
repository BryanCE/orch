import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { printCalls, type ParityCall } from "../calls.ts";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { cmdWhoami } from "../../../src/commands/whoami.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

const empty = { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null };
const row = {
  id: "agent-a", kind: "agent", depth: 1, space: null,
  stored: { process: null, sessionToken: null, claimedAt: null },
  view: {
    id: "agent-a", name: "agent-a", label: null, harnessId: "pi", createdAt: 1, kind: "agent",
    spawnedBy: null, spawnedByName: null, rootAgentId: "agent-a", heldBy: null,
    environment: { plexer: null, handle: null, space: null, worktree: null, branch: null, worktreeBase: null, worktreeProvider: null,
      host: { id: "host-local", name: "local", os: "linux" }, cwd: "/" },
    tuning: { model: null, thinking: null }, form: null, endedAt: null,
  },
};
const base = mkdtempSync(join(tmpdir(), "orch-parity-whoami-"));
try {
  const calls: ParityCall[] = [];
  for (const [index, self] of [row, empty, null].entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const fake = await serveAnswers(dir, self === null ? {} : { self });
    let output = "";
    const originalWrite = process.stdout.write.bind(process.stdout);
    process.stdout.write = (chunk) => {
      output += typeof chunk === "string" ? chunk : new TextDecoder().decode(chunk);
      return true;
    };
    try {
      try {
        await cmdWhoami(services, ["--json"]);
        // Recorded as the value the text holds: the order of an object's keys is not part of the answer.
        const shown: unknown = JSON.parse(output.replace(/"pid":\s*\d+/g, '"pid":0'));
        calls.push({ fn: "cmdWhoami", args: [self], result: shown });
      } catch (error) {
        calls.push({ fn: "cmdWhoami", args: [self], result: { error: error instanceof Error ? error.message : String(error) } });
      }
    } finally {
      process.stdout.write = originalWrite;
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
