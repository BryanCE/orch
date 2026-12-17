import type { SessionAgentIdentity } from "./store.ts";
import type { Logger } from "./core.ts";
import type { NotifyEvent } from "../protocol/notify.ts";
import type { OrchDir } from "./core.ts";
import type { HostOs } from "./host.ts";
import type { DaemonRegistrationRecord, LockRecord } from "../protocol/discovery.ts";
import type { DaemonServices, GlobalSettingsManager } from "./services.ts";
import type { PresenceEntry } from "../protocol/shapes/fleet.ts";
import type { TaskRec } from "../protocol/shapes/queue.ts";
import type { ConnectionMethod, ParamsOf, ResultOf, RpcMethod } from "../protocol/methods.ts";
import type { WakeSignal } from "../daemon/server/wake.ts";
import type { HostId } from "./host.ts";
import type { HostGreeting } from "../protocol/shapes/host.ts";
import type { ScreenConnection } from "./screen.ts";
import type { OrchSettings } from "./settings.ts";
import type { DeliveryAck } from "./control.ts";

export type RpcEventEmitter = (event: NotifyEvent) => void;

/** What a handler may ask of the request it is answering. */
export interface RequestHooks {
  /** Runs `work` once this request's reply has been written to its socket. */
  afterReply(work: () => void): void;
}

export interface RpcRequestContext extends RequestHooks {
  readonly transport: "unix" | "tcp";
  readonly identity?: SessionAgentIdentity;
  /** The host whose orchd holds this connection over a link; absent for every local caller. */
  readonly peer?: HostId;
  /** The id a linked host sent this request under, to have it done once; absent otherwise. */
  readonly once?: string;
  /** The agent screens this connection is attached to. */
  readonly screens: ScreenConnection;
}

export interface UnleasedAgent {
  readonly id: string;
  readonly name: string;
}

export type RegisterSessionResponse = ResultOf<"register-session">;

export interface ClaimIdentityResponse {
  readonly id: string;
}

export type RpcHandler<M extends RpcMethod> = (params: ParamsOf<M>, emit: RpcEventEmitter, context: RpcRequestContext) => ResultOf<M> | Promise<ResultOf<M>>;
/** Complete: one handler per method, the identity handshake excluded (the server answers those itself). */
export type RpcHandlers = { readonly [M in Exclude<RpcMethod, ConnectionMethod>]: RpcHandler<M> };

/** Where one daemon instance is reachable and how a caller proves itself: the
 *  unix socket path, the loopback port file beside it, and the token file. */
export interface EndpointPaths {
  socket: string;
  port: string;
  token: string;
}

export interface RpcServerOptions {
  readonly now: () => number;
  /** How many bytes of events may wait for one subscriber; absent and nothing bounds it. */
  readonly subscriberQueueBytes?: () => number;
  /** Current monitor filters and rendering limits, read for each watched event. */
  readonly monitor?: () => OrchSettings["monitor"];
  /** Allow one stale unix endpoint to be removed during daemon boot. */
  holdsDaemonLock?: boolean;
  /** TCP port to bind on loopback alongside the unix socket. */
  tcpPort?: number;
  /** Report a TCP bind failure without taking down the unix listener. */
  onTcpError?: (error: unknown, port: number) => void;
  /** Logger used to contain failures in event subscribers. */
  logger: Logger;
  /** Report a bridge attach after its RPC reply has been written. */
  onBridgeAttached?: (key: string) => void;
  /** What this orchd answers a peer's `peer-hello` with; this host's own greeting by default. */
  greeting?: () => HostGreeting;
};

export interface BufferedEvent {
  seq: number;
  event: NotifyEvent;
}

export interface RpcServer {
  /** Stop accepting connections and remove the endpoint files. */
  close(): Promise<void>;
  /** Push an event to every connection subscribed with subscribe-events. */
  emit(event: NotifyEvent): void;
  /** How many connections currently hold a subscribe-events subscription. */
  subscriberCount(): number;
  /** The processes on this machine of the CLI streams (`orch events`, `orch monitor`) subscribed now. */
  streamPids(): number[];
  /** Whether the agent has a CLI stream open now, so a message event sent to it is seen. */
  watching(agentId: string): boolean;
  /** How many bridge keys currently have an attached connection. */
  attachedBridgeCount(): number;
  readonly transport: "unix" | "tcp";
  readonly socketPath: string;
  readonly portFile: string;
  readonly tcpEndpoint?: string;
}

export interface EventSubscription {
  close(): void;
  readonly lastSeq: () => number;
}

export type DaemonLock = Pick<LockRecord, "pid" | "codeHash" | "entrypoint" | "startToken">;

