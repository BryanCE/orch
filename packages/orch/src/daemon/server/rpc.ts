import type { Logger, LogValue, OrchDir } from "../../types/core.ts";
import { createServer, type Server, type Socket } from "node:net";
import { randomBytes, randomUUID } from "node:crypto";
import { chmodSync, unlinkSync, writeFileSync } from "node:fs";
import { readDaemonLock } from "../client/process.ts";
import { attachLink, detachLink, attachedBridgeKeys, LinkDetachedError, type AgentLink } from "../../control/agent-links.ts";
import { agentStatusChanged } from "./waiters.ts";
import { resolveTargetAdapter } from "../../control/dispatch.ts";
import { agentExtension } from "../../store/extension-rows.ts";
import { agentIdFromRow } from "../../shared/agent-id.ts";
import { normalizeControlTarget } from "../../control/normalize-target.ts";
import type { BridgeDelivery } from "../../protocol/bridge.ts";
import type { ResultOf } from "../../protocol/methods.ts";
import { ensurePrivateDir, errorMessage, pidAlive } from "../../util.ts";
import { createEventBus, type EventBus } from "./event-bus.ts";
import { hostOs } from "../../host.ts";
import { hostGreeting } from "../../hosts/greeting.ts";
import type { HostId } from "../../types/host.ts";
import type { HostGreeting } from "../../protocol/shapes/host.ts";
import type { SessionAgentIdentity } from "../../types/store.ts";
import type { EndpointPaths, RequestHooks, RpcEventEmitter, RpcHandlers, RpcRequestContext, RpcServer, RpcServerOptions } from "../../types/daemon.ts";
import type { StreamVerb } from "../../protocol/enums.ts";
import { encodeLine, errorResponse, parseRequest, type RpcRequest } from "../../protocol/codec.ts";
import { isStreamMethod, type MonitorEntry, type RpcLine } from "../../protocol/lines.ts";
import { RpcError, endpointPaths, lineResponse, writeEncodedLine } from "../client/wire.ts";
import { callAnswer, envelopeReader, type HttpExchange } from "./http-envelope.ts";
import { ReplayBuffer } from "./replay.ts";
import { originOf } from "../../store/agent-rows.ts";
import { selfIdentityOf } from "../../identity/self.ts";
import { RPC_RESULTS, type ConnectionMethod, type ParamsOf, type RpcMethod } from "../../protocol/methods.ts";
import { registerSession, claimIdentity } from "./session-registry.ts";
import { screenConnection } from "./screens.ts";
import type { ScreenConnection } from "../../types/screen.ts";
import type { BufferedEvent } from "../../types/daemon.ts";
import type { OrchSettings } from "../../types/settings.ts";
import { SETTINGS_DEFAULTS } from "../../settings/schema.ts";
import { LOOPBACK_HOST } from "../../protocol/discovery.ts";
import { PRIVATE_FILE_MODE } from "../../units.ts";
import { inWatcherScope, onMonitor, renderEventLine } from "../../notify/monitor.ts";
import { resolveCallerScopeOf } from "../../policy/scope.ts";
import { callerSelf } from "./handlers/self.ts";
import type { Here } from "../../protocol/shapes/host.ts";
import type { Machine } from "../../machine.ts";

/** Bytes of entropy in the daemon bearer token. */
const TOKEN_BYTES = 32;

interface ConnectionState {
  identity?: SessionAgentIdentity;
  bridge?: { key: string; link: AgentLink };
  watch?: Watch;
  /** The host whose orchd holds this connection, once it sent `peer-hello` with this orchd's token. */
  peer?: HostId;
  /** The agent screens this connection is attached to. */
  readonly screens: ScreenConnection;
  /** The HTTP exchange this connection carries. Absent on a connection of bare JSON lines. */
  exchange?: HttpExchange;
}

/** A CLI stream: its process on this machine, and the agent watching through it, when known. */
interface CliStream {
  readonly pid: number;
  readonly verb: StreamVerb | null;
  readonly watcher: string | null;
}

