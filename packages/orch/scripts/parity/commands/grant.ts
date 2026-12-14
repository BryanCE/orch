import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { printCalls, type ParityCall } from "../calls.ts";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { cmdGrant } from "../../../src/commands/grant.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

const base = mkdtempSync(join(tmpdir(), "orch-parity-grant-"));
try {
  const calls: ParityCall[] = [];
  const cases = [
    { args: ["list"], answers: { grants: { requests: [], unreachable: [] } } },
    { args: ["list"], answers: { grants: { requests: [{ host: null, id: "request-a", kind: "command.run", params: { command: "echo hi" }, requestedAt: 1, requestedBy: "agent-a" }], unreachable: [] } } },
    { args: ["list"], answers: {} },
  ] as const;
  for (const [index, item] of cases.entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const fake = await serveAnswers(dir, item.answers);
    let output = "";
    const originalWrite = process.stdout.write.bind(process.stdout);
    process.stdout.write = (chunk) => {
      output += typeof chunk === "string" ? chunk : new TextDecoder().decode(chunk);
      return true;
    };
    let result: unknown;
    try {
      await cmdGrant(services, [...item.args]);
      result = { output, sent: fake.sent() };
    } catch (error: unknown) {
      result = { error: error instanceof Error ? error.message : String(error), output, sent: fake.sent() };
    } finally {
      process.stdout.write = originalWrite;
      await fake.close();
    }
    calls.push({ fn: "cmdGrant", args: [item.args, index], result });
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
