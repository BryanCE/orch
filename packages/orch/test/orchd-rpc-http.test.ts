import { describe, expect, test } from "bun:test";
import { createConnection } from "node:net";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { daemonRuntimeFiles } from "../src/daemon/client/runtime-files.ts";
import { readPortFile } from "../src/daemon/client/socket.ts";
import { envelopeReader, type HttpExchange } from "../src/daemon/server/http-envelope.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { pushToLink } from "../src/control/agent-links.ts";
import { placeHere } from "../src/process-place.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import type { BridgeDelivery } from "../src/shared/bridge-message.ts";
import { seedStatus } from "./helpers/presence.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { RpcServer } from "../src/types/daemon.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const ACCEPTED = "HTTP/1.1 200 OK\r\nContent-Type: application/x-ndjson\r\nConnection: close\r\n\r\n";

function post(path: string, body: string, headers: readonly string[] = []): string {
  return [`POST ${path} HTTP/1.1`, "Host: orchd", `Content-Length: ${Buffer.byteLength(body)}`, ...headers, "", body].join("\r\n");
}

/** Everything the server wrote before it ended the connection. */
function exchange(endpoint: string | number, request: string): Promise<string> {
  return new Promise((resolve, reject) => {
    const socket = typeof endpoint === "string" ? createConnection(endpoint) : createConnection({ host: "127.0.0.1", port: endpoint });
    let response = "";
    socket.setEncoding("utf8");
    socket.on("connect", () => socket.write(request));
    socket.on("data", (chunk: string) => { response += chunk; });
    socket.on("end", () => { socket.destroy(); resolve(response); });
    socket.on("error", reject);
  });
}

function handlers() {
  return stubRpcHandlers({ ack: () => ({ ok: true }) });
}

async function withServer(occupySocket: boolean, run: (dir: OrchDir, server: RpcServer) => Promise<void>): Promise<void> {
  const dir = tempOrchDir("orch-rpc-http-");
  let server: RpcServer | undefined;
  try {
    if (occupySocket) writeFileSync(join(dir, "orchd.sock"), "occupied");
    server = await startRpcServer(dir, handlers(), { logger: recordingLogger().logger });
    await run(dir, server);
  } finally {
    if (server) await server.close();
    removeTempDir(dir);
  }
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
  return { read, written, lines, exchanges, ended: () => ended };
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

  test("opens one exchange and counts each body line as owed", () => {
    const reader = recordedReader(null);
    for (const line of ["POST /rpc HTTP/1.1\r", "Content-Length: 8\r", "\r", "{a}", "", "{b}"]) reader.read(line);
    expect(reader.written).toEqual([ACCEPTED]);
    expect(reader.lines).toEqual(["{a}", "{b}"]);
    expect(reader.exchanges).toEqual([{ unread: -1, owed: 2, ends: "answered" }]);
    expect(reader.ended()).toBe(0);
  });

  test("ends an /rpc exchange that has no body", () => {
    const reader = recordedReader(null);
    for (const line of ["POST /rpc HTTP/1.1", "Content-Length: 0", ""]) reader.read(line);
    expect(reader.written).toEqual([ACCEPTED]);
    expect(reader.ended()).toBe(1);
  });

  test("keeps a /next exchange open after its body", () => {
    const reader = recordedReader(null);
    for (const line of ["POST /next HTTP/1.1", "Content-Length: 4", "", "{a}"]) reader.read(line);
    expect(reader.exchanges).toEqual([{ unread: 0, owed: 1, ends: "delivered" }]);
    expect(reader.ended()).toBe(0);
  });

  test.each([
    ["an unknown path", ["POST /other HTTP/1.1"], "404 Not Found"],
    ["a method that is not POST", ["GET /rpc HTTP/1.1"], "405 Method Not Allowed"],
    ["a request with no length", ["POST /rpc HTTP/1.1", "Host: orchd", ""], "411 Length Required"],
    ["a length that is not a number", ["POST /rpc HTTP/1.1", "Content-Length: many", ""], "411 Length Required"],
  ])("refuses %s", (_name, request, status) => {
    const reader = recordedReader(null);
    for (const line of request) reader.read(line);
    expect(reader.written).toEqual([`HTTP/1.1 ${status}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n`]);
    expect(reader.ended()).toBe(1);
    expect(reader.lines).toEqual([]);
  });

  test("refuses an exchange without the token where one is required", () => {
    const reader = recordedReader("secret");
    for (const line of ["POST /rpc HTTP/1.1", "Content-Length: 4", "Authorization: Bearer wrong", "", "{a}"]) reader.read(line);
    expect(reader.written).toEqual(["HTTP/1.1 401 Unauthorized\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"]);
    expect(reader.lines).toEqual([]);
  });

  test("accepts an exchange that carries the required token", () => {
    const reader = recordedReader("secret");
    for (const line of ["POST /rpc HTTP/1.1", "Content-Length: 4", "authorization: bearer secret", "", "{a}"]) reader.read(line);
    expect(reader.written).toEqual([ACCEPTED]);
    expect(reader.lines).toEqual(["{a}"]);
  });
});