interface Watch {
  readonly caller: ParamsOf<"watch">["caller"];
  readonly push: (buffered: BufferedEvent) => void;
}

/** What every connection on this server shares. */
interface ServerShared {
  readonly subscriptions: Set<Socket>;
  readonly replayBuffer: ReplayBuffer;
  /** Every peer connection, with the host it speaks for. */
  readonly peers: Map<Socket, HostId>;
  /** Every subscription a CLI stream holds. */
  readonly streams: Map<Socket, CliStream>;
  readonly watches: Map<Socket, Watch>;
  readonly monitor: () => OrchSettings["monitor"];
  readonly greeting: () => HostGreeting;
  readonly now: () => number;
}

/** The callback that runs the work a request queued with `afterReply`, once its reply is written.
 *  A request that queued nothing gets no callback. */
function replied(queued: (() => void)[]): (() => void) | undefined {
  if (queued.length === 0) return undefined;
  return () => {
    for (const run of queued.splice(0)) run();
  };
}

/** Answer one request line. An HTTP exchange that owes no more answers ends here, unless it
 *  waits for a delivery on a link it attached. `written` runs once the reply has left. */
function answer(socket: Socket, state: ConnectionState, response: Extract<RpcLine, { kind: "reply" | "error" }>, written?: () => void): void {
  const exchange = state.exchange;
  if (exchange !== undefined) {
    if (isStreamMethod(exchange.call.match.method)) lineResponse(socket, response, written);
    else {
      socket.write(callAnswer(response), written);
      socket.end();
    }
    return;
  }
  lineResponse(socket, response, written);
}

/** Bind a connection to the host whose orchd holds it. Only `orch host serve` on this host
 *  can send `peer-hello`: it holds this orchd's token, and it reads the origin from the forced command
 *  that host's key is pinned to, so a peer cannot claim to be another host. */
function peerHello(socket: Socket, request: Extract<RpcRequest, { method: "peer-hello" }>, state: ConnectionState, shared: ServerShared, daemonToken: string, logger: Logger): void {
  if (request.params.token !== daemonToken) {
    answer(socket, state, errorResponse(request.id, "IDENTITY_REQUIRED", "peer-hello requires this orchd's token"));
    return;
  }
  state.peer = request.params.origin;
  shared.peers.set(socket, request.params.origin);
  logger.info("peer.linked", { origin: request.params.origin });
  answer(socket, state, { kind: "reply", id: request.id, result: shared.greeting() });
}

function detachConnectionBridge(here: Here, orchDir: OrchDir, state: ConnectionState): void {
  if (state.bridge === undefined) return;
  const released = detachLink(here, orchDir, state.bridge.key, state.bridge.link);
  if (released !== null) agentStatusChanged(released);
  state.bridge = undefined;
}

function logRpc(logger: Logger, request: RpcRequest, transport: "unix" | "tcp", startedAt: number, error?: unknown): void {
  const fields: Record<string, LogValue> = {
    method: request.method,
    id: request.id,
    transport,
    ok: error === undefined,
    elapsedMs: performance.now() - startedAt,
  };
  if (error !== undefined) fields.error = errorMessage(error);
  logger.trace("rpc", fields);
}

/** A refused attach has already been answered on its socket, so the request ends there. */
type AttachOutcome =
  | { readonly kind: "not-attach" }
  | { readonly kind: "refused" }
  | { readonly kind: "attached"; readonly notify: () => void };

