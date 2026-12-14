import { printCalls, type ParityCall } from "../calls.ts";
import { runSetupSmoke } from "../../../src/setup/smoke.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { testServices } from "../../../test/helpers/services.ts";

const services = testServices({ orchDir: orchDirAt("/work/orch") });
const calls: ParityCall[] = [];

async function runCase(name: string): Promise<ParityCall> {
  let output = "";
  const originalWrite = process.stdout.write.bind(process.stdout);
  function capture(chunk: string | Uint8Array, _callback?: (error: Error | null | undefined) => void): boolean;
  function capture(chunk: string | Uint8Array, _encoding: BufferEncoding, _callback?: (error: Error | null | undefined) => void): boolean;
  function capture(chunk: string | Uint8Array): boolean {
    output += chunk.toString();
    return true;
  }
  process.stdout.write = capture;
  const trace: string[] = [];
  try {
    const steps = {
      spawnHeadless: (_cwd: string, prompt: string) => {
        trace.push(`spawn:${prompt}`);
        if (name === "spawn-failed") return Promise.reject(new Error("spawn refused"));
        return Promise.resolve("agent-1");
      },
      buildPrompt: () => "ready",
      awaitResult: (key: string, waitMs: number) => {
        trace.push(`wait:${key}:${waitMs}`);
        return Promise.resolve(name !== "timeout" && name !== "expired");
      },
      readResultText: (key: string) => {
        trace.push(`read:${key}`);
        return Promise.resolve(name === "empty" ? undefined : "ready");
      },
      cleanup: (key: string) => {
        trace.push(`cleanup:${key}`);
        return Promise.resolve();
      },
      now: (() => {
        let reads = 0;
        return () => reads++ === 0 ? 0 : name === "expired" ? 1000 : 0;
      })(),
      timeoutMs: 1000,
    };
    const result = await runSetupSmoke(services, "/work", steps);
    return { fn: "RunSetupSmoke", args: [name], result: { ok: result, output, trace } };
  } catch (error: unknown) {
    return { fn: "RunSetupSmoke", args: [name], result: { error: error instanceof Error ? error.message : String(error) } };
  } finally {
    process.stdout.write = originalWrite;
  }
}

for (const name of ["success", "spawn-failed", "timeout", "expired"]) calls.push(await runCase(name));
printCalls(calls);
