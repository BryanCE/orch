import { describe, expect, test } from "bun:test";
import { createConnection } from "node:net";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { daemonRuntimeFiles } from "../src/daemon/client/runtime-files.ts";
import { readPortFile } from "../src/daemon/client/socket.ts";
import { envelopeReader, type HttpExchange } from "../src/daemon/server/http-envelope.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { isRecord } from "../src/json.ts";
import { seedStatus } from "./helpers/presence.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { CallerCredential } from "../src/protocol/shapes/caller.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import type { RpcServer, RpcServerOptions } from "../src/types/daemon.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { encodeLine, encodeRequest, parseRpcLine, parseRequest } from "../src/protocol/codec.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";

const ACCEPTED = "HTTP/1.1 200 OK\r\nContent-Type: application/x-ndjson\r\nConnection: close\r\n\r\n";

function post(path: string, body: string, headers: readonly string[] = []): string {
  return [`POST ${path} HTTP/1.1`, "Host: orchd", `Content-Length: ${Buffer.byteLength(body)}`, ...headers, "", body].join("\r\n");
}

function get(path: string, headers: readonly string[] = []): string {
  return [`GET ${path} HTTP/1.1`, "Host: orchd", ...headers, "", ""].join("\r\n");
}

/** Everything the server wrote before it ended the connection. */
function exchange(endpoint: string | number, request: string, onAnswer?: () => void): Promise<string> {
  return new Promise((resolve, reject) => {
    const socket = typeof endpoint === "string" ? createConnection(endpoint) : createConnection({ host: "127.0.0.1", port: endpoint });
    let response = "";
    socket.setEncoding("utf8");
    socket.on("connect", () => socket.write(request));
    socket.on("data", (chunk: string) => {
      response += chunk;
      if (onAnswer !== undefined && response.slice(ACCEPTED.length).includes("\n")) {
        const notify = onAnswer;
        onAnswer = undefined;
        notify();
      }
    });
    socket.on("end", () => { socket.destroy(); resolve(response); });
    socket.on("error", reject);
  });
}

function handlers() {
  return stubRpcHandlers({ ack: () => ({ ok: true }) });
}

async function withServer(occupySocket: boolean, run: (dir: OrchDir, server: RpcServer) => Promise<void>, monitor?: RpcServerOptions["monitor"]): Promise<void> {
  const dir = tempOrchDir("orch-rpc-http-");
  let server: RpcServer | undefined;
  try {
    if (occupySocket) writeFileSync(join(dir, "orchd.sock"), "occupied");
    server = await startRpcServer(TEST_HERE, dir, handlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger, monitor }, (name) => process.env[name]);
    await run(dir, server);
  } finally {
    if (server) await server.close();
    removeTempDir(dir);
  }
}

function watcher(dir: OrchDir): CallerCredential {
  const key = mintAgentId();
  seedStatus(dir, key, { agent: "claude", pid: process.pid, state: "working" });
  return { launch: key, session: null, pid: process.pid };
}

function watchedEvent(caller: CallerCredential): NotifyEvent {
  if (caller.launch === null) throw new Error("watcher has no launch id");
  return {
    type: "transition", key: mintAgentId(), ts: new Date().toISOString(),
    agent: "claude", tab: null, model: null, host: TEST_HOST,
    spawnedBy: caller.launch, oldState: "idle", newState: "done",
  };
}

function recordedReader(token: string | null) {
  const written: string[] = [];
  const lines: string[] = [];
  const exchanges: HttpExchange[] = [];
  let ended = 0;
  const read = envelopeReader(
    { write: (text) => written.push(text), end: () => { ended += 1; } },
    { token, onExchange: (opened) => exchanges.push(opened), onLine: (line) => lines.push(line) },
  );
  return { read: (line: string) => read(`${line}\n`), chunk: read, written, lines, exchanges, ended: () => ended };
}

describe("the HTTP envelope reader", () => {
  test("passes bare JSON lines through and writes nothing", () => {
    const reader = recordedReader(null);
    reader.read('{"id":1,"method":"ack","params":{"id":"a"}}');
    reader.read('{"id":2,"method":"ack","params":{"id":"b"}}');
    expect(reader.lines).toHaveLength(2);
    expect(reader.written).toEqual([]);
    expect(reader.exchanges).toEqual([]);
  });

});

