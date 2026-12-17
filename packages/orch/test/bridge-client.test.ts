import { machineFromProcess } from "../src/machine.ts";
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { existsSync, writeFileSync } from "node:fs";
import { createServer, type Server, type Socket } from "node:net";
import { join } from "node:path";
import { createDaemonLink } from "../src/agent/daemon-client.ts";
import { openJsonLineLink, reportOnce } from "../src/daemon/client/socket.ts";
import { daemonRuntimeFiles } from "../src/daemon/client/runtime-files.ts";
import { removeTempDir, tempOrchDir as mintTempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { isRecord } from "../src/util.ts";
import { testServices } from "./helpers/services.ts";
import type { BridgeDelivery } from "../src/protocol/bridge.ts";
import { until } from "./helpers/until.ts";

interface Connection {
  readonly socket: Socket;
  readonly lines: Record<string, unknown>[];
}

const directories: OrchDir[] = [];
const servers: Server[] = [];
const sockets: Socket[] = [];
const connections: Connection[] = [];

function tempOrchDir(): OrchDir {
  const directory = mintTempOrchDir("orch-bridge-client-");
  directories.push(directory);
  return directory;
}

async function listen(server: Server, path: string): Promise<void> {
  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(path, resolve);
  });
  servers.push(server);
}

/** Answer one request: a refused attach gets an error line, an attach its result, anything else an ok reply. */
function answer(socket: Socket, request: Record<string, unknown>, refuseAttaches: number): void {
  if (typeof request.id !== "number") return;
  if (request.method === "attach" && refuseAttaches > 0) {
    socket.write(`${JSON.stringify({ kind: "error", id: request.id, error: { code: "UNKNOWN_AGENT", message: "not registered" } })}\n`);
    return;
  }
  const result = request.method === "attach" ? { attached: true, open: 0 } : { ok: true };
  socket.write(`${JSON.stringify({ kind: "reply", id: request.id, result })}\n`);
}

function parseConnections(server: Server, refuseAttaches = 0): void {
  let refusalsLeft = refuseAttaches;
  server.on("connection", (socket) => {
    sockets.push(socket);
    const connection: Connection = { socket, lines: [] };
    connections.push(connection);
    let buffer = "";
    socket.setEncoding("utf8");
    socket.on("data", (chunk: string) => {
      buffer += chunk;
      let newline = buffer.indexOf("\n");
      while (newline >= 0) {
        const parsed: unknown = JSON.parse(buffer.slice(0, newline));
        if (isRecord(parsed)) {
          connection.lines.push(parsed);
          answer(socket, parsed, refusalsLeft);
          if (parsed.method === "attach" && refusalsLeft > 0) refusalsLeft -= 1;
        }
        buffer = buffer.slice(newline + 1);
        newline = buffer.indexOf("\n");
      }
    });
  });
}

async function closeServer(server: Server): Promise<void> {
  for (const socket of sockets) socket.destroy();
  await new Promise<void>((resolve) => server.close(() => resolve()));
}