describe("orchd RPC over HTTP", () => {
  test("answers one request line and ends the response", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/rpc", '{"id":1,"method":"ack","params":{"id":"a"}}\n'));
      expect(response).toBe(`${ACCEPTED}{"id":1,"result":{"ok":true}}\n`);
    });
  });

  test("answers every line of a body: a reply, a handler error, bad params and bad JSON", async () => {
    await withServer(false, async (dir) => {
      const body = [
        '{"id":1,"method":"ack","params":{"id":"a"}}',
        '{"id":2,"method":"status","params":{"caller":null}}',
        '{"id":3,"method":"ack","params":{}}',
        "not json",
        "",
      ].join("\n");
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/rpc", body));
      const answers = response.slice(ACCEPTED.length).trimEnd().split("\n").map((line): unknown => JSON.parse(line));
      expect(answers).toHaveLength(4);
      expect(answers).toContainEqual({ id: 1, result: { ok: true } });
      expect(answers).toContainEqual({ id: 2, error: { code: "HANDLER_ERROR", message: "rpc handler not stubbed" } });
      expect(response).toContain('{"id":3,"error":{"code":"INVALID_PARAMS"');
      expect(answers).toContainEqual({ id: null, error: { code: "INVALID_REQUEST", message: "Malformed JSON request" } });
    });
  });

  test("a /next response carries the attach answer, then ends at the first delivery", async () => {
    const dir = tempOrchDir("orch-rpc-http-");
    const original = process.env.ORCH_DIR;
    process.env.ORCH_DIR = dir;
    let server: RpcServer | undefined;
    try {
      const key = mintAgentId();
      seedStatus(dir, key, { agent: "claude", pid: process.pid, state: "working" });
      const first: BridgeDelivery = { id: "row-1", message: { action: "dispatch", text: "one" } };
      const second: BridgeDelivery = { id: "row-2", message: { action: "steer", text: "two" } };
      server = await startRpcServer(dir, stubRpcHandlers({ attach: () => ({ attached: true, open: 2 }) }), {
        logger: recordingLogger().logger,
        onBridgeAttached: (attached) => {
          pushToLink(placeHere(dir, attached), first);
          pushToLink(placeHere(dir, attached), second);
        },
      });
      const attach = `${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", attach));
      expect(response).toBe(`${ACCEPTED}{"id":1,"result":{"attached":true,"open":2}}\n${JSON.stringify({ delivery: first })}\n`);
    } finally {
      if (server) await server.close();
      if (original === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = original;
      removeTempDir(dir);
    }
  });

  test("a /next response ends at once when the attach is refused", async () => {
    await withServer(false, async (dir) => {
      const attach = `${JSON.stringify({ id: 1, method: "attach", params: { key: mintAgentId() } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", attach));
      expect(response).toStartWith(`${ACCEPTED}{"id":1,"error":{"code":"UNKNOWN_AGENT"`);
    });
  });

  test("requires the daemon token on the TCP transport", async () => {
    await withServer(true, async (dir, server) => {
      expect(server.transport).toBe("tcp");
      const port = readPortFile(dir);
      if (port === undefined) throw new Error("no port file");
      const body = '{"id":1,"method":"ack","params":{"id":"a"}}\n';
      expect(await exchange(port, post("/rpc", body))).toBe("HTTP/1.1 401 Unauthorized\r\nContent-Length: 0\r\nConnection: close\r\n\r\n");
      const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
      expect(await exchange(port, post("/rpc", body, [`Authorization: Bearer ${token}`]))).toBe(`${ACCEPTED}{"id":1,"result":{"ok":true}}\n`);
    });
  });
});
