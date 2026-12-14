import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { printCalls, type ParityCall } from "../calls.ts";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { cmdClean } from "../../../src/commands/clean.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

const base = mkdtempSync(join(tmpdir(), "orch-parity-clean-"));
try {
  const calls: ParityCall[] = [];
  for (const [index, malformed] of [[0, ["bad-dir"]], [1, []]] as const) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const fake = await serveAnswers(dir, {
      self: { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null },
      clean: { malformed, closed: 0, reaped: [], removed: [], liveHolders: [], worktrees: null },
    });
    let output = "";
    const originalWrite = process.stdout.write.bind(process.stdout);
    process.stdout.write = (chunk) => {
      output += typeof chunk === "string" ? chunk : new TextDecoder().decode(chunk);
      return true;
    };
    try {
      await cmdClean(services, []);
      calls.push({ fn: "cmdClean", args: [malformed], result: output });
    } finally {
      process.stdout.write = originalWrite;
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
