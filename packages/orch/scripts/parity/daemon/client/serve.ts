import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { once } from "node:events";
import { PassThrough } from "node:stream";
import { callAsync, printCalls, type ParityCall } from "../../calls.ts";
import { connectDaemon } from "../../../../src/daemon/client/rpc.ts";
import { serveHostLink } from "../../../../src/daemon/client/serve.ts";
import { endpointPaths } from "../../../../src/daemon/client/wire.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import { recordingLogger } from "../../../../test/helpers/logger.ts";
import { hostIdFrom } from "../../../../src/host.ts";
import { serveOrchd } from "./fake-orchd.ts";

const { logger } = recordingLogger();

/** How long the link waits on the fake orchd, which always answers: long enough for a machine under load. */
const ANSWERED_MS = 5000;

const base = mkdtempSync(join(tmpdir(), "orch-parity-serve-"));
try {
  const calls: ParityCall[] = [];
  calls.push(await callAsync("serveHostLink", async () => {
    const dir = join(base, "serve");
    mkdirSync(dir, { recursive: true });
    const orchDir = orchDirAt(dir);
    const origin = hostIdFrom("host-origin");
    writeFileSync(endpointPaths(orchDir).token, "peer-token\n");
    const fake = await serveOrchd(dir, "accept", "unix");
    const input = new PassThrough();
    const output = new PassThrough();
    let written = "";
    output.setEncoding("utf8");
    output.on("data", (chunk: string) => { written += chunk; });
    try {
      const receivedHello = once(output, "data");
      const serving = serveHostLink(input, output, {
        orchDir,
        origin,
        logger,
        connectTimeoutMs: ANSWERED_MS,
        dial: () => connectDaemon(orchDir, ANSWERED_MS),
      });
      await receivedHello;
      input.end();
      await serving;
      return { output: written, sent: fake.sent() };
    } finally {
      input.destroy();
      output.destroy();
      await fake.close();
    }
  }));
  const normalized = calls.map((call) => ({ ...call, args: [], result: call.result }));
  printCalls(normalized);
} finally {
  rmSync(base, { recursive: true, force: true });
}
