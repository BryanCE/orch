import { machineFromProcess } from "../src/machine.ts";
import type { OrchDir } from "../src/types/core.ts";
import { placeHere } from "../src/process-place.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { createConnection, type Socket } from "node:net";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { attachLink, attachedBridgeKeys, detachLink, dropLinks, pushToLink } from "../src/control/agent-links.ts";
import { createDaemonLink } from "../src/agent/daemon-client.ts";
import { testServices } from "./helpers/services.ts";
import type { AgentLink } from "../src/control/agent-links.ts";
import { BRIDGE_DELIVERY } from "../src/protocol/bridge.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import type { Logger } from "../src/types/core.ts";
import { isRecord } from "../src/util.ts";
import { seedStatus } from "./helpers/presence.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { until } from "./helpers/until.ts";
import { TEST_HERE } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

const originalOrchDir = process.env.ORCH_DIR;
const directories: OrchDir[] = [];
const servers: RpcServer[] = [];

function observe(socket: Socket): string[] {
  const lines: string[] = [];
  let buffer = "";
  socket.setEncoding("utf8");
  socket.on("data", (chunk: string) => {
    buffer += chunk;
    let newline = buffer.indexOf("\n");
    while (newline >= 0) {
      lines.push(buffer.slice(0, newline));
      buffer = buffer.slice(newline + 1);
      newline = buffer.indexOf("\n");
    }
  });
  return lines;
}

async function connected(server: RpcServer): Promise<Socket> {
  return new Promise<Socket>((resolve, reject) => {
    const socket = createConnection(server.socketPath);
    socket.once("connect", () => resolve(socket));
    socket.once("error", reject);
  });
}

async function lineAt(lines: string[], index: number): Promise<Record<string, unknown>> {
  const deadline = Date.now() + 2_000;
  while (lines.length <= index && Date.now() < deadline) await Bun.sleep(5);
  if (lines.length <= index) throw new Error(`timed out waiting for RPC line ${index}`);
  const parsed: unknown = JSON.parse(lines[index]!);
  if (!isRecord(parsed)) throw new Error("RPC line was not an object");
  return parsed;
}

function liveKey(directory: OrchDir): string {
  const key = mintAgentId();
  seedStatus(directory, key, { agent: "pi", pid: process.pid, state: "working" });
  return key;
}

async function start(onBridgeAttached?: (key: string) => void, logger: Logger = recordingLogger().logger): Promise<RpcServer> {
  const directory = directories[directories.length - 1]!;
  const server = await startRpcServer(TEST_HERE, directory, stubRpcHandlers({
    attach: () => ({ attached: true, open: 1 }),
  }), { codeHash: TEST_BOOT.codeHash, now: Date.now, onBridgeAttached, logger }, (name) => process.env[name]);
  servers.push(server);
  return server;
}

beforeEach(() => {
  const directory = tempOrchDir("orch-bridge-link-server-");
  directories.push(directory);
  process.env.ORCH_DIR = directory;
});