function attachRequest(here: Here, 
  orchDir: OrchDir,
  socket: Socket,
  request: Extract<RpcRequest, { method: "attach" }>,
  state: ConnectionState,
  transport: "unix" | "tcp",
  onBridgeAttached: ((key: string) => void) | undefined,
  logger: Logger,
): AttachOutcome {
  if (request.method !== "attach") return { kind: "not-attach" };
  const startedAt = performance.now();
  const key = request.params.key;
  detachConnectionBridge(here, orchDir, state);
  let link: AgentLink;
  // A bridge for an agent this store does not know is refused on its own socket; it never ends the daemon.
  try {
    const push = (delivery: BridgeDelivery) => {
      if (socket.destroyed || socket.writableEnded) throw new LinkDetachedError(key);
      lineResponse(socket, { kind: "delivery", delivery });
    };
    link = bridgeLink(here, orchDir, key, push, () => socket.destroy());
    agentStatusChanged(attachLink(here, orchDir, key, link));
  } catch (error: unknown) {
    answer(socket, state, errorResponse(request.id, "UNKNOWN_AGENT", errorMessage(error)));
    logRpc(logger, request, transport, startedAt, error);
    logger.info("bridge.refused", { key, reason: errorMessage(error) });
    return { kind: "refused" };
  }
  logger.info("bridge.attached", { key });
  state.bridge = { key, link };
  return { kind: "attached", notify: () => onBridgeAttached?.(key) };
}

function invoke<M extends Exclude<RpcMethod, ConnectionMethod>>(
  handlers: RpcHandlers,
  method: M,
  params: ParamsOf<M>,
  emit: RpcEventEmitter,
  context: RpcRequestContext,
): unknown {
  return handlers[method](params, emit, context);
}

/** Answer and log a failed request through the same boundary as a successful one. */
function failRequest(socket: Socket, state: ConnectionState, request: RpcRequest, error: unknown, logger: Logger, transport: "unix" | "tcp", startedAt: number, written?: () => void): void {
  answer(socket, state, errorResponse(request.id, error instanceof RpcError ? error.code : "HANDLER_ERROR", errorMessage(error)), written);
  logRpc(logger, request, transport, startedAt, error);
}

function dispatchRequest(
  socket: Socket,
  request: Exclude<RpcRequest, { method: ConnectionMethod }>,
  handlers: RpcHandlers,
  emit: RpcEventEmitter,
  state: ConnectionState,
  transport: "unix" | "tcp",
  logger: Logger,
  notifyBridgeAttached?: () => void,
): void {
  const startedAt = performance.now();
  const queued: (() => void)[] = [];
  const hooks: RequestHooks = { afterReply: (work) => { queued.push(work); } };
  Promise.resolve()
    .then(() => invoke(handlers, request.method, request.params, emit, { ...hooks, transport, identity: state.identity, peer: state.peer, screens: state.screens, ...(request.once === undefined ? {} : { once: request.once }) }))
    .then((result) => {
      answer(socket, state, { kind: "reply", id: request.id, result }, replied(queued));
      logRpc(logger, request, transport, startedAt);
      notifyBridgeAttached?.();
    })
    .catch((error: unknown) => {
      failRequest(socket, state, request, error, logger, transport, startedAt, replied(queued));
      notifyBridgeAttached?.();
    });
}

/** The monitor line an event renders for this watcher, or null when its scope or monitor states leave it out.
 *  Scope is resolved anew for every event, including replay: a caller can register or move while watching. */
function monitorEntry(here: Here, orchDir: OrchDir, caller: ParamsOf<"watch">["caller"], monitor: () => OrchSettings["monitor"], buffered: BufferedEvent): MonitorEntry | null {
  const self = callerSelf(here, orchDir, { caller });
  if (self.id === null || self.view === null) return null;
  const { event, seq } = buffered;
  const settings = monitor();
  if (!inWatcherScope(event, resolveCallerScopeOf("mine", self), self.space) || !onMonitor(settings.on)(event)) return null;
  const coordinate = typeof event.space === "string" && event.space.length > 0 ? event.space : null;
  return { seq, line: renderEventLine(event, coordinate, settings.summary_chars) };
}

/** Resolve scope anew for every event, including replay: a caller can register or move while watching. */
function pushMonitor(here: Here, socket: Socket, orchDir: OrchDir, caller: ParamsOf<"watch">["caller"], monitor: () => OrchSettings["monitor"], buffered: BufferedEvent): void {
  if (socket.writableEnded) return;
  const entry = monitorEntry(here, orchDir, caller, monitor, buffered);
  if (entry === null) return;
  lineResponse(socket, { kind: "monitor", ...entry });
}

