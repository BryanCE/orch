import type { Machine } from "orch/core/machine.ts";
import type { Effect, Stream } from "effect";
import type { PackAbortError, PackSendError } from "./domain.ts";
import type { DaemonLink } from "orch/core/types/agent.ts";
import type { OrchDir } from "orch/core/types/core.ts";
import type { NotifyEvent } from "orch/core/protocol/notify.ts";
import type { SessionLookup } from "orch/core/types/agent-read.ts";

/** Presence-store facts that events do not carry, refreshed on read. */
export interface PackEnrichment {
  readonly cwd?: string;
  readonly thinking?: string;
  readonly usage?: { readonly tokens?: number; readonly contextWindow?: number; readonly percent?: number };
  readonly lastText?: string;
  readonly asking?: { readonly question: string; readonly id: string };
}

/**
 * The manager folds `PackTransition`s into one snapshot per agent. This is
 * everything the status line and both TUI views read.
 */
export interface PackSnapshot {
  readonly key: string;
  readonly name: string;
  readonly state: string;
  readonly model: string | null;
  readonly task: string;
  readonly lastError?: string;
  readonly cost?: number;
  readonly dispatchId?: string;
  readonly createdAt: number;
  readonly lastTransitionAt: number;
  /** The event that put the agent in its current state; an alert is spelled from it. */
  readonly lastEvent: NotifyEvent;
  /** Presence facts, refreshed lazily; may lag the event stream. */
  readonly info: PackEnrichment;
}

export interface OrchSeatOptions {
  readonly machine: Machine;
  readonly orchDir: OrchDir;
  /** This session's orch identity, once presence has minted it. */
  readonly ownKey: () => string | undefined;
}

/** Synchronous bridge for the TUI. Snapshots are live objects; do not mutate. */
export interface PackReadView {
  list(): readonly PackSnapshot[];
  get(key: string): PackSnapshot | undefined;
  size(): number;
  /** Any-change notification (status line, dashboard). */
  subscribe(listener: () => void): () => void;
  /** Per-agent notification (takeover view). */
  subscribeTo(key: string, listener: () => void): () => void;
  /** Fire-and-forget: message/continue an agent (takeover input). */
  requestSend(key: string, text: string): void;
  /** Fire-and-forget: abort an agent's current turn (dashboard `x`, takeover). */
  requestAbort(key: string): void;
  /** Refresh one agent's presence facts now (takeover open). */
  refresh(key: string): void;
  /** One agent's session, read by orchd wherever the agent runs. Undefined when orchd did not answer. */
  readSession(key: string): Promise<SessionRead | undefined>;
}

/** An agent's session as orchd read it, and the host it was read on (null: this host). */
export interface SessionRead {
  readonly host: string | null;
  readonly lookup: SessionLookup;
}

export interface PackManagerShape {
  send(key: string, text: string): Effect.Effect<string, PackSendError>;
  readonly view: PackReadView;
  readonly disposeAll: Effect.Effect<void>;
}

export interface PackRuntime {
  readonly manager: PackManagerShape;
  dispose(): Promise<void>;
}

export interface PackSourceShape {
  /** Every daemon transition, unfiltered; the manager applies the identity wall. */
  readonly transitions: Stream.Stream<NotifyEvent>;
  /** This session's own identity; the pack is the agents THIS key spawned. */
  ownKey(): string | undefined;
  /** Presence facts for one agent, asked of orchd. */
  enrich(key: string): Promise<PackEnrichment>;
  /** Message or continue one agent through its daemon link. */
  send(key: string, text: string): Effect.Effect<string, PackSendError>;
  /** Cancel one agent's current turn through orchd's control dispatcher. */
  abort(key: string): Effect.Effect<void, PackAbortError>;
  /** One agent's session, read by orchd wherever the agent runs. */
  readSession(key: string): Promise<SessionRead | undefined>;
}

export interface PackSourceConfig {
  readonly now: () => number;
  readonly orchDir: OrchDir;
  readonly requestTimeoutMs: number;
  readonly ownKey: () => string | undefined;
  readonly daemon: DaemonLink;
}

export interface TranscriptCache {
  /** The last session read: undefined before the first answer, null when orchd did not answer. */
  read?: SessionRead | null;
  /** When the last read was started. */
  readAt: number;
  /** Whether a read is in flight. */
  reading: boolean;
  /** The read and width `lines` were rendered from. */
  rendered?: SessionRead | null;
  width: number;
  lines: string[];
}
