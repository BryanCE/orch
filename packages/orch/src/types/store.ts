// Type-only: `typeof` over a runtime binding, erased at compile time, so this
// creates no runtime edge out of the types layer.
import type { ENVIRONMENT_AXES } from "../store/agent-view.ts";
import type { OutboxPayload } from "../protocol/bridge.ts";
import type { CallerKind } from "./policy.ts";
import type { HostId } from "./host.ts";
import type { HostIdentity } from "../protocol/shapes/host.ts";
import type { EnrolledKey } from "../protocol/shapes/grants.ts";
import type { SpawnRegistration } from "../protocol/shapes/spawn.ts";

export interface AgentInput {
  id: string;
  spawnedBy?: string | null;
  harnessId: string;
  /** The host the agent runs on, this machine included, and the directory it runs in there:
   *  its first `agent_hosts` row, written with the agent row. */
  host: HostIdentity;
  cwd: string;
  name: string;
  label?: string | null;
  createdAt: number;
}

export interface AgentEnding { endedAt: number; closedBy: string | null }

/** The pane a live agent is recorded in: its plexer and the handle open there. */
export interface RecordedPane {
  readonly agentId: string;
  readonly plexerId: string;
  readonly handle: string;
}

/** What the store file holds, read without opening it for writes. */
export type StoreInspection =
  | { readonly kind: "absent" }
  | { readonly kind: "unreadable"; readonly reason: string }
  /** The file has no record of orch's migrations. */
  | { readonly kind: "unmigrated" }
  | { readonly kind: "incomplete"; readonly missingTables: readonly string[] }
  | { readonly kind: "healthy"; readonly appliedMigrations: number };

export interface SessionAgentIdentity {
  readonly id: string;
  readonly label: string;
  readonly kind: "session";
}

export interface SessionAgentInput {
  pid: number;
  startToken: string;
  /** The harness's own stable session token, when it exports one. It, not the
   *  process pair, is what keeps ONE session on ONE agent id for its whole life. */
  sessionToken?: string | null;
  harnessId: string;
  cwd: string;
  label: string;
  /** The host the session's process runs on, as that host names itself. */
  host: HostIdentity;
  /** Plexer observed by the registering session, when it runs in one. */
  plexerId?: string | null;
  plexerVersion?: string | null;
  /** The place the session occupies in that plexer. Recorded so a spawn lands
   *  beside the caller by reading the store, never by sniffing the plexer. */
  handle?: string | null;
  /** The space the caller registered in. Optional (A7): a session in no space
   *  records no row, which is an answer and not a missing value. */
  space?: string | null;
  /** The live agent this session started inside, such as the terminal a harness was typed
   *  into. Written once, when the row is minted; provenance never changes after. */
  spawnedBy?: string | null;
  now: number;
}

export interface AgentRow {
  id: string;
  spawnedBy: string | null;
  rootAgentId: string;
  harnessId: string;
  name: string;
  label: string | null;
  kind: CallerKind;
  claimedAt: number | null;
  sessionToken: string | null;
  createdAt: number;
  ending?: AgentEnding | null;
}


export type ClaimResult =
  | { kind: "stamped" }
  | { kind: "unchanged" }
  | { kind: "refused"; reason: "unknown-agent" | "claimed-by-other" };

export interface HostPlexerRow {
  hostId: HostId;
  plexerId: string;
  since: number;
  until: number | null;
  version: string;
}

/** Where an agent is — DERIVED from {@link ENVIRONMENT_AXES}, never written out
 *  a second time. Every field is nullable because an axis that has no row is
 *  genuinely absent: a headless agent has no handle, and that is an answer, not
 *  a missing value to paper over. */
/** The axis names {@link ENVIRONMENT_AXES} declares. Derived from that list, so
 *  it can never name a different set (A15). */
export type EnvironmentAxisKey = (typeof ENVIRONMENT_AXES)[number]["key"];

/** The axes every agent has: the host it runs on and the directory it runs in there, from its
 *  open `agent_hosts` row. Never null: no absence stands for a place. */
export interface AgentLocationAxes {
  readonly host: HostIdentity;
  readonly cwd: string;
}