function bridgeLink(here: Here, orchDir: OrchDir, key: string, push: (delivery: BridgeDelivery) => void, close: () => void): AgentLink {
  const canonical = normalizeControlTarget(here, orchDir, key);
  const agentId = agentIdFromRow(canonical);
  const adapter = resolveTargetAdapter(orchDir, agentId);
  const takes = adapter === undefined ? [] : agentExtension(orchDir, agentId, adapter).bridge?.takes ?? [];
  return {
    takes,
    abort: takes.includes("abort") ? () => push({ id: randomUUID(), message: { action: "abort" } }) : null,
    reset: null,
    push,
    close,
  };
}

function watchRequest(here: Here, socket: Socket, request: Extract<RpcRequest, { method: "watch" }>, state: ConnectionState, shared: ServerShared, orchDir: OrchDir): void {
  const place = shared.replayBuffer.place();
  const watch: Watch = {
    caller: request.params.caller,
    push: (buffered) => pushMonitor(here, socket, orchDir, request.params.caller, shared.monitor, buffered),
  };
  state.watch = watch;
  shared.watches.set(socket, watch);
  answer(socket, state, { kind: "reply", id: request.id, result: { watching: true, place } });
  if (request.params.place === undefined || socket.writableEnded) return;
  const replay = shared.replayBuffer.resume(request.params.place, null);
  if (replay === null) lineResponse(socket, { kind: "snapshot-required" });
  else for (const buffered of replay) watch.push(buffered);
}

function awaitPushesRequest(here: Here, 
  socket: Socket,
  request: Extract<RpcRequest, { method: "await-pushes" }>,
  state: ConnectionState,
  shared: ServerShared,
  orchDir: OrchDir,
  onBridgeAttached: ((key: string) => void) | undefined,
  logger: Logger,
): void {
  const watch = request.params.watch;
  const deliveries: ResultOf<"await-pushes">["deliveries"] = [];
  const monitor: ResultOf<"await-pushes">["monitor"] = [];
  const pushes: ResultOf<"await-pushes"> = {
    place: watch === undefined ? null : shared.replayBuffer.place(),
    deliveries,
    monitor,
  };
  const cleanups: (() => void)[] = [];
  let settled = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const cleanup = () => {
    for (const run of cleanups.splice(0)) run();
  };
  const settle = () => {
    if (settled) return;
    settled = true;
    if (timer !== undefined) clearTimeout(timer);
    cleanup();
    answer(socket, state, { kind: "reply", id: request.id, result: pushes });
  };
  const queueSettle = () => queueMicrotask(settle);
  if (watch !== undefined) {
    const watcher: Watch = {
      caller: watch.caller,
      push: (buffered) => {
        if (settled) return;
        const entry = monitorEntry(here, orchDir, watch.caller, shared.monitor, buffered);
        if (entry === null) return;
        monitor.push(entry);
        queueSettle();
      },
    };
    state.watch = watcher;
    shared.watches.set(socket, watcher);
    cleanups.push(() => {
      shared.watches.delete(socket);
      if (state.watch === watcher) delete state.watch;
    });
    if (watch.place !== undefined) {
      const replay = shared.replayBuffer.resume(watch.place, null);
      if (replay !== null) for (const buffered of replay) watcher.push(buffered);
    }
  }
  const attach = request.params.attach;
  if (attach !== undefined) {
    let link: AgentLink;
    try {
      const push = (delivery: BridgeDelivery) => {
        if (settled) throw new LinkDetachedError(attach.key);
        deliveries.push(delivery);
        queueSettle();
      };
      link = bridgeLink(here, orchDir, attach.key, push, () => socket.destroy());
      cleanups.push(() => {
        const released = detachLink(here, orchDir, attach.key, link);
        if (released !== null) agentStatusChanged(released);
      });
      agentStatusChanged(attachLink(here, orchDir, attach.key, link));
      onBridgeAttached?.(attach.key);
    } catch (error: unknown) {
      cleanup();
      answer(socket, state, errorResponse(request.id, "UNKNOWN_AGENT", errorMessage(error)));
      logger.info("bridge.refused", { key: attach.key, reason: errorMessage(error) });
      return;
    }
  }
  timer = setTimeout(settle, request.params.waitMs);
  socket.once("close", () => {
    if (settled) return;
    settled = true;
    if (timer !== undefined) clearTimeout(timer);
    cleanup();
  });
}

