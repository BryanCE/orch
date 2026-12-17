import { afterEach, describe, expect, test } from "bun:test";
import { pushToLink } from "../src/control/agent-links.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { eventLogId } from "../src/daemon/server/replay.ts";
import { rpcCall } from "../src/daemon/client/rpc.ts";
import { RpcError } from "../src/daemon/client/wire.ts";
import type { ParamsOf, ResultOf } from "../src/protocol/methods.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { placeHere } from "../src/process-place.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { seedStatus } from "./helpers/presence.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { TEST_HERE } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];

/** One await-pushes call through the client every CLI command uses. */
function awaitPushes(dir: OrchDir, params: ParamsOf<"await-pushes">): Promise<ResultOf<"await-pushes">> {
  return rpcCall(dir, "await-pushes", params, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
}

async function start(dir: OrchDir, onBridgeAttached?: (key: string) => void): Promise<RpcServer> {
  const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger, onBridgeAttached }, (name) => process.env[name]);
  servers.push(server);
  return server;
}

function tempDir(): OrchDir {
  const dir = tempOrchDir("orch-await-pushes-");
  dirs.push(dir);
  return dir;
}

afterEach(async () => {
  while (servers.length > 0) await servers.pop()!.close();
  while (dirs.length > 0) removeTempDir(dirs.pop()!);
});

describe("await-pushes", () => {
  test("a watch with no event returns its current place after the wait", async () => {
    const dir = tempDir();
    await start(dir);
    const caller = { launch: mintAgentId(), session: null, pid: process.pid };
    expect(await awaitPushes(dir, { watch: { caller }, waitMs: 50 })).toEqual({
      place: { seq: 0, log: eventLogId(dir, Date.now(), TEST_BOOT.codeHash) }, deliveries: [], monitor: [],
    });
  });

  test("an attach returns an open delivery", async () => {
    const dir = tempDir();
    const key = mintAgentId();
    seedStatus(dir, key, { agent: "claude", pid: process.pid, state: "working" });
    const delivery: BridgeDelivery = { id: "open-delivery", message: { action: "dispatch", text: "hello" } };
    await start(dir, (attached) => pushToLink(placeHere(TEST_HERE, dir, attached), delivery));
    expect(await awaitPushes(dir, { attach: { key }, waitMs: 1_000 })).toEqual({ place: null, deliveries: [delivery], monitor: [] });
  });

  test("an attach for an unknown key answers UNKNOWN_AGENT", async () => {
    const dir = tempDir();
    await start(dir);
    const refusal = await awaitPushes(dir, { attach: { key: mintAgentId() }, waitMs: 50 }).then(() => null, (error: unknown) => error);
    expect(refusal instanceof RpcError && refusal.code).toBe("UNKNOWN_AGENT");
  });
});