export interface StoredCatalogue {
  /** `binaryStamp` of the harness that answered; a different stamp means a new binary. */
  binary: string | null;
  at: number;
  stdout: string;
}

export interface StoredEvent {
  seq: number;
  ts: number;
  event: unknown;
}

/** Every action requiring consent. A union, so adding one fails to compile until
 *  it has a sentence a human can read. */
export const GRANT_KINDS = ["spawn.new-space", "command.run", "garm.signing", "signer.test"] as const;

export type GrantKind = (typeof GRANT_KINDS)[number];

/** The signers that prove the human: a TPM key unlocked with a PIN, garm's own PIN key, or
 *  Windows Hello. */
export const SIGNER_KINDS = ["tpm", "pin", "hello"] as const;
export type SignerKind = (typeof SIGNER_KINDS)[number];

export const KEY_ALGORITHMS = ["rsa-pkcs1-sha256", "ecdsa-p256-sha256"] as const;
export type KeyAlgorithm = (typeof KEY_ALGORITHMS)[number];


/** The signer the human set in garm: which kind, the name the key lives under, and its public half. */
export interface GrantSigner {
  readonly kind: SignerKind;
  readonly keyName: string;
  readonly key: EnrolledKey;
}

/** Which layer approves grants: orch's own (level 1), or garm (level 2, recommended). */
export const GRANT_LAYERS = ["orch", "garm"] as const;
export type GrantLayer = (typeof GRANT_LAYERS)[number];

/** orch's own grants, level 1: the human's answer in their own terminal approves one. */
export interface OrchGrants {
  readonly kind: "orch";
}

/** How the human chose to approve grants: orch's own grants, or a signer garm holds. Until the
 *  human chooses, none is approved at all. */
export type GrantSigning = OrchGrants | GrantSigner;

/** What the human can choose on the grants.signer row. */
export type SigningChoice = OrchGrants["kind"] | SignerKind;

/**
 * One consequential action. `params` is the whole truth of what will execute:
 * the approval renders from it and the binding hash covers it, so a field left
 * out is a field the human never saw and the gate never checked.
 */
export interface GrantAction {
  readonly kind: GrantKind;
  readonly params: Readonly<Record<string, string>>;
}


export interface TuningValues { model:string; thinking?:string|null }

export interface OutboxMessageInput {
  id: string;
  target: string;
  payload: OutboxPayload;
  createdAt?: number;
}

/**
 * `pending`   no channel has taken it yet.
 * `awaiting`  handed to a channel whose reader acks separately; open, but sent.
 * `delivered` settled.
 * The middle state is what tells "nothing would take this write" apart from
 * "the agent has not read it yet" — collapsing them made every write look
 * unapplied to its caller.
 */
/** `undeliverable` is terminal like `delivered`: the agent it was written for is
 *  gone, and no number of retries brings it back. */
export type OutboxState = "pending" | "awaiting" | "delivered" | "undeliverable";

export interface OutboxMessage {
  id: string;
  target: string;
  payload: OutboxPayload;
  state: OutboxState;
  attempts: number;
  createdAt: number;
  nextAttemptAt: number;
}

/** What an agent did with one control command. `error` absent means it applied. */
export interface ControlOutcomeRecord{id:string;agentId:string;command:string;requested:unknown;settledAt:number;error?:string}





/**
 * The reference a spawning orchd keeps for an agent it asked a linked host to run.
 *
 * The agent's process, environment, logs and runs live on `host`, in that host's
 * store. Here it is the agent row, its spawner's lease, the tuning it was launched
 * with, and the host it runs on: no process, no handle, no plexer.
 */
export type HostedSpawnRegistration = Pick<SpawnRegistration, "form" | "key" | "harnessId" | "cwd" | "project" | "name" | "model" | "thinking" | "spawner" | "now"> & {
  /** The linked host that runs it, as that host names itself. */
  readonly host: HostIdentity;
};

export type LeaseReleaseReason = "released" | "handoff" | "adopted" | "expired";

export interface Lease {
  readonly id: number;
  readonly agentId: string;
  readonly orchId: string;
  readonly since: number;
  readonly until: number | null;
  readonly releaseReason: LeaseReleaseReason | null;
}