function replaySubscription(socket: Socket, params: ParamsOf<"subscribe-events">, state: ConnectionState, shared: ServerShared): void {
  if (params.place === undefined) return;
  const missed = shared.replayBuffer.resume(params.place, state.peer ?? null);
  if (missed === null) lineResponse(socket, { kind: "snapshot-required" });
  else for (const buffered of missed) lineResponse(socket, { kind: "event", ...buffered });
}

/** The live `orch monitor` this watcher already holds, if any. */
function armedMonitor(streams: ReadonlyMap<Socket, CliStream>, watcher: string): CliStream | undefined {
  return [...streams.values()].find((stream) => stream.verb === "monitor" && stream.watcher === watcher && pidAlive(stream.pid));
}

/** Subscribe a connection to events. A caller holds one `orch monitor`: a second one is refused. */
function subscribeRequest(here: Here, socket: Socket, request: Extract<RpcRequest, { method: "subscribe-events" }>, state: ConnectionState, shared: ServerShared, orchDir: OrchDir): boolean {
  const { stream, verb, caller } = request.params;
  const watcher = caller === undefined ? null : selfIdentityOf(here, orchDir, caller)?.id ?? null;
  const armed = verb === "monitor" && watcher !== null ? armedMonitor(shared.streams, watcher) : undefined;
  if (armed !== undefined) {
    answer(socket, state, errorResponse(request.id, "MONITOR_ARMED", `orch monitor: already armed for you (pid ${armed.pid}); its events reach you there.`));
    return false;
  }
  replaySubscription(socket, request.params, state, shared);
  shared.subscriptions.add(socket);
  if (stream !== undefined) shared.streams.set(socket, { pid: stream, verb: verb ?? null, watcher });
  return true;
}

function handleLine(here: Here, 
  socket: Socket,
  line: string,
  handlers: RpcHandlers,
  shared: ServerShared,
  orchDir: OrchDir,
  transport: "unix" | "tcp",
  state: ConnectionState,
  daemonToken: string,
  onBridgeAttached: ((key: string) => void) | undefined,
  logger: Logger,
): void {
  const request = parseRequest(line);
  if (!("method" in request)) {
    answer(socket, state, request);
    return;
  }
  if (request.method === "peer-hello") {
    peerHello(socket, request, state, shared, daemonToken, logger);
    return;
  }
  if (request.method === "register-session" || request.method === "claim-identity") {
    const startedAt = performance.now();
    Promise.resolve()
      .then(() => request.method === "register-session"
        ? registerSession(here, orchDir, shared.now(), request.params, daemonToken, logger)
        : claimIdentity(here, orchDir, shared.now(), request.params, daemonToken))
      .then((identity) => {
        const parsedIdentity = RPC_RESULTS["register-session"].safeParse(identity);
        if (parsedIdentity.success) state.identity = parsedIdentity.data;
        answer(socket, state, { kind: "reply", id: request.id, result: identity });
        logRpc(logger, request, transport, startedAt);
      })
      .catch((error: unknown) => {
        failRequest(socket, state, request, error, logger, transport, startedAt);
      });
    return;
  }
  if (request.method === "watch") {
    watchRequest(here, socket, request, state, shared, orchDir);
    return;
  }
  if (request.method === "await-pushes") {
    awaitPushesRequest(here, socket, request, state, shared, orchDir, onBridgeAttached, logger);
    return;
  }
  if (request.method === "subscribe-events" && !subscribeRequest(here, socket, request, state, shared, orchDir)) return;
  const attach: AttachOutcome = request.method === "attach"
    ? attachRequest(here, orchDir, socket, request, state, transport, onBridgeAttached, logger)
    : { kind: "not-attach" };
  if (attach.kind === "refused") return;
  const emit: RpcEventEmitter = (event) => lineResponse(socket, { kind: "event", event });
  dispatchRequest(socket, request, handlers, emit, state, transport, logger, attach.kind === "attached" ? attach.notify : undefined);
}