describe("orchd RPC over HTTP", () => {
  test("a request line for a method with no params parses with its id", () => {
    expect(parseRequest(encodeRequest(1, "daemon-status", undefined).trim())).toEqual({ id: 1, method: "daemon-status", params: undefined });
  });

  test("watch wire requests and monitor lines round trip with strict shapes", () => {
    const caller: CallerCredential = { launch: mintAgentId(), session: null, pid: process.pid };
    expect(parseRequest(JSON.stringify({ id: 1, method: "watch", params: { caller, place: { seq: 2, log: "log-a" } } })))
      .toEqual({ id: 1, method: "watch", params: { caller, place: { seq: 2, log: "log-a" } } });
    const encoded = encodeLine({ kind: "monitor", seq: 3, line: "worker done" });
    expect(encoded).toBe('{"kind":"monitor","seq":3,"line":"worker done"}\n');
    const parsed: unknown = JSON.parse(encoded);
    expect(parseRpcLine(parsed)).toEqual({ kind: "monitor", seq: 3, line: "worker done" });
    expect(parseRpcLine({ kind: "monitor", seq: 1.5, line: "bad" })).toBeNull();
    expect(parseRpcLine({ kind: "monitor", seq: 1, line: null })).toBeNull();
  });

  test("calls a method at its OpenAPI path and returns JSON", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/deliveries/a-delivery/ack", "{}"));
      expect(response).toStartWith("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n");
      expect(JSON.parse(response.slice(response.indexOf("\r\n\r\n") + 4))).toEqual({ ok: true });
    });
  });

  test("returns 404 for an unknown REST path", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, get("/no/such/path"));
      expect(response).toStartWith("HTTP/1.1 404 Not Found\r\n");
    });
  });

  test("returns 405 when a REST path is called with the wrong verb", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/daemon/status", "{}"));
      expect(response).toStartWith("HTTP/1.1 405 Method Not Allowed\r\n");
    });
  });

  test("returns a typed invalid-params error for a call", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, get("/self", ["Orch-Caller: 42"]));
      expect(response).toStartWith("HTTP/1.1 400 Bad Request\r\nContent-Type: application/json\r\n");
      const body: unknown = JSON.parse(response.slice(response.indexOf("\r\n\r\n") + 4));
      expect(isRecord(body)).toBe(true);
      if (isRecord(body)) expect(body.code).toBe("INVALID_PARAMS");
    });
  });

  test("streams a watch reply as NDJSON at its OpenAPI path", async () => {
    const monitor = { ...SETTINGS_DEFAULTS.monitor, on: ["done"] satisfies "done"[] };
    await withServer(false, async (dir, server) => {
      const caller = watcher(dir);
      const response = await new Promise<string>((resolve, reject) => {
        const socket = createConnection(daemonRuntimeFiles(dir).socket);
        let received = "";
        let answered = false;
        socket.setEncoding("utf8");
        socket.on("connect", () => socket.write(post("/monitor", "{}", [`Orch-Caller: ${JSON.stringify(caller)}`])));
        socket.on("data", (chunk: string) => {
          received += chunk;
          const boundary = received.indexOf("\r\n\r\n");
          if (boundary < 0) return;
          const lines = received.slice(boundary + 4).split("\n").filter((line) => line !== "");
          if (!answered && lines.length > 0) {
            answered = true;
            server.emit(watchedEvent(caller));
          }
          if (lines.length > 1) {
            socket.destroy();
            resolve(received);
          }
        });
        socket.on("error", reject);
      });
      expect(response).toStartWith(ACCEPTED);
      const lines = response.slice(ACCEPTED.length).split("\n").filter((line) => line !== "");
      const first: unknown = JSON.parse(lines[0] ?? "null");
      expect(isRecord(first)).toBe(true);
      if (isRecord(first)) {
        expect(first.kind).toBe("reply");
        expect(first.id).toBe(1);
      }
    }, () => monitor);
  });

  test("requires the daemon token on the TCP transport", async () => {
    await withServer(true, async (dir, server) => {
      expect(server.transport).toBe("tcp");
      const port = readPortFile(dir);
      if (port === undefined) throw new Error("no port file");
      expect(await exchange(port, post("/deliveries/a-delivery/ack", "{}"))).toStartWith("HTTP/1.1 401 Unauthorized\r\n");
      const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
      expect(await exchange(port, post("/deliveries/a-delivery/ack", "{}", [`Authorization: Bearer ${token}`]))).toStartWith("HTTP/1.1 200 OK\r\n");
    });
  });
});
