import { machineFromProcess } from "../src/machine.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { createConnection } from "node:net";
import { existsSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { provenDaemonPid, terminateDaemon } from "../src/daemon/client/process";
import { acquireDaemonLock } from "../src/daemon/server/ownership.ts";
import { daemonRuntimeFiles } from "../src/daemon/client/runtime-files";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { DaemonAbsentError, DaemonUnreachableError } from "../src/daemon/client/wire.ts";
import { eventLogId } from "../src/daemon/server/replay.ts";
import { daemonResult } from "../src/protocol/methods.ts";
import { rpcCall, subscribeEvents } from "../src/daemon/client/rpc.ts";
import { openJsonLineLink, readPortFile, type JsonLineLink } from "../src/daemon/client/socket.ts";
import { startRpcServer } from "../src/daemon/server/rpc.ts";
import { rpcRegisterSession, starvedDaemonRefusal } from "../src/daemon/client/reach.ts";
import { endAgent, ensureHarness, insertAgent, isLiveAgentIdentity } from "../src/store/agent-rows.ts";
import { orm } from "../src/store/connection.ts";
import { outboxMessageState, selectOutboxMessage, selectPendingOutbox } from "../src/store/outbox-rows.ts";
import { acquireLease, releaseLease } from "../src/store/lease-rows.ts";
import { processStartToken } from "../src/process-identity.ts";
import { removeTempDir, tempOrchDir as makeTempOrchDir } from "./helpers/tempdir.ts";
import { seedStatus } from "./helpers/presence.ts";
import { UNBRIDGED_ADAPTER, operatorCaller, seedAgent, seedLiveProcess } from "./helpers/agent.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { testServices } from "./helpers/services.ts";
import { daemonStatusFixture, stubRpcHandlers } from "./helpers/rpc-handlers.ts";
import { recordingLogger } from "./helpers/logger.ts";
import type { RpcHandlers, RpcServer } from "../src/types/daemon.ts";
import type { OrchDir } from "../src/types/core.ts";
import { sql } from "drizzle-orm";
import { isRecord } from "../src/util.ts";
import { hostOs } from "../src/host.ts";
import { agentLocation } from "../src/store/interval-rows.ts";
import { listTasks } from "../src/queue.ts";

import { row } from "./helpers/rows.ts";
import { rejection } from "./helpers/rejection.ts";
import { TEST_HERE, TEST_HOST } from "./helpers/host.ts";
import { TEST_BOOT } from "./helpers/daemon-state.ts";
const dirs: OrchDir[] = [];
const servers: RpcServer[] = [];

type RpcEvent = Parameters<RpcServer["emit"]>[0];
type TransitionEvent = Extract<RpcEvent, { type: "transition" }>;

function transitionEvent(overrides: Partial<TransitionEvent> = {}): TransitionEvent {
  return { host: TEST_HOST,
    type: "transition",
    key: "event",
    ts: new Date(0).toISOString(),
    agent: "agent",
    tab: "tab",
    model: "model",
    oldState: "idle",
    newState: "working",
    ...overrides,
  };
}

function tempOrchDir(prefix = "orch-rpc-"): OrchDir {
  const dir = makeTempOrchDir(prefix);
  dirs.push(dir);
  return dir;
}

/** A handler that never responds — the shape a starved daemon presents to the CLI. */
function neverAnswers(): Promise<never> {
  return new Promise(() => undefined);
}

async function waitForLine(lines: string[], index: number): Promise<void> {
  const deadline = Date.now() + 2_000;
  while (lines.length <= index && Date.now() < deadline) await Bun.sleep(5);
  if (lines.length <= index) throw new Error("timed out waiting for RPC line");
}

async function tcpHello(server: RpcServer, params?: unknown): Promise<Record<string, unknown>> {
  const endpoint = server.tcpEndpoint;
  if (!endpoint) throw new Error("TCP endpoint was not bound");
  const port = Number(endpoint.slice(endpoint.lastIndexOf(":") + 1));
  return new Promise<Record<string, unknown>>((resolve, reject) => {
    const socket = createConnection({ host: "127.0.0.1", port });
    let data = "";
    socket.setEncoding("utf8");
    socket.on("data", (chunk: string) => {
      data += chunk;
      const newline = data.indexOf("\n");
      if (newline < 0) return;
      socket.destroy();
      const parsed: unknown = JSON.parse(data.slice(0, newline));
      if (!isRecord(parsed)) {
        reject(new Error("TCP hello returned a non-object"));
        return;
      }
      resolve(parsed);
    });
    socket.once("error", reject);
    socket.once("connect", () => socket.write(`${JSON.stringify({ id: 1, method: "register-session", params })}\n`));
  });
}

async function start(dir: OrchDir, handlers: RpcHandlers = stubRpcHandlers({
  ack: (_params) => ({ ok: true }),
  "subscribe-events": (_params, emit) => {
    setTimeout(() => emit(transitionEvent({ key: "pushed" })), 5);
    return { subscribed: true, place: { seq: 0, log: eventLogId(dir, Date.now(), TEST_BOOT.codeHash) } };
  },
})): Promise<RpcServer> {
  const server = await startRpcServer(TEST_HERE, dir, handlers, { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]);
  servers.push(server);
  return server;
}

interface FakeBridge {
  link: JsonLineLink;
  attached: Promise<Record<string, unknown>>;
  delivery: Promise<{ id: string; message: Record<string, unknown> }>;
}

async function fakeBridge(dir: OrchDir, key: string): Promise<FakeBridge> {
  const endpoint = existsSync(daemonRuntimeFiles(dir).socket) ? daemonRuntimeFiles(dir).socket : readPortFile(dir);
  if (endpoint === undefined) throw new Error("daemon endpoint is unavailable");
  let resolveDelivery: ((delivery: { id: string; message: Record<string, unknown> }) => void) | undefined;
  const delivery = new Promise<{ id: string; message: Record<string, unknown> }>((resolve) => { resolveDelivery = resolve; });
  let resolveAttach: ((result: Record<string, unknown>) => void) | undefined;
  const attached = new Promise<Record<string, unknown>>((resolve) => { resolveAttach = resolve; });
  const link = await openJsonLineLink(endpoint, {
    onLine: (line) => {
      if (line.kind === "reply" && line.id === 1 && isRecord(line.result)) resolveAttach?.(line.result);
      if (line.kind === "delivery" && isRecord(line.delivery.message)) {
        resolveDelivery?.({ id: line.delivery.id, message: line.delivery.message });
      }
    },
    onClose: () => undefined,
  });
  if (link === undefined) throw new Error("bridge could not connect");
  link.request(1, "attach", { key });
  await attached;
  return { link, attached, delivery };
}

async function startRealDaemon(dir: OrchDir, settings: Record<string, unknown>): Promise<() => Promise<void>> {
  const discovery = tempOrchDir();
  const previousDir = process.env.ORCH_DIR;
  const previousDiscovery = process.env.ORCH_DAEMON_DISCOVERY_DIR;
  const previousEntrypoint = process.env.ORCHD_ENTRYPOINT;
  process.env.ORCH_DIR = dir;
  process.env.ORCH_DAEMON_DISCOVERY_DIR = discovery;
  process.env.ORCHD_ENTRYPOINT = join(import.meta.dir, "../src/daemon/server/orchd.ts");
  writeSettingsFixture(dir, settings);
  await rpcRegisterSession(machineFromProcess(), dir, testServices({ orchDir: dir, settings }).logger, SETTINGS_DEFAULTS.daemon.request_timeout_ms);
  return async () => {
    const pid = provenDaemonPid(dir, (name) => process.env[name]);
    if (pid !== undefined && pid !== process.pid) await terminateDaemon(pid, 5_000, 50);
    if (previousDir === undefined) delete process.env.ORCH_DIR;
    else process.env.ORCH_DIR = previousDir;
    if (previousDiscovery === undefined) delete process.env.ORCH_DAEMON_DISCOVERY_DIR;
    else process.env.ORCH_DAEMON_DISCOVERY_DIR = previousDiscovery;
    if (previousEntrypoint === undefined) delete process.env.ORCHD_ENTRYPOINT;
    else process.env.ORCHD_ENTRYPOINT = previousEntrypoint;
  };
}

afterEach(async () => {
  while (servers.length) await servers.pop()!.close();
  while (dirs.length) removeTempDir(dirs.pop()!);
});

describe("daemon RPC", () => {
  test("rejects a hello response with a malformed optional field", () => {
    expect(() => daemonResult("register-session", {
      id: "session-id",
      label: "session",
      kind: "session",
      unleased: [],
      registrationWarning: 42,
    })).toThrow("orchd answered a result that is not its schema");
  });

  test("hello translates an absent daemon instead of reading a missing token", async () => {
    const dir = tempOrchDir();
    const previousEntrypoint = process.env.ORCHD_ENTRYPOINT;
    const failingEntrypoint = join(dir, "daemon-fails.js");
    writeFileSync(failingEntrypoint, "process.exit(0);\n");
    process.env.ORCHD_ENTRYPOINT = failingEntrypoint;
    expect(existsSync(daemonRuntimeFiles(dir).token)).toBe(false);
    try {
      const failure = await rejection(rpcRegisterSession(machineFromProcess(), dir, testServices({ orchDir: dir }).logger, SETTINGS_DEFAULTS.daemon.request_timeout_ms));
      expect(failure.message).toContain("orch daemon unavailable");
      expect(failure.message).not.toContain("ENOENT");
    } finally {
      if (previousEntrypoint === undefined) delete process.env.ORCHD_ENTRYPOINT;
      else process.env.ORCHD_ENTRYPOINT = previousEntrypoint;
    }
  }, 15_000);

  test("an unreachable agent yields a boundary answer, and the outbox is not left pending", async () => {
    const dir = tempOrchDir();
    const discovery = tempOrchDir();
    const previousDir = process.env.ORCH_DIR;
    const previousDiscovery = process.env.ORCH_DAEMON_DISCOVERY_DIR;
    const previousEntrypoint = process.env.ORCHD_ENTRYPOINT;
    process.env.ORCH_DIR = dir;
    process.env.ORCH_DAEMON_DISCOVERY_DIR = discovery;
    process.env.ORCHD_ENTRYPOINT = join(import.meta.dir, "../src/daemon/server/orchd.ts");
    writeSettingsFixture(dir, { defaults: { adapter: UNBRIDGED_ADAPTER } });
    // A1: the target IS the minted id. The plexer that cannot reach it and the
    // space it is not in are environment, composed from their own tables.
    const target = mintAgentId();
    // The store decides existence and liveness; the status file only adds display state.
    // A spawned agent (not a raw session) so the write takes the control route, not the session stream.
    const spawner = mintAgentId();
    seedAgent(spawner, { adapter: "pi" }, dir);
    seedAgent(target, { adapter: UNBRIDGED_ADAPTER, backend: "headless", spawnedBy: spawner }, dir);
    seedLiveProcess(dir, target);
    seedStatus(dir, target, { agent: UNBRIDGED_ADAPTER, state: "working" });
    try {
      await rpcRegisterSession(machineFromProcess(), dir, testServices({ orchDir: dir }).logger, SETTINGS_DEFAULTS.daemon.request_timeout_ms);
      // An environment that offers no way to reach this agent is an ABSENCE, and
      // an absence is an answer to a human, never a failure path.
      // This harness composes no link and no message command, and headless has no pane, so the dispatch
      // is ANSWERED — and the outbox acks it rather than leaving a phantom pending
      // row the daemon would retry forever.
      await rpcCall(dir, "dispatch", { target, text: "cannot be reached", caller: operatorCaller(dir) }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
      expect(selectPendingOutbox(dir, Number.MAX_SAFE_INTEGER)).toHaveLength(0);
    } finally {
      const pid = provenDaemonPid(dir, (name) => process.env[name]);
      if (pid !== undefined && pid !== process.pid) await terminateDaemon(pid, 5_000, 50);
      if (previousDir === undefined) delete process.env.ORCH_DIR;
      else process.env.ORCH_DIR = previousDir;
      if (previousDiscovery === undefined) delete process.env.ORCH_DAEMON_DISCOVERY_DIR;
      else process.env.ORCH_DAEMON_DISCOVERY_DIR = previousDiscovery;
      if (previousEntrypoint === undefined) delete process.env.ORCHD_ENTRYPOINT;
      else process.env.ORCHD_ENTRYPOINT = previousEntrypoint;
    }
  }, 30_000);

  test("round-trips a call over the real unix socket", async () => {
    const dir = tempOrchDir();
    await start(dir);
    expect(await rpcCall(dir, "ack", { id: "round-trip" }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name])).toEqual({ ok: true });
  });

  test("capacity answers the scoped fleet capacity", async () => {
    const dir = tempOrchDir("orch-rpc-capacity-");
    const answer = { packs: [], spaces: [], total: { host: "laptop", used: 0, cap: null } };
    const server = await start(dir, stubRpcHandlers({ capacity: () => answer }));
    try {
      expect(await rpcCall(dir, "capacity", {}, 1_000, (name) => process.env[name])).toEqual(answer);
    } finally {
      await server.close();
    }
  });

  test("logs one rpc record when a request is answered", async () => {
    const dir = tempOrchDir();
    const { logger, records } = recordingLogger();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers({ "daemon-status": () => daemonStatusFixture() }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger }, (name) => process.env[name]);
    servers.push(server);

    await rpcCall(dir, "daemon-status", undefined, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);

    const rpcRecords = records.filter((record) => record.event === "rpc");
    expect(rpcRecords).toHaveLength(1);
    const rpcRecord = rpcRecords[0];
    expect(rpcRecord?.fields?.method).toBe("daemon-status");
    expect(rpcRecord?.fields?.ok).toBe(true);
    expect(typeof rpcRecord?.fields?.elapsedMs).toBe("number");
  });

  test("issues one session identity to sequential invocations from one session", async () => {
    const dir = tempOrchDir();
    await start(dir);
    const first = await rpcRegisterSession(machineFromProcess(), dir, testServices({ orchDir: dir }).logger, SETTINGS_DEFAULTS.daemon.request_timeout_ms);
    const second = await rpcRegisterSession(machineFromProcess(), dir, testServices({ orchDir: dir }).logger, SETTINGS_DEFAULTS.daemon.request_timeout_ms);
    expect(second).toEqual(first);
    // An issued id is opaque; a plexer coordinate would carry `~` separators.
    expect(first.id).not.toContain("~");
  });

  test("enqueue returns a queued task visible to listTasks", async () => {
    const dir = tempOrchDir();
    const stop = await startRealDaemon(dir, { defaults: { adapter: "pi" } });
    try {
      const identity = await rpcRegisterSession(machineFromProcess(), dir, testServices({ orchDir: dir }).logger, SETTINGS_DEFAULTS.daemon.request_timeout_ms);
      const { tasks: [task, second] } = await rpcCall(dir, "enqueue", { enqueuedBy: identity.id, texts: ["queued through rpc", "second in line"], opts: {}, scope: {} }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
      expect(task.state).toBe("queued");
      expect(listTasks(dir).find((stored) => stored.id === task.id)?.state).toBe("queued");
      expect(second?.createdAt.localeCompare(task.createdAt)).toBe(1);
    } finally {
      await stop();
    }
  }, 30_000);

  test("hello returns live spawned agents with no live holder, never a root", async () => {
    const dir = tempOrchDir();
    ensureHarness(dir, "pi", "pi", 1);
    insertAgent(dir, { host: TEST_HOST, id: "holder", name: "holder", harnessId: "pi", cwd: dir, createdAt: 1 });
    insertAgent(dir, { host: TEST_HOST, id: "closed", name: "closed-worker", spawnedBy: "holder", harnessId: "pi", cwd: dir, createdAt: 1 });
    insertAgent(dir, { host: TEST_HOST, id: "free", name: "free-worker", spawnedBy: "holder", harnessId: "pi", cwd: dir, createdAt: 1 });
    insertAgent(dir, { host: TEST_HOST, id: "leased", name: "leased-worker", spawnedBy: "holder", harnessId: "pi", cwd: dir, createdAt: 1 });
    insertAgent(dir, { host: TEST_HOST, id: "ended", name: "ended-worker", spawnedBy: "holder", harnessId: "pi", cwd: dir, createdAt: 1 });
    acquireLease(dir, "closed", "holder", 2);
    releaseLease(dir, "closed", "holder", 3);
    acquireLease(dir, "leased", "holder", 2);
    endAgent(dir, "ended", 4, null);
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
    const reply = await tcpHello(server, { token, pid: process.pid, harness: "pi", cwd: process.cwd(), plexerEnv: {} });
    expect(reply.result).toMatchObject({
      unleased: [
        { id: "closed", name: "closed-worker" },
        { id: "free", name: "free-worker" },
        { id: "leased", name: "leased-worker" },
      ],
    });
    const repeat = await tcpHello(server, { token, pid: process.pid, harness: "pi", cwd: process.cwd(), plexerEnv: {} });
    expect(repeat.result).toMatchObject({ unleased: [] });
  });

  test("hello returns an empty unleased list when none exist", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
    const reply = await tcpHello(server, { token, pid: process.pid, harness: "pi", cwd: process.cwd(), plexerEnv: {} });
    expect(reply.result).toMatchObject({ unleased: [] });
  });

  test("a TCP hello with the daemon token gets an identity", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
    const reply = await tcpHello(server, { token, pid: process.pid, harness: "pi", cwd: process.cwd(), plexerEnv: {}, label: "web client" });
    expect(reply.id).toBe(1);
    if (!isLiveAgentIdentity(dir, reply.result)) throw new Error(`TCP hello returned a non-identity: ${JSON.stringify(reply)}`);
    expect(reply.result.label).toBe("web client");
    const agent = row(orm(dir), sql`SELECT id, spawned_by, root_agent_id, harness_id, name FROM agents WHERE id = ${reply.result.id}`);
    expect(agent).toMatchObject({ id: reply.result.id, spawned_by: null, root_agent_id: reply.result.id, harness_id: "pi", name: `pi-${reply.result.id.slice(0, 8)}` });
    expect(agentLocation(dir, reply.result.id)).toMatchObject({ cwd: process.cwd() });
    expect(row(orm(dir), sql`SELECT pid, start_token, until FROM agent_processes WHERE agent_id = ${reply.result.id}`)).toMatchObject({ pid: process.pid, start_token: processStartToken(process.pid), until: null });
  });

  test("refuses a hello that reports no session pid", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
    expect(await tcpHello(server, { token })).toMatchObject({ kind: "error", id: 1, error: { code: "INVALID_PARAMS" } });
  });

  test("refuses a hello without its environment", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
    expect(await tcpHello(server, { token, pid: process.pid })).toMatchObject({ kind: "error", id: 1, error: { code: "INVALID_PARAMS" } });
  });

  test("same session pid keeps its id and a different session pid gets another", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const token = readFileSync(daemonRuntimeFiles(dir).token, "utf8").trim();
    const claim = (pid: number, label: string) => ({ token, pid, harness: "pi", cwd: process.cwd(), plexerEnv: {}, label });
    const first = await tcpHello(server, claim(process.pid, "first"));
    const same = await tcpHello(server, claim(process.pid, "renamed"));
    const other = await tcpHello(server, claim(process.ppid, "other"));
    if (!isLiveAgentIdentity(dir, first.result) || !isLiveAgentIdentity(dir, same.result) || !isLiveAgentIdentity(dir, other.result)) throw new Error("hello returned a non-identity");
    expect(same.result.id).toBe(first.result.id);
    expect(other.result.id).not.toBe(first.result.id);
  });

  test("refuses a TCP hello without a token", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    expect(await tcpHello(server, { token: "", pid: process.pid, harness: "pi", cwd: process.cwd(), plexerEnv: {} })).toMatchObject({ kind: "error", id: 1, error: { code: "IDENTITY_REQUIRED" } });
  });

  test("refuses a TCP hello with a wrong token", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    // A complete claim, so the wire accepts the shape and the handler is what refuses it.
    expect(await tcpHello(server, { token: "wrong-token", pid: process.pid, harness: "pi", cwd: process.cwd(), plexerEnv: {} })).toMatchObject({ kind: "error", id: 1, error: { code: "IDENTITY_REQUIRED" } });
  });

  test("writes the daemon token with owner-only permissions", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers(), { codeHash: TEST_BOOT.codeHash, now: Date.now, tcpPort: 0, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const tokenFile = daemonRuntimeFiles(dir).token;
    expect(readFileSync(tokenFile, "utf8").trim()).toMatch(/^[0-9a-f]{64}$/);
    // Windows carries no POSIX mode bits: the token inherits the ACL of the
    // per-user directory it lives in, which is the same-uid proof the mode gives here.
    if (hostOs() !== "windows") expect(statSync(tokenFile).mode & 0o777).toBe(0o600);
  });

  test("returns an error for an unknown method", async () => {
    const dir = tempOrchDir();
    const server = await start(dir);
    const socket = await new Promise<import("node:net").Socket>((resolve, reject) => {
      const connection = createConnection(server.socketPath);
      connection.once("connect", () => resolve(connection));
      connection.once("error", reject);
    });
    socket.setEncoding("utf8");
    const line = await new Promise<string>((resolve) => {
      socket.once("data", (chunk: string) => resolve(chunk.trim()));
      socket.write('{"id":1,"method":"missing","params":{}}\n');
    });
    socket.destroy();
    expect(JSON.parse(line)).toMatchObject({ kind: "error", id: 1, error: { code: "METHOD_NOT_FOUND" } });
  });

  test("reports malformed lines and keeps the connection alive", async () => {
    const dir = tempOrchDir();
    const server = await start(dir);
    const socket = await new Promise<import("node:net").Socket>((resolve, reject) => {
      const connection = createConnection(server.socketPath);
      connection.once("connect", () => resolve(connection));
      connection.once("error", reject);
    });
    socket.setEncoding("utf8");
    const lines: string[] = [];
    socket.on("data", (chunk: string) => lines.push(...chunk.trim().split("\n")));
    socket.write("not json\n");
    await waitForLine(lines, 0);
    const malformed: unknown = JSON.parse(lines[0]!);
    expect(malformed).toMatchObject({ error: { code: "INVALID_REQUEST" } });
    socket.write('{"id":7,"method":"ack","params":{"id":"still-alive"}}\n');
    await waitForLine(lines, 1);
    expect(JSON.parse(lines[1]!)).toMatchObject({ kind: "reply", id: 7, result: { ok: true } });
    socket.destroy();
  });

  test("delivers pushed subscription events", async () => {
    const dir = tempOrchDir();
    const server = await start(dir);
    const received: RpcEvent[] = [];
    const subscription = subscribeEvents(dir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms }, (value) => received.push(value), (name) => process.env[name]);
    await Bun.sleep(25);
    server.emit(transitionEvent({ key: "pushed" }));
    const deadline = Date.now() + 2_000;
    while (received.length === 0 && Date.now() < deadline) await Bun.sleep(5);
    expect(received.map((event) => event.key)).toContain("pushed");
    subscription.close();
  });

  test("replays durable events after a daemon restart without a gap", async () => {
    const dir = tempOrchDir();
    const first = await start(dir);
    const received: RpcEvent[] = [];
    const subscription = subscribeEvents(dir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, place: { seq: 0, log: eventLogId(dir, Date.now(), TEST_BOOT.codeHash) } }, (event) => received.push(event), (name) => process.env[name]);
    const deadline = Date.now() + 2_000;
    while (first.subscriberCount() === 0 && Date.now() < deadline) await Bun.sleep(5);
    first.emit(transitionEvent({ key: "one" }));
    while (received.length < 1 && Date.now() < deadline) await Bun.sleep(5);
    expect(received.map((event) => event.key)).toEqual(["one"]);
    await first.close();
    servers.splice(servers.indexOf(first), 1);
    const second = await start(dir);
    const secondDeadline = Date.now() + 3_000;
    while (second.subscriberCount() === 0 && Date.now() < secondDeadline) await Bun.sleep(5);
    second.emit(transitionEvent({ key: "two" }));
    while (received.length < 2 && Date.now() < secondDeadline) await Bun.sleep(5);
    expect(received.map((event) => event.key)).toEqual(["one", "two"]);
    subscription.close();
  });

  test("knows which agent watches through an open stream, and forgets it when the stream closes", async () => {
    const dir = tempOrchDir();
    const server = await start(dir);
    const watcher = mintAgentId();
    const subscription = subscribeEvents(dir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, stream: process.pid, caller: { launch: watcher, session: null, pid: process.pid } }, () => undefined, (name) => process.env[name]);
    const deadline = Date.now() + 2_000;
    while (!server.watching(watcher) && Date.now() < deadline) await Bun.sleep(5);
    expect(server.watching(watcher)).toBe(true);
    expect(server.watching(mintAgentId())).toBe(false);
    subscription.close();
    while (server.watching(watcher) && Date.now() < deadline) await Bun.sleep(5);
    expect(server.watching(watcher)).toBe(false);
  });

  test("refuses a second orch monitor from one watcher, keeps its other streams, and arms again after the first closes", async () => {
    const dir = tempOrchDir();
    const server = await start(dir);
    const watcher = mintAgentId();
    const caller = { launch: watcher, session: null, pid: process.pid };
    const refusals: string[] = [];
    const first = subscribeEvents(dir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, stream: process.pid, verb: "monitor", caller }, () => undefined, (name) => process.env[name]);
    const deadline = Date.now() + 2_000;
    while (!server.watching(watcher) && Date.now() < deadline) await Bun.sleep(5);
    const second = subscribeEvents(dir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, stream: process.pid, verb: "monitor", caller }, () => undefined, (name) => process.env[name], (message) => refusals.push(message));
    const events = subscribeEvents(dir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, stream: process.pid, verb: "events", caller }, () => undefined, (name) => process.env[name], (message) => refusals.push(`events: ${message}`));
    while (refusals.length === 0 && Date.now() < deadline) await Bun.sleep(5);
    await Bun.sleep(50);
    expect(refusals).toEqual([`orch monitor: already armed for you (pid ${process.pid}); its events reach you there.`]);
    first.close();
    events.close();
    while (server.watching(watcher) && Date.now() < deadline) await Bun.sleep(5);
    const third = subscribeEvents(dir, { timeoutMs: SETTINGS_DEFAULTS.daemon.request_timeout_ms, stream: process.pid, verb: "monitor", caller }, () => undefined, (name) => process.env[name], (message) => refusals.push(message));
    while (!server.watching(watcher) && Date.now() < deadline) await Bun.sleep(5);
    expect(server.watching(watcher)).toBe(true);
    expect(refusals).toHaveLength(1);
    second.close();
    third.close();
  });

  test("removes a stale unix socket when the daemon owns the lock", async () => {
    const dir = tempOrchDir();
    writeFileSync(join(dir, "orchd.sock"), "stale endpoint");
    expect(acquireDaemonLock(dir, new Date(), TEST_BOOT)).toBe(true);
    const server = await start(dir);
    expect(server.transport).toBe("unix");
    expect(await rpcCall(dir, "ack", { id: "after-reclaim" }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name])).toEqual({ ok: true });
  });

  test("has a catchable absent-daemon error", async () => {
    const dir = tempOrchDir();
    expect(await rejection(rpcCall(dir, "ack", { id: "absent" }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]))).toBeInstanceOf(DaemonAbsentError);
  });

  // A live daemon too slow to answer must never look absent: callers SIGTERM on
  // absent, and a loaded machine would make them kill the daemon they came to use.
  test("calls a slow daemon unreachable, not absent", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers({ "daemon-status": neverAnswers }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const failure = await rejection(rpcCall(dir, "daemon-status", undefined, 100, (name) => process.env[name]));
    expect(failure).toBeInstanceOf(DaemonUnreachableError);
    expect(failure).not.toBeInstanceOf(DaemonAbsentError);
  });

  // orchd took the request, so the command may have run: "did nothing" would send the caller to repeat it.
  test("says a request orchd took may have run when its answer times out", async () => {
    const dir = tempOrchDir();
    const server = await startRpcServer(TEST_HERE, dir, stubRpcHandlers({ "daemon-status": neverAnswers }), { codeHash: TEST_BOOT.codeHash, now: Date.now, logger: recordingLogger().logger }, (name) => process.env[name]);
    servers.push(server);
    const failure = await rejection(rpcCall(dir, "daemon-status", undefined, 100, (name) => process.env[name]));
    if (!(failure instanceof DaemonUnreachableError)) throw new Error(`expected DaemonUnreachableError, got ${String(failure)}`);
    expect(failure.silence).toEqual({ stage: "response", timeoutMs: 100 });
    const refusal = starvedDaemonRefusal(dir, process.pid, failure.silence);
    expect(refusal).toContain("within 100ms");
    expect(refusal).toContain("may have done it");
    expect(refusal).not.toContain("did nothing");
  });

  test("calls a refused endpoint absent so a wedged daemon is still reclaimable", async () => {
    const dir = tempOrchDir();
    writeFileSync(join(dir, "orchd.sock"), "");
    expect(await rejection(rpcCall(dir, "ack", { id: "refused" }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]))).toBeInstanceOf(DaemonAbsentError);
  });

  test("dispatch reports queued while a live agent has no bridge", async () => {
    const dir = tempOrchDir();
    const target = mintAgentId();
    const spawner = mintAgentId();
    seedAgent(spawner, { adapter: "pi" }, dir);
    seedAgent(target, { adapter: "pi", spawnedBy: spawner }, dir);
    seedLiveProcess(dir, target);
    seedStatus(dir, target, { agent: "pi", state: "working" });
    const stop = await startRealDaemon(dir, { defaults: { adapter: "pi" } });
    try {
      const result = await rpcCall(dir, "dispatch", { target, text: "queued", caller: operatorCaller(dir) }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
      if (!isRecord(result) || typeof result.id !== "string") throw new Error("dispatch did not return an id");
      expect(result).toMatchObject({ accepted: true, ack: "queued" });
      expect(outboxMessageState(dir, result.id)).toBe("pending");
    } finally {
      await stop();
    }
  }, 30_000);

  test("attach reports open rows and re-pushes them", async () => {
    const dir = tempOrchDir();
    const target = mintAgentId();
    // attach refuses an agent the store does not know, so the target is registered live,
    // as a spawned agent so the write queues for its bridge rather than the session stream.
    const spawner = mintAgentId();
    seedAgent(spawner, { adapter: "pi" }, dir);
    seedAgent(target, { adapter: "pi", spawnedBy: spawner }, dir);
    seedLiveProcess(dir, target);
    seedStatus(dir, target, { agent: "pi", state: "working" });
    const stop = await startRealDaemon(dir, { defaults: { adapter: "pi" } });
    try {
      const queued = await rpcCall(dir, "dispatch", { target, text: "before attach", caller: operatorCaller(dir) }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
      if (!isRecord(queued) || typeof queued.id !== "string") throw new Error("dispatch did not return an id");
      expect(outboxMessageState(dir, queued.id)).toBe("pending");
      const bridge = await fakeBridge(dir, target);
      try {
        const attached = await bridge.attached;
        expect(attached).toMatchObject({ attached: true, open: 1 });
        const delivery = await bridge.delivery;
        expect(delivery.id).toBe(queued.id);
        await rpcCall(dir, "ack", { id: delivery.id }, SETTINGS_DEFAULTS.daemon.request_timeout_ms, (name) => process.env[name]);
        expect(selectOutboxMessage(dir, queued.id)?.state).toBe("delivered");
      } finally {
        bridge.link.close();
      }
    } finally {
      await stop();
    }
  }, 30_000);
});