function attachConnection(here: Here, 
  socket: Socket,
  handlers: RpcHandlers,
  shared: ServerShared,
  orchDir: OrchDir,
  transport: "unix" | "tcp",
  daemonToken: string,
  onBridgeAttached: ((key: string) => void) | undefined,
  logger: Logger,
): () => void {
  const state: ConnectionState = { screens: screenConnection(socket) };
  const detach = () => {
    shared.subscriptions.delete(socket);
    shared.streams.delete(socket);
    shared.watches.delete(socket);
    shared.peers.delete(socket);
    detachConnectionBridge(here, orchDir, state);
    state.screens.closeAll();
  };
  socket.on("data", envelopeReader(socket, {
    token: transport === "tcp" ? daemonToken : null,
    onExchange: (exchange) => { state.exchange = exchange; },
    onLine: (line) => handleLine(here, socket, line.replace(/\r$/, ""), handlers, shared, orchDir, transport, state, daemonToken, onBridgeAttached, logger),
  }));
  socket.on("close", detach);
  socket.on("error", detach);
  return detach;
}

/** Mark the socket path on disk after binding. A POSIX bind creates that entry
 *  itself; a Windows named pipe never does, so a client probing the path would
 *  call a live daemon absent. `close()` unlinks the path either way. */
function markSocketBound(socketPath: string): void {
  if (hostOs() !== "windows") return;
  try {
    writeFileSync(socketPath, "", { mode: PRIVATE_FILE_MODE });
  } catch {
    // No marker just means clients fall back to the port file.
  }
}

function listen(server: Server, endpoint: string | { port: number; host: string }): Promise<void> {
  return new Promise((resolve, reject) => {
    const onError = (error: Error) => {
      server.off("listening", onListening);
      reject(error);
    };
    const onListening = () => {
      server.off("error", onError);
      resolve();
    };
    server.once("error", onError);
    server.once("listening", onListening);
    server.listen(endpoint);
  });
}
/** Mint this daemon instance's credential. Reapply mode because chmod is not
 *  implied when writeFileSync truncates an existing file. */
function writeDaemonToken(path: string): string {
  const token = randomBytes(TOKEN_BYTES).toString("hex");
  writeFileSync(path, `${token}\n`, { mode: PRIVATE_FILE_MODE });
  chmodSync(path, PRIVATE_FILE_MODE);
  return token;
}

/** Return the port assigned by a TCP listener, failing instead of guessing. */
function boundTcpPort(server: Server): number {
  const address = server.address();
  if (address === null || typeof address === "string") throw new Error("TCP listener did not report an address");
  return address.port;
}

/** Whether a subscriber has fallen further behind than orchd queues for one. */
export function subscriberBehind(queuedBytes: number, limitBytes: number | undefined): boolean {
  return limitBytes !== undefined && queuedBytes > limitBytes;
}

