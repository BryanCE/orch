import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { printCalls, type ParityCall } from "../calls.ts";
import { serveAnswers } from "../daemon/client/fake-orchd.ts";
import { runSpace } from "../../../src/commands/space.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

const base = mkdtempSync(join(tmpdir(), "orch-parity-space-"));
try {
  const calls: ParityCall[] = [];
  const scenarios = [
    { name: "rows", answer: { spaces: [{ id: "s1", name: "alpha", home: null }, { id: "s2", name: "beta", home: "home-b" }] } },
    { name: "empty", answer: { spaces: [] } },
    { name: "refusal", answer: null },
  ];
  for (const [index, scenario] of scenarios.entries()) {
    const dir = join(base, String(index));
    mkdirSync(dir, { recursive: true });
    const services = testServices({ orchDir: orchDirAt(dir) });
    const fake = await serveAnswers(dir, scenario.answer === null ? {} : { spaces: scenario.answer });
    let output = "";
    const originalWrite = process.stdout.write.bind(process.stdout);
    process.stdout.write = (chunk) => {
      output += typeof chunk === "string" ? chunk : new TextDecoder().decode(chunk);
      return true;
    };
    let error: string | null = null;
    try {
      await runSpace(services, []);
    } catch (caught: unknown) {
      error = caught instanceof Error ? caught.message : String(caught);
    } finally {
      process.stdout.write = originalWrite;
      const sent = fake.sent().map((line) => {
        const request: unknown = JSON.parse(line);
        if (typeof request !== "object" || request === null || !("method" in request)) throw new Error("invalid fake request");
        return "params" in request ? { method: request.method, params: request.params } : { method: request.method };
      });
      calls.push({ fn: "runSpace", args: [scenario.name], result: { output, error, sent } });
      await fake.close();
    }
  }
  printCalls(calls);
} finally {
  rmSync(base, { recursive: true, force: true });
}
