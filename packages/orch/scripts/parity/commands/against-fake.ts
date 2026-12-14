import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";
import type { Services } from "../../../src/types/services.ts";

/** Runs a command against a fake orchd that answers by method, and gives back what it printed, the
 *  error it threw, what it sent, and the exit code it set. The process's own exit code is put back to
 *  zero: a command that reports failure is a case recorded, not a script that failed. */
export async function againstFake<T>(answers: Record<string, unknown>, run: (services: Services, dir: string) => Promise<T>): Promise<{ output: string; error: string | null; sent: string[]; value: T | null; exitCode: number }> {
  const dir = mkdtempSync(join(tmpdir(), "orch-command-parity-"));
  const services = testServices({ orchDir: orchDirAt(dir) });
  const fake = await serveAnswers(dir, answers);
  let output = "";
  const originalWrite = process.stdout.write.bind(process.stdout);
  process.stdout.write = (chunk) => {
    output += typeof chunk === "string" ? chunk : new TextDecoder().decode(chunk);
    return true;
  };
  let error: string | null = null;
  let value: T | null = null;
  let exitCode = 0;
  process.exitCode = 0;
  try {
    value = await run(services, dir);
  } catch (caught: unknown) {
    error = caught instanceof Error ? caught.message : String(caught);
  } finally {
    if (typeof process.exitCode === "number") exitCode = process.exitCode;
    process.exitCode = 0;
    process.stdout.write = originalWrite;
    await fake.close();
    rmSync(dir, { recursive: true, force: true });
  }
  return { output, error, sent: fake.sent(), value, exitCode };
}