/** Start the local RPC endpoint, preferring a unix socket and falling back to loopback TCP. */
export async function startRpcServer(here: Here, 
  orchDir: OrchDir,
  handlers: RpcHandlers,
  options: RpcServerOptions, getenv: Machine["getenv"],
): Promise<RpcServer> {
  ensurePrivateDir(orchDir);
  const paths = endpointPaths(orchDir, getenv);
  const subscriptions = new Set<Socket>();
  const peers = new Map<Socket, HostId>();
  const streams = new Map<Socket, CliStream>();
  const watches = new Map<Socket, Watch>();
  const sockets = new Set<Socket>();
  const connectionCleanups = new Set<() => void>();
  const replayBuffer = new ReplayBuffer(orchDir, options.now, options.codeHash);
  const logger = options.logger;
  const bus = createEventBus(logger);
  const unsubscribeBus = bus.on((event) => {
    const buffered = replayBuffer.push(event);
    for (const watch of watches.values()) watch.push(buffered);
    const encoded = encodeLine({ kind: "event", ...buffered });
    const limitBytes = options.subscriberQueueBytes?.();
    // Looked up once per event, and only when a peer subscribes.
    let origin: HostId | null | undefined;
    for (const socket of subscriptions) {
      const peer = peers.get(socket);
      if (peer !== undefined) {
        origin ??= originOf(orchDir, event.key)?.askedBy ?? null;
        if (origin !== peer) continue;
      }
      if (subscriberBehind(socket.writableLength, limitBytes)) {
        // It resumes from the last event it took when it connects again; orchd keeps no backlog for it.
        logger.warn("rpc.subscriber-dropped", { queuedBytes: socket.writableLength, limitBytes: limitBytes ?? null, peer: peer ?? null });
        subscriptions.delete(socket);
        socket.destroy();
        continue;
      }
      writeEncodedLine(socket, encoded);
    }
  });
  const daemonToken = writeDaemonToken(paths.token);
  const shared: ServerShared = { subscriptions, replayBuffer, peers, streams, watches, monitor: options.monitor ?? (() => SETTINGS_DEFAULTS.monitor), greeting: options.greeting ?? (() => hostGreeting(here.host)), now: options.now };
  const attachFor = (transport: "unix" | "tcp") => (socket: Socket): void => {
    sockets.add(socket);
    const cleanup = attachConnection(here, socket, handlers, shared, orchDir, transport, daemonToken, options.onBridgeAttached, logger);
    connectionCleanups.add(cleanup);
    socket.once("close", () => {
      sockets.delete(socket);
      connectionCleanups.delete(cleanup);
    });
  };
  const attachUnix = attachFor("unix");
  const attachTcp = attachFor("tcp");
  const server = createServer(attachUnix);
  if (await bindUnix(server, paths, reclaimableSocket(orchDir, options))) {
    const tcpServer = await startTcpServer(attachTcp, options, paths);
    return makeRpcServer(here, server, tcpServer, sockets, connectionCleanups, subscriptions, peers, streams, watches, orchDir, bus, unsubscribeBus, paths, "unix", tcpEndpointOf(tcpServer));
  }
  try { server.close(); } catch {}
  const tcpServer = createServer(attachTcp);
  await listen(tcpServer, { host: LOOPBACK_HOST, port: options.tcpPort ?? 0 });
  const boundPort = boundTcpPort(tcpServer);
  writePortFile(paths.port, boundPort);
  return makeRpcServer(here, tcpServer, undefined, sockets, connectionCleanups, subscriptions, peers, streams, watches, orchDir, bus, unsubscribeBus, paths, "tcp", tcpEndpoint(boundPort));
}

/**
 * Claim the unix endpoint: bind it, mark the path so a client can find it, and
 * drop the port file a previous TCP fallback left behind. `false` means the path
 * is not ours to take and the caller falls back to loopback TCP.
 *
 * The whole claim lives here because it is made twice — once outright, once after
 * clearing a stale path — and a fact added to one copy but not the other leaves a
 * recovered daemon reachable somewhere its fresh self is not.
 */
async function bindUnix(server: Server, paths: EndpointPaths, reclaimable: (error: unknown) => boolean): Promise<boolean> {
  let refusal = await refusedListen(server, paths.socket);
  if (refusal !== undefined && reclaimable(refusal)) {
    // Our own corpse: clear the path and take the address back. A live endpoint
    // or an unremovable path still requires the TCP fallback.
    try {
      unlinkSync(paths.socket);
    } catch {
      return false;
    }
    refusal = await refusedListen(server, paths.socket);
  }
  if (refusal !== undefined) return false;
  markSocketBound(paths.socket);
  try {
    unlinkSync(paths.port);
  } catch {}
  return true;
}

/** The error a bind refused with, or `undefined` when it took the address. */
async function refusedListen(server: Server, endpoint: string): Promise<unknown> {
  try {
    await listen(server, endpoint);
    return undefined;
  } catch (error: unknown) {
    return error;
  }
}

