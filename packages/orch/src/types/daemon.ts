import type { SessionAgentIdentity } from "./store.ts";
import type { Logger } from "./core.ts";
import type { StatusRow } from "./command.ts";
import type { NotifyEvent } from "../protocol/notify.ts";
import type { OrchDir } from "./core.ts";
import type { HostOs } from "./host.ts";
import type { DaemonServices, InstallSettingsManager } from "./services.ts";
import type { ModelCatalogue } from "./adapter.ts";
import type { PresenceEntry } from "./presence.ts";
import type { TaskRec } from "./queue.ts";
import type { DriveState } from "./agent.ts";
import type { AgentStatusRow } from "../store/status-rows.ts";
import type { IdentityMethod, ParamsOf, ResultOf, RpcMethod } from "../daemon/client/protocol.ts";
import type { WakeSignal } from "../daemon/server/wake.ts";
import type { HostGreeting, HostId, HostIdentity } from "./host.ts";
import type { ScreenConnection } from "./screen.ts";
import type { QuestionOption } from "../protocol/bridge.ts";
import type { OrchSettings } from "./settings.ts";

export interface LockRecord {
  pid: number;
  codeHash: string;
  startedAt: string;
  startToken?: string;
}

export type RpcEventEmitter = (event: NotifyEvent) => void;

export interface RpcRequestContext {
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

/** A driving session registration retains its identity fields and appends adoptable agents. */
export type RegisterSessionResponse = SessionAgentIdentity & { readonly unleased: readonly UnleasedAgent[]; readonly registrationWarning?: string };

export interface ClaimIdentityResponse {
  readonly id: string;
}

export type RpcHandler<M extends RpcMethod> = (params: ParamsOf<M>, emit: RpcEventEmitter, context: RpcRequestContext) => ResultOf<M> | Promise<ResultOf<M>>;
/** Complete: one handler per method, the identity handshake excluded (the server answers those itself). */
export type RpcHandlers = { readonly [M in Exclude<RpcMethod, IdentityMethod>]: RpcHandler<M> };

/** Where one daemon instance is reachable and how a caller proves itself: the
 *  unix socket path, the loopback port file beside it, and the token file. */
export interface EndpointPaths {
  socket: string;
  port: string;
  token: string;
}

export interface RpcServerOptions {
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

/** A place in one orchd's event log: a sequence number it issued, and the log it issued it in. */
export interface EventLogPlace {
  readonly seq: number;
  readonly log: string;
}

export interface ReplayResult {
  events: BufferedEvent[];
  gap: boolean;
  oldestSeq?: number;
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

export type DaemonLock = Pick<LockRecord, "pid" | "codeHash" | "startToken">;

/** The machine-wide rendezvous record. Its endpoint paths are the only address
 *  clients discover; orchDir scopes those endpoints to the owning store, and
 *  osSide records which side of an OS boundary the daemon is hosted on — the one
 *  fact a client on the other side cannot work out from the paths alone. */
export interface DaemonRegistration {
  readonly orchDir: OrchDir;
  readonly pid: number;
  readonly startToken: string;
  readonly osSide: HostOs;
  readonly socket: string;
  readonly token: string;
  readonly port: string;
}

export interface DaemonRegistrationResult {
  readonly acquired: boolean;
  readonly registration?: DaemonRegistration;
}

export interface DaemonCodeSkew {
  daemonHash: string;
  diskHash: string;
}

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
  /** Stop it and wait for the OS to reap it, up to `graceMs`. */
  kill(pid: number, graceMs: number): Promise<void>;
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

/** The `status` reply and the `--json` payload: rows carry ids, names travel once. */
export interface FleetStatus {
  readonly names: FleetNames;
  readonly rows: StatusRow[];
}

/** What an orchd answers a linked host's orchd about the agents that host asked it to run:
 *  their rows as they stand, and the place in its event log they were read at, so the asker
 *  holds that place and follows the log from exactly there. */
export interface PeerFleetStatus extends FleetStatus {
  readonly seq: number;
  readonly log: string;
}

export type PeerStatus = Pick<AgentStatusRow, "state" | "task" | "lastText" | "modelId" | "thinking" | "contextPercent" | "sessionPath" | "project">;

export interface PeerViewPeer {
  key: string;
  name: string;
  harness: string;
  spawnedBy: string | null;
  spawnedByName: string | null;
  worktree: string | null;
  branch: string | null;
  status: PeerStatus | null;
  result: string | null;
}

/** What one agent may see of another, as the `peer-view` RPC returns it. */
export interface PeerView {
  /** Live peers visible to the caller, including the status fields agents render. */
  peers?: PeerViewPeer[];
  /** The subset of the requested keys this caller is allowed to see. */
  visible: string[];
  /** Each visible peer's space, and the drive state to render beside it. */
  spaces: Record<string, string | null>;
  drive: Record<string, DriveState>;
}

/** One pending question as every client renders it. */
export interface PendingQuestionView {
  readonly questionId: string;
  readonly agentId: string;
  readonly key: string;
  readonly name: string | null;
  /** The host the asking agent runs on. */
  readonly host: HostIdentity;
  /** The space the asking agent is composed into; null when it is in none. */
  readonly space: string | null;
  readonly question: string;
  readonly options: QuestionOption[];
  readonly askedAt: number;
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
  tickMs: number;
  signal?: AbortSignal;
  once?: boolean;
  continuous?: boolean;
  /** Suppress human progress output for machine-readable callers. */
  json?: boolean;
  /** Settings for each loop iteration. The daemon passes its manager so reloads are seen. */
  settings: InstallSettingsManager;
  /** The settings of a project directory, or with null the install's alone. */
  settingsFor: DaemonServices["settingsFor"];
  models: ModelCatalogue;
  dispatch?: (entry: PresenceEntry, task: TaskRec) => Promise<void>;
  /** Emit canonical work lifecycle events through the daemon fan-out. */
  onEvent?: (event: NotifyEvent) => void;
  logger: Logger;
}