afterEach(async () => {
  while (servers.length) await closeServer(servers.pop()!);
  sockets.length = 0;
  connections.length = 0;
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("bridge daemon client", () => {
  test("attaches, receives deliveries, acks on the link, and reconnects", async () => {
    const directory = tempOrchDir();
    writeSettingsFixture(directory, { daemon: { bridge_reconnect_ms: 10 } });
    const socketPath = daemonRuntimeFiles(directory).socket;
    const server = createServer();
    parseConnections(server);
    await listen(server, socketPath);

    const deliveries: BridgeDelivery[] = [];
    const client = createDaemonLink(machineFromProcess(), directory, testServices({ orchDir: directory, settings: null }).settings);
    client.attach("agent-key", (delivery) => deliveries.push(delivery));
    await until("bridge activity", () => connections.length === 1 && connections[0]!.lines.length === 1);
    await until("bridge activity", () => client.attached());
    expect(connections[0]!.lines[0]).toMatchObject({ method: "attach", params: { key: "agent-key" } });

    const first = connections[0]!;
    const deliveryLine = `${JSON.stringify({ kind: "delivery", delivery: { id: "m1", message: { action: "message", text: "hello" } } })}\n`;
    first.socket.write(deliveryLine.slice(0, 12));
    first.socket.write(deliveryLine.slice(12));
    first.socket.write(`${JSON.stringify({ kind: "delivery", delivery: { id: "m2", message: { action: "nope" } } })}\n`);
    await until("bridge activity", () => deliveries.length === 1);
    expect(deliveries[0]).toEqual({ id: "m1", message: { action: "message", text: "hello" } });

    expect(await client.postAck("m1")).toBe(true);
    await until("bridge activity", () => first.lines.length === 2);
    expect(first.lines[1]).toMatchObject({ method: "ack", params: { id: "m1" } });
    expect(connections[0]).toBe(first);

    first.socket.destroy();
    await until("bridge activity", () => connections.length === 2 && connections[1]!.lines.length === 1);
    expect(connections[1]!.lines[0]).toMatchObject({ method: "attach", params: { key: "agent-key" } });

    connections[1]!.socket.destroy();
    client.detach();
    const connectionCount = connections.length;
    await Bun.sleep(40);
    expect(connections).toHaveLength(connectionCount);
  });

  test("a refused attach is re-sent on the same link until orchd accepts it", async () => {
    const directory = tempOrchDir();
    const server = createServer();
    parseConnections(server, 2);
    await listen(server, daemonRuntimeFiles(directory).socket);

    const deliveries: BridgeDelivery[] = [];
    const settings = testServices({ orchDir: directory, settings: { daemon: { bridge_reconnect_ms: 10 } } }).settings;
    const client = createDaemonLink(machineFromProcess(), directory, settings);
    client.attach("agent-key", (delivery) => deliveries.push(delivery));
    await until("bridge activity", () => client.attached());
    expect(connections).toHaveLength(1);
    expect(deliveries).toHaveLength(0);
    const attaches = connections[0]!.lines.filter((line) => line.method === "attach");
    expect(attaches).toHaveLength(3);
    client.detach();
  });

  test("a request orchd refused on its socket is not sent again on its TCP port", async () => {
    const directory = tempOrchDir();
    const refusing = createServer((socket) => {
      sockets.push(socket);
      socket.on("data", () => socket.write(`${JSON.stringify({ kind: "error", id: 1, error: { code: "INVALID_PARAMS", message: "refused" } })}\n`));
    });
    await listen(refusing, daemonRuntimeFiles(directory).socket);
    let tcpRequests = 0;
    const tcp = createServer((socket) => {
      sockets.push(socket);
      tcpRequests += 1;
      socket.on("data", () => socket.write(`${JSON.stringify({ kind: "reply", id: 1, result: { ok: true } })}\n`));
    });
    await new Promise<void>((resolve) => tcp.listen(0, "127.0.0.1", resolve));
    servers.push(tcp);
    const address = tcp.address();
    if (address === null || typeof address === "string") throw new Error("the TCP server has no port");
    writeFileSync(daemonRuntimeFiles(directory).port, JSON.stringify(address.port));

    expect(await reportOnce(directory, "report-prompt", { key: "k", prompt: "p", delivery: null }, 1_000)).toBe(false);
    expect(tcpRequests).toBe(0);
  });

  test("dead endpoints resolve undefined without invoking handlers", async () => {
    const endpoint = join(tempOrchDir(), "missing.sock");
    let lines = 0;
    let closed = 0;
    const link = await openJsonLineLink(endpoint, {
      onLine: () => { lines += 1; },
      onClose: () => { closed += 1; },
    });
    expect(link).toBeUndefined();
    expect(lines).toBe(0);
    expect(closed).toBe(0);
    expect(existsSync(endpoint)).toBe(false);
  });
});
