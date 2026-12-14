import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { callAsync, printCalls, type ParityCall } from "../calls.ts";
import { inMemorySettingsManager } from "../../../src/settings/manager.ts";
import { settingsPath } from "../../../src/settings/schema.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { createDaemonLink } from "../../../src/agent/daemon-client.ts";
import { serveOrchd, scrubCall } from "../daemon/client/fake-orchd.ts";

const base = mkdtempSync(join(tmpdir(), "orch-parity-agent-daemon-client-"));
try {
  const calls: ParityCall[] = [];
  const name = "post-ack";
  const dir = join(base, name);
  mkdirSync(dir, { recursive: true });
  const orchDir = orchDirAt(dir);
  const settings = inMemorySettingsManager(
    '{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"}}',
    settingsPath(orchDir),
  );
  const fake = await serveOrchd(dir, "accept", "unix");
  try {
    const daemon = createDaemonLink(orchDir, settings);
    calls.push(await callAsync("postAck", async (caseName: string) => ({
      value: await daemon.postAck("message-one"),
      sent: fake.sent(),
      caseName,
    }), name));
  } finally {
    await fake.close();
  }
  printCalls(calls.map((recorded) => scrubCall(recorded, base)));
} finally {
  rmSync(base, { recursive: true, force: true });
}