/** The machine-wide rendezvous record. Its endpoint paths are the only address
 *  clients discover; orchDir scopes those endpoints to the owning store, and
 *  osSide records which side of an OS boundary the daemon is hosted on — the one
 *  fact a client on the other side cannot work out from the paths alone. */
export type DaemonRegistration = Readonly<Omit<DaemonRegistrationRecord, "orchDir"> & { orchDir: OrchDir }>;

export interface DaemonRegistrationResult {
  readonly acquired: boolean;
  readonly registration?: DaemonRegistration;
}

/** The code the live orchd runs, against the file it runs from as that file is on disk now. */
export type DaemonCode =
  | { readonly state: "current"; readonly hash: string }
  | { readonly state: "stale"; readonly running: string; readonly disk: string };

/** A synchronous socket answer check supplied by the RPC layer (and by tests). */
export type SocketProbe = (socketPath: string) => boolean;

/**
 * What starts, checks and stops a process on ONE OS side.
 *
 * Windows and WSL are one machine and get one daemon: two would be two lease
 * tables, two identity spaces and two answers to who holds an agent. What
 * genuinely differs across the boundary is execution, not truth — so the far
 * side gets an executor behind the backend port, never a peer daemon.
 */
export interface OsExecutor {
  readonly osSide: HostOs;
  /** Start a detached process from `entrypoint`, answering with its pid. */
  start(entrypoint: string, args?: string[], orchDir?: OrchDir): number;
  /** Whether that process is still the instance it claims to be. */
  isAlive(pid: number, startToken?: string): boolean;
}

/** Ran the body on that side, or the answer that nothing can run there. */
export type OsSideExecution<T> =
  | { readonly outcome: "ran"; readonly value: T }
  | { readonly outcome: "answer"; readonly reason: "no-environment-role"; readonly exitCode: 0; readonly text: string };

/** Every display name the rows point at by id, each once. A holder with no row
 *  (a harness session) is here too. */
export interface FleetNames {
  readonly agents: Readonly<Record<string, string>>;
  readonly spaces: Readonly<Record<string, string>>;
}



/**
 * What the daemon's outbox reports for one delivery.
 *
 * `acked`  the bridge received and acknowledged the message.
 * `queued` the message was pushed down the bridge link, with its ack pending.
 * `failed` the delivery attempt did not complete; retry with backoff.
 * `gone`   the target agent no longer exists, so retrying is pointless.
 */
export type OutboxDelivery = "acked" | "queued" | "failed" | "gone";

export interface OutboxDeps {
  logger?: Logger;
  deliver(target: string, payload: unknown, id: string): Promise<OutboxDelivery>;
  now(): number;
  /** A row that fails this many attempts is closed as undeliverable. The gone signal is the fix for a dead agent; this is the backstop. */
  readonly maxAttempts: number;
}

/** The files one orchd instance owns while it runs. Orch defines these names, so
 *  they get exactly one definition site — same rule as the presence filenames. */
export interface DaemonDiscoveryFiles {
  /** Machine-wide registration; unlike the store this is shared by all clients. */
  readonly registration: string;
}

export interface DaemonRuntimeFiles {
  /** The backing-store ownership record (machine-wide admission is registration). */
  readonly lock: string;
  /** The unix socket orchd binds for RPC. */
  readonly socket: string;
  /** The TCP port orchd advertises where unix sockets are unavailable. */
  readonly port: string;
  /** Owner-readable credential for loopback TCP identity RPCs. */
  readonly token: string;
}

export interface SweepCounts {
  queue: number;
  outbox: number;
  control_outcomes: number;
  events: number;
  runs: number;
  /** JSONL history directories past the retention window. */
  ended_agents: number;
  logs: number;
}

export interface WorkOptions {
  orchDir: OrchDir;
  wake: WakeSignal;
  /** How long the loop waits with nothing to wake it before it sweeps and re-asks. */
  tickMs: () => number;
  /** The wall clock of the orchd that runs the loop. */
  now: () => number;
  signal?: AbortSignal;
  once?: boolean;
  continuous?: boolean;
  /** Suppress human progress output for machine-readable callers. */
  json?: boolean;
  /** Settings for each loop iteration. The daemon passes its manager so reloads are seen. */
  settings: GlobalSettingsManager;
  /** The settings of a project directory, or with null the global file's alone. */
  settingsFor: DaemonServices["settingsFor"];
  dispatch?: (entry: PresenceEntry, task: TaskRec) => Promise<void>;
  /** Record a task's prompt as a dispatch in the agent's outbox under its attempt's dispatch id,
   *  and deliver it: what that write is for the sender. */
  deliver: (key: string, text: string, id: string) => Promise<DeliveryAck>;
  /** Emit canonical work lifecycle events through the daemon fan-out. */
  onEvent?: (event: NotifyEvent) => void;
  logger: Logger;
}
