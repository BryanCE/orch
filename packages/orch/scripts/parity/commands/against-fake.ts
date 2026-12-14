import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";
import type { Services } from "../../../src/types/services.ts";

export async function againstFake<T>(answers: Record<string, unknown>, run: (services: Services, dir: string) => Promise<T>): Promise<{ output: string; error: string | null; sent: string[]; value: T | null }> {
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
  try {
    value = await run(services, dir);
  } catch (caught: unknown) {
    error = caught instanceof Error ? caught.message : String(caught);
  } finally {
    process.stdout.write = originalWrite;
    await fake.close();
    rmSync(dir, { recursive: true, force: true });
  }
  return { output, error, sent: fake.sent(), value };
}
