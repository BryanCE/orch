import { printCalls, type ParityCall } from "../../calls.ts";
import { serveAnswers } from "../../daemon/client/fake-orchd.ts";
import { ownedAgentKeys } from "../../../../src/commands/lifecycle/index.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { testServices } from "../../../../test/helpers/services.ts";
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const base = mkdtempSync(join(tmpdir(), "orch-parity-lifecycle-index-"));
try {
  const calls: ParityCall[] = [];
  for (const [index, keys, refused] of [[0, ["agent-a", "agent-b"], false], [1, [], false], [2, [], true]] as const) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const fake = await serveAnswers(dir, refused ? {} : { "owned-agents": { keys } });
    try {
      try {
        const result = await ownedAgentKeys(testServices({ orchDir: orchDirAt(dir) }));
        calls.push({ fn: "ownedAgentKeys", args: [keys, refused], result });
      } catch (error) {
        calls.push({ fn: "ownedAgentKeys", args: [keys, refused], result: { error: error instanceof Error ? error.message : String(error) } });
      }
    } finally {
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