/** A bind refusal this process may clear: the address is taken and the lock on it
 *  is ours, so the path is a corpse of our own previous instance. */
function reclaimableSocket(orchDir: OrchDir, options: RpcServerOptions): (error: unknown) => boolean {
  return (error: unknown) => {
    if (!(error instanceof Error) || Reflect.get(error, "code") !== "EADDRINUSE") return false;
    return options.holdsDaemonLock ?? readDaemonLock(orchDir)?.pid === process.pid;
  };
}

async function startTcpServer(
  attach: (socket: Socket) => void,
  options: RpcServerOptions,
  paths: EndpointPaths,
): Promise<Server | undefined> {
  const port = companionTcpPort(options);
  if (port === undefined) return undefined;
  const tcpServer = createServer(attach);
  try {
    await listen(tcpServer, { host: LOOPBACK_HOST, port });
    const boundPort = boundTcpPort(tcpServer);
    writePortFile(paths.port, boundPort);
    return tcpServer;
  } catch (error: unknown) {
    try { tcpServer.close(); } catch {}
    options.onTcpError?.(error, port);
    return undefined;
  }
}

/** The loopback port bound beside the unix socket: the configured one, else an
 *  ephemeral one on Windows, where a client cannot stat an AF_UNIX socket path
 *  and needs the port file as its fallback dial to a live daemon. */
function companionTcpPort(options: RpcServerOptions): number | undefined {
  return options.tcpPort ?? (hostOs() === "windows" ? 0 : undefined);
}

/** The TCP endpoint orchd reports for a bound loopback port. */
function tcpEndpoint(port: number): string {
  return `tcp://${LOOPBACK_HOST}:${port}`;
}

/** Write the port file clients read to dial the loopback port. */
function writePortFile(file: string, port: number): void {
  writeFileSync(file, `${port}\n`, { mode: PRIVATE_FILE_MODE });
}

function tcpEndpointOf(tcpServer: Server | undefined): string | undefined {
  const address = tcpServer?.address();
  return address !== null && typeof address === "object" ? tcpEndpoint(address.port) : undefined;
}

function makeRpcServer(here: Here, 
  server: Server,
  tcpServer: Server | undefined,
  sockets: Set<Socket>,
  connectionCleanups: Set<() => void>,
  subscriptions: Set<Socket>,
  peers: Map<Socket, HostId>,
  streams: Map<Socket, CliStream>,
  watches: Map<Socket, Watch>,
  orchDir: OrchDir,
  bus: EventBus,
  unsubscribeBus: () => void,
  paths: { socket: string; port: string; token: string },
  transport: "unix" | "tcp",
  tcpEndpoint?: string,
): RpcServer {
  const close = async (): Promise<void> => {
    for (const cleanup of connectionCleanups) cleanup();
    for (const socket of sockets) socket.destroy();
    await Promise.all([server, tcpServer].filter((value): value is Server => value !== undefined).map((listener) => new Promise<void>((resolve) => {
      if (!listener.listening) return resolve();
      listener.close(() => resolve());
    })));
    try { unlinkSync(paths.socket); } catch {}
    try { unlinkSync(paths.port); } catch {}
    try { unlinkSync(paths.token); } catch {}
    unsubscribeBus();
    peers.clear();
    streams.clear();
    watches.clear();
    subscriptions.clear();
  };
  return {
    close,
    emit: (event) => bus.emit(event),
    subscriberCount: () => subscriptions.size,
    streamPids: () => [...new Set([...streams.values()].map((stream) => stream.pid))],
    watching: (agentId) => [...streams.values()].some((stream) => stream.watcher === agentId)
      || [...watches.values()].some((watch) => callerSelf(here, orchDir, { caller: watch.caller }).id === agentId),
    attachedBridgeCount: () => attachedBridgeKeys().length,
    transport,
    socketPath: paths.socket,
    portFile: paths.port,
    tcpEndpoint,
  };
}
