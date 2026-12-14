import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { printCalls, type ParityCall } from "../../calls.ts";
import { callAsync as runWithFake, serveOrchd, scrubCall } from "./fake-orchd.ts";
import type { FakeMode } from "./fake-orchd.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { rpcCall } from "../../../../src/daemon/client/rpc.ts";

/** How long a call waits on the fake, which always answers: long enough for a machine under load. */
const ANSWERED_MS = 5000;

const base = mkdtempSync(join(tmpdir(), "orch-parity-rpc-"));
try {
  const calls: ParityCall[] = [];
  for (const [name, mode] of [["rpc-accept", "accept"], ["rpc-refuse", "refuse"], ["rpc-close", "close"]] as const) {
    calls.push(await runWithFake("rpcCall", async (callName: string, callMode: FakeMode) => {
      const callDir = join(base, callName);
      const callOrchDir = orchDirAt(callDir);
      mkdirSync(callDir, { recursive: true });
      const fake = await serveOrchd(callDir, callMode, "unix");
      try {
        try {
          const value = await rpcCall(callOrchDir, "ack", { id: callName }, ANSWERED_MS);
          return { value, sent: fake.sent() };
        } catch (error) {
          return { error: error instanceof Error ? error.message : String(error), sent: fake.sent() };
        }
      } finally {
        await fake.close();
      }
    }, name, mode));
  }
  printCalls(calls.map((recorded) => scrubCall(recorded, base)));
} finally {
  rmSync(base, { recursive: true, force: true });
}
