import { afterEach, expect, test } from "bun:test";
import { runTool } from "../src/backends/tool-exec.ts";
import { rpcCall } from "../src/daemon/client/rpc.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { daemonStatusFixture, stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { TEST_HERE } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

const servers: RpcServer[] = [];
const dirs: OrchDir[] = [];

afterEach(async () => {
  while (servers.length > 0) await servers.pop()!.close();
  while (dirs.length > 0) removeTempDir(dirs.pop()!);
});

const ONCE = { attempts: 1, delayMs: 0, backoff: 1 };
const SLOW_COMMAND = ["-e", "setTimeout(() => {}, 1000)"];

test("orchd answers a request while another request runs a slow command", async () => {
  const dir = tempOrchDir("orch-held-request-");
  dirs.push(dir);
  const answered: string[] = [];
  let calls = 0;
  servers.push(await startRpcServer(TEST_HERE, dir, stubRpcHandlers({
    "daemon-status": async () => {
      calls += 1;
      if (calls === 1) await runTool(process.execPath, SLOW_COMMAND, ONCE);
      return daemonStatusFixture();
    },
  }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]));
  const ask = async (name: string): Promise<void> => {
    await rpcCall(dir, "daemon-status", undefined, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
    answered.push(name);
  };

  const held = ask("held");
  await ask("free");

  expect(answered).toEqual(["free"]);
  await held;
  expect(answered).toEqual(["free", "held"]);
});