afterEach(async () => {
  while (servers.length) await servers.pop()!.close();
  for (const key of attachedBridgeKeys()) {
    const link: AgentLink = { takes: [], abort: null, reset: null, push: () => undefined, close: () => undefined };
    const directory = directories[0];
    if (directory !== undefined) {
      attachLink(TEST_HERE, directory, key, link);
      detachLink(TEST_HERE, directory, key, link);
    }
  }
  if (originalOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = originalOrchDir;
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("daemon bridge links", () => {
  test("attaches, replies, notifies after the reply write, and pushes deliveries", async () => {
    const key = liveKey(directories[0]!);
    const notifications: string[] = [];
    const delivery: BridgeDelivery = { id: "row-1", message: { action: "message", text: "hello" } };
    const server = await start((attached) => {
      notifications.push(attached);
      pushToLink(placeHere(TEST_HERE, directories[0]!, attached), delivery);
    });
    const socket = await connected(server);
    const lines = observe(socket);
    socket.write(`${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`);

    const reply = await lineAt(lines, 0);
    const pushed = await lineAt(lines, 1);
    expect(reply).toEqual({ kind: "reply", id: 1, result: { attached: true, open: 1 } });
    expect(pushed).toEqual({ kind: "delivery", delivery });
    expect(BRIDGE_DELIVERY.safeParse(pushed.delivery).success).toBe(true);
    expect(notifications).toEqual([key]);
    expect(attachedBridgeKeys()).toEqual([key]);
    expect(server.attachedBridgeCount()).toBe(1);
    socket.destroy();
  });

  test("a socket close detaches its bridge", async () => {
    const key = liveKey(directories[0]!);
    const server = await start();
    const socket = await connected(server);
    const lines = observe(socket);
    socket.write(`${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`);
    await lineAt(lines, 0);
    expect(server.attachedBridgeCount()).toBe(1);
    socket.destroy();
    await until("bridge state", () => server.attachedBridgeCount() === 0);
  });

  test("a second socket replaces the first link", async () => {
    const key = liveKey(directories[0]!);
    const notifications: string[] = [];
    const server = await start((attached) => notifications.push(attached));
    const first = await connected(server);
    const firstLines = observe(first);
    first.write(`${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`);
    await lineAt(firstLines, 0);
    const second = await connected(server);
    const secondLines = observe(second);
    second.write(`${JSON.stringify({ id: 2, method: "attach", params: { key } })}\n`);
    await lineAt(secondLines, 0);

    pushToLink(placeHere(TEST_HERE, directories[0]!, key), { id: "row-2", message: { action: "dispatch", text: "new" } });
    const pushed = await lineAt(secondLines, 1);
    expect(firstLines).toHaveLength(1);
    expect(pushed).toEqual({ kind: "delivery", delivery: { id: "row-2", message: { action: "dispatch", text: "new" } } });
    expect(notifications).toEqual([key, key]);
    expect(server.attachedBridgeCount()).toBe(1);
    first.destroy();
    second.destroy();
  });

  test("attach for an agent the store does not know is refused and the server keeps serving", async () => {
    const { logger, records } = recordingLogger();
    const server = await start(undefined, logger);
    const socket = await connected(server);
    const lines = observe(socket);
    socket.write(`${JSON.stringify({ id: 1, method: "attach", params: { key: "unknownagnt" } })}\n`);
    expect(await lineAt(lines, 0)).toMatchObject({ kind: "error", id: 1, error: { code: "UNKNOWN_AGENT" } });
    const refused = records.filter((record) => record.event === "bridge.refused");
    expect(refused).toHaveLength(1);
    expect(refused[0]?.fields?.key).toBe("unknownagnt");
    expect(server.attachedBridgeCount()).toBe(0);
    const key = liveKey(directories[0]!);
    socket.write(`${JSON.stringify({ id: 2, method: "attach", params: { key } })}\n`);
    expect(await lineAt(lines, 1)).toEqual({ kind: "reply", id: 2, result: { attached: true, open: 1 } });
    const attached = records.filter((record) => record.event === "bridge.attached");
    expect(attached).toHaveLength(1);
    expect(attached[0]?.fields?.key).toBe(key);
    expect(server.attachedBridgeCount()).toBe(1);
  });

  test("attach without a key is rejected", async () => {
    const server = await start();
    const socket = await connected(server);
    const lines = observe(socket);
    socket.write(`${JSON.stringify({ id: 1, method: "attach", params: {} })}\n`);
    expect(await lineAt(lines, 0)).toMatchObject({ kind: "error", id: 1, error: { code: "INVALID_PARAMS" } });
    expect(server.attachedBridgeCount()).toBe(0);
    socket.destroy();
  });

  test("server close detaches every bridge", async () => {
    const key = liveKey(directories[0]!);
    const server = await start();
    const socket = await connected(server);
    const lines = observe(socket);
    socket.write(`${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`);
    await lineAt(lines, 0);
    expect(server.attachedBridgeCount()).toBe(1);
    await server.close();
    expect(server.attachedBridgeCount()).toBe(0);
    socket.destroy();
  });

  test("dropping bridges closes each bridge socket, so the bridge redials", async () => {
    const key = liveKey(directories[0]!);
    const server = await start();
    const socket = await connected(server);
    const lines = observe(socket);
    let closed = false;
    socket.once("close", () => { closed = true; });
    socket.write(`${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`);
    await lineAt(lines, 0);

    expect(dropLinks()).toBe(1);
    await until("bridge state", () => closed);
    expect(server.attachedBridgeCount()).toBe(0);
  });

  test("a bridge link hears when orchd does not know its key", async () => {
    await start();
    const directory = directories[0]!;
    const link = createDaemonLink(machineFromProcess(), directory, testServices({ orchDir: directory, settings: {} }).settings);
    let unknown = 0;
    link.attach(mintAgentId(), () => undefined, () => { unknown += 1; });
    await until("bridge state", () => unknown === 1);
    expect(link.attached()).toBe(false);
    link.detach();
  });
});
