import { describe, expect, test } from "bun:test";
import { createConnection } from "node:net";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { daemonRuntimeFiles } from "../src/daemon/client/runtime-files.ts";
import { readPortFile } from "../src/daemon/client/socket.ts";
import { envelopeReader, type HttpExchange } from "../src/daemon/server/http-envelope.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { eventLogId } from "../src/daemon/server/replay.ts";
import { attachedLink, pushToLink, LinkDetachedError } from "../src/control/agent-links.ts";
import { placeHere } from "../src/process-place.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { BRIDGE_DELIVERY, type BridgeDelivery } from "../src/protocol/bridge.ts";
import { isRecord } from "../src/json.ts";
import { seedStatus } from "./helpers/presence.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { CallerCredential } from "../src/protocol/shapes/caller.ts";
import type { RpcServer, RpcServerOptions } from "../src/types/daemon.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { hostIdentity } from "../src/hosts/identity.ts";
import { renderEventLine } from "../src/notify/monitor.ts";
import { encodeLine, encodeRequest, parseRpcLine, parseRequest } from "../src/protocol/codec.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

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
    server = await startRpcServer(dir, handlers(), { logger: recordingLogger().logger, monitor });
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

function watchedEvent(caller: CallerCredential, newState: "working" | "done" = "done"): NotifyEvent {
  if (caller.launch === null) throw new Error("watcher has no launch id");
  return {
    type: "transition", key: mintAgentId(), ts: new Date().toISOString(),
    agent: "claude", tab: null, model: null, host: hostIdentity(),
    spawnedBy: caller.launch, oldState: "idle", newState,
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

  test("opens one exchange and counts each body line as owed", () => {
    const reader = recordedReader(null);
    for (const line of ["POST /rpc HTTP/1.1\r", "Content-Length: 9\r", "\r", "{a}", "", "{b}"]) reader.read(line);
    expect(reader.written).toEqual([ACCEPTED]);
    expect(reader.lines).toEqual(["{a}", "{b}"]);
    expect(reader.exchanges).toEqual([{ unread: 0, owed: 2, ends: "answered" }]);
    expect(reader.ended()).toBe(0);
  });

  test("rejects a body line beyond Content-Length without dispatch", () => {
    const reader = recordedReader(null);
    reader.chunk('POST /rpc HTTP/1.1\r\nContent-Length: 1\r\n\r\n{"id":1}\n');
    expect(reader.lines).toEqual([]);
    expect(reader.written).toEqual(["HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"]);
    expect(reader.ended()).toBe(1);
  });

  test("accumulates chunks and dispatches the final line without a newline", () => {
    const reader = recordedReader(null);
    const body = '{"text":"é"}';
    const request = Buffer.from(post("/rpc", body));
    for (const byte of request) reader.chunk(Uint8Array.of(byte));
    expect(reader.lines).toEqual([body]);
    expect(reader.written).toEqual([ACCEPTED]);
  });

  test("does not dispatch a partial body when its peer stops sending", () => {
    const reader = recordedReader(null);
    reader.chunk('POST /rpc HTTP/1.1\r\nContent-Length: 20\r\n\r\n{"id":1}');
    expect(reader.lines).toEqual([]);
    expect(reader.written).toEqual([]);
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

  test.each([0, 2])("a watch without since answers the newest sequence after %i events", async (count) => {
    await withServer(false, async (dir, server) => {
      const caller = watcher(dir);
      for (let index = 0; index < count; index++) server.emit(watchedEvent(caller));
      const body = `${JSON.stringify({ id: 1, method: "watch", params: { caller } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/rpc", body));
      expect(response).toBe(`${ACCEPTED}${JSON.stringify({ kind: "reply", id: 1, result: { watching: true, place: { seq: count, log: eventLogId(dir) } } })}\n`);
    });
  });

  test("a /next watch answers, filters scope and state, then ends at its first monitor line", async () => {
    const monitor = { ...SETTINGS_DEFAULTS.monitor, on: ["done"] satisfies "done"[] };
    await withServer(false, async (dir, server) => {
      const caller = watcher(dir);
      const own = { ...watchedEvent(caller), space: "watch-space" };
      const outside = { ...own, key: mintAgentId(), spawnedBy: mintAgentId() };
      const working = watchedEvent(caller, "working");
      const body = `${JSON.stringify({ id: 1, method: "watch", params: { caller } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", body), () => {
        expect(server.watching(caller.launch ?? "")).toBe(true);
        server.emit(outside);
        server.emit(working);
        server.emit(own);
        server.emit(own);
      });
      expect(response).toBe(`${ACCEPTED}${JSON.stringify({ kind: "reply", id: 1, result: { watching: true, place: { seq: 0, log: eventLogId(dir) } } })}\n${JSON.stringify({ kind: "monitor", seq: 3, line: renderEventLine(own, own.space, monitor.summary_chars) })}\n`);
    }, () => monitor);
  });

  test("an unresolved watcher matches nothing until its caller registers", async () => {
    await withServer(false, async (dir, server) => {
      const caller: CallerCredential = { launch: mintAgentId(), session: null, pid: process.pid };
      const own = watchedEvent(caller);
      const body = `${JSON.stringify({ id: 1, method: "watch", params: { caller } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", body), () => {
        server.emit(own);
        if (caller.launch === null) throw new Error("watcher has no launch id");
        seedStatus(dir, caller.launch, { agent: "claude", pid: process.pid, state: "working" });
        server.emit(own);
      });
      expect(response).toBe(`${ACCEPTED}${JSON.stringify({ kind: "reply", id: 1, result: { watching: true, place: { seq: 0, log: eventLogId(dir) } } })}\n${JSON.stringify({ kind: "monitor", seq: 2, line: renderEventLine(own, null, SETTINGS_DEFAULTS.monitor.summary_chars) })}\n`);
    });
  });

  test("a watch with since replays only the first matching monitor event after its answer", async () => {
    const monitor = { ...SETTINGS_DEFAULTS.monitor, on: ["done"] satisfies "done"[] };
    await withServer(false, async (dir, server) => {
      const caller = watcher(dir);
      const old = watchedEvent(caller);
      const own = watchedEvent(caller);
      server.emit(old);
      server.emit({ ...own, spawnedBy: mintAgentId() });
      server.emit(watchedEvent(caller, "working"));
      server.emit(own);
      server.emit(own);
      const body = `${JSON.stringify({ id: 1, method: "watch", params: { caller, place: { seq: 1, log: eventLogId(dir) } } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", body));
      expect(response).toBe(`${ACCEPTED}${JSON.stringify({ kind: "reply", id: 1, result: { watching: true, place: { seq: 5, log: eventLogId(dir) } } })}\n${JSON.stringify({ kind: "monitor", seq: 4, line: renderEventLine(own, null, monitor.summary_chars) })}\n`);
    }, () => monitor);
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
        socket.on("connect", () => socket.write(get("/monitor", [`Orch-Caller: ${JSON.stringify(caller)}`])));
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

  test("answers one request line and ends the response", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/rpc", '{"id":1,"method":"ack","params":{"id":"a"}}\n'));
      expect(response).toBe(`${ACCEPTED}{"kind":"reply","id":1,"result":{"ok":true}}\n`);
    });
  });

  test("answers a 400 for an overlong body without invoking its request", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, 'POST /rpc HTTP/1.1\r\nContent-Length: 1\r\n\r\n{"id":1,"method":"ack","params":{"id":"a"}}\n');
      expect(response).toBe("HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\nConnection: close\r\n\r\n");
    });
  });

  test("answers a final request line without a newline", async () => {
    await withServer(false, async (dir) => {
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/rpc", '{"id":1,"method":"ack","params":{"id":"a"}}'));
      expect(response).toBe(`${ACCEPTED}{"kind":"reply","id":1,"result":{"ok":true}}\n`);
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
      expect(answers).toContainEqual({ kind: "reply", id: 1, result: { ok: true } });
      expect(answers).toContainEqual({ kind: "error", id: 2, error: { code: "HANDLER_ERROR", message: "rpc handler not stubbed" } });
      expect(response).toContain('{"kind":"error","id":3,"error":{"code":"INVALID_PARAMS"');
      expect(answers).toContainEqual({ kind: "error", id: null, error: { code: "INVALID_REQUEST", message: "Malformed JSON request" } });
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
          const agent = placeHere(dir, attached);
          const stale = attachedLink(agent);
          pushToLink(agent, first);
          expect(attachedLink(agent)).toBeNull();
          expect(() => stale?.abort?.()).toThrow(LinkDetachedError);
          expect(() => pushToLink(agent, second)).toThrow(LinkDetachedError);
        },
      });
      const attach = `${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", attach));
      expect(response).toBe(`${ACCEPTED}{"kind":"reply","id":1,"result":{"attached":true,"open":2}}\n${JSON.stringify({ kind: "delivery", delivery: first })}\n`);
    } finally {
      if (server) await server.close();
      if (original === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = original;
      removeTempDir(dir);
    }
  });

  test("a newer /next ends the old response and receives the delivery", async () => {
    const dir = tempOrchDir("orch-rpc-http-replace-");
    let server: RpcServer | undefined;
    try {
      const key = mintAgentId();
      seedStatus(dir, key, { agent: "claude", pid: process.pid, state: "working" });
      let attaches = 0;
      const delivery: BridgeDelivery = { id: "new-link", message: { action: "steer", text: "new" } };
      server = await startRpcServer(dir, stubRpcHandlers({ attach: () => ({ attached: true, open: 0 }) }), {
        logger: recordingLogger().logger,
        onBridgeAttached: (attached) => {
          attaches += 1;
          if (attaches === 2) pushToLink(placeHere(dir, attached), delivery);
        },
      });
      const request = post("/next", `${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`);
      const endpoint = daemonRuntimeFiles(dir).socket;
      let next: Promise<string> | undefined;
      const first = await exchange(endpoint, request, () => { next = exchange(endpoint, request); });
      expect(first).toBe(`${ACCEPTED}{"kind":"reply","id":1,"result":{"attached":true,"open":0}}\n`);
      if (next === undefined) throw new Error("second next did not start");
      expect(await next).toBe(`${ACCEPTED}{"kind":"reply","id":1,"result":{"attached":true,"open":0}}\n${JSON.stringify({ kind: "delivery", delivery })}\n`);
    } finally {
      if (server) await server.close();
      removeTempDir(dir);
    }
  });

  test("a Claude link abort writes an ephemeral delivery to its socket", async () => {
    const dir = tempOrchDir("orch-rpc-http-abort-");
    let server: RpcServer | undefined;
    try {
      const key = mintAgentId();
      seedStatus(dir, key, { agent: "claude", pid: process.pid, state: "working" });
      server = await startRpcServer(dir, stubRpcHandlers({ attach: () => ({ attached: true, open: 0 }) }), {
        logger: recordingLogger().logger,
        onBridgeAttached: (attached) => {
          const abort = attachedLink(placeHere(dir, attached))?.abort;
          if (abort == null) throw new Error("Claude link has no abort");
          abort();
        },
      });
      const body = `${JSON.stringify({ id: 1, method: "attach", params: { key } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", body));
      expect(response).toStartWith(`${ACCEPTED}{"kind":"reply","id":1,"result":{"attached":true,"open":0}}\n`);
      const line = response.slice(ACCEPTED.length).trim().split("\n")[1];
      if (line === undefined) throw new Error("no abort delivery");
      const parsed: unknown = JSON.parse(line);
      if (!isRecord(parsed)) throw new Error("invalid abort delivery");
      const delivery = BRIDGE_DELIVERY.safeParse(parsed.delivery);
      if (!delivery.success) throw new Error("invalid abort delivery");
      expect(delivery.data.id).not.toBe("");
      expect(delivery.data.message).toEqual({ action: "abort" });
    } finally {
      if (server) await server.close();
      removeTempDir(dir);
    }
  });

  test("a /next response ends at once when the attach is refused", async () => {
    await withServer(false, async (dir) => {
      const attach = `${JSON.stringify({ id: 1, method: "attach", params: { key: mintAgentId() } })}\n`;
      const response = await exchange(daemonRuntimeFiles(dir).socket, post("/next", attach));
      expect(response).toStartWith(`${ACCEPTED}{"kind":"error","id":1,"error":{"code":"UNKNOWN_AGENT"`);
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
      expect(await exchange(port, post("/rpc", body, [`Authorization: Bearer ${token}`]))).toBe(`${ACCEPTED}{"kind":"reply","id":1,"result":{"ok":true}}\n`);
    });
  });
});
