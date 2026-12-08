import type { AgentState } from "../agent-state.ts";
import type { TokenTotals } from "./core.ts";
import type { HostIdentity } from "./host.ts";
import type { InstallSettings } from "./settings.ts";
import type { TaskState } from "./queue.ts";

/** What every event says about who it is about. */
export interface EventIdentity {
  readonly key: string;
  readonly ts: string;
  /** Stamped once by the daemon as the event is published; `(key, seq)` is the event's identity. */
  readonly seq?: number;
  readonly agent: string | null;
  readonly name?: string | null;
  readonly space?: string;
  readonly tab: string | null;
  readonly model: string | null;
  /** The host the agent runs on, this machine included. */
  readonly host: HostIdentity;
  readonly spawnedBy?: string;
  /** The orch id holding the open lease when the event was published; absent when nothing holds the agent. */
  readonly holder?: string;
  readonly spawnedByLabel?: string;
}

/** What a live agent reports about its run; present on transition and asking events only. */
export interface AgentActivity {
  readonly dispatchId?: string;
  readonly task?: string;
  readonly cost?: number;
  readonly lastError?: string;
  readonly lastText?: string;
  readonly reason?: string;
  readonly ctxPercent?: number;
  readonly tokens?: Readonly<TokenTotals>;
  readonly filesTouched?: readonly string[];
}

/** `from` is the sender's name; a steer or dispatch typed at a raw session has none. */
export interface NotifyMail { readonly id: string; readonly from: string | null; readonly text: string }

export type NotifyEvent =
  | (EventIdentity & AgentActivity & { readonly type: "transition"; readonly oldState: AgentState; readonly newState: Exclude<AgentState, "asking"> })
  | (EventIdentity & AgentActivity & { readonly type: "asking"; readonly oldState: AgentState; readonly newState: "asking"; readonly askCount: number; readonly gaveUp: boolean })
  | (EventIdentity & { readonly type: "message"; readonly newState: "message"; readonly dispatchId: string; readonly mail: NotifyMail })
  | (EventIdentity & { readonly type: "closed"; readonly oldState: AgentState; readonly newState: "closed" })
  /** One event of the agent's harness, as its extension reported it: the harness's own name for it and a capped summary. */
  | (EventIdentity & { readonly type: "harness"; readonly newState: "harness"; readonly event: string; readonly summary: string })
  | (EventIdentity & { readonly type: "task"; readonly oldState: TaskState; readonly newState: TaskState; readonly task: string; readonly lastError?: string });

/** A required configuration value collected for a notifier. */
export interface NotifierConfigField {
  /** Config key used by the notifier. */
  name: string;
  /** Human-readable prompt/label for the key. */
  label: string;
  description?: string;
  /** Whether setup and doctor should redact this value. */
  secret?: boolean;
};

/** Host-integration metadata kept separate from delivery behavior. */
export interface NotifierMetadata {
  requiredConfig: readonly NotifierConfigField[];
  description?: string;
};

/** Canonical host-integration contract. */
export interface Notifier {
  id: string;
  label: string;
  remediation?: string;
  metadata: NotifierMetadata;
  /** A rejected availability probe is treated as unavailable by the registry. */
  available(settings: InstallSettings | null): boolean | Promise<boolean>;
  /** Why it cannot deliver right now though it is set up to: what it delivers through is
   *  installed and enabled here, and is not running. Null when that is not the reason. Absent
   *  for a notifier that has no such state. */
  dormant?(settings: InstallSettings | null): string | null;
  deliver(event: NotifyEvent, config: Record<string, unknown>, settings: InstallSettings | null): Promise<boolean>;
};

export interface NotifierChoice {
  id: string;
  label: string;
  available: boolean;
  remediation: string;
  requiredFields: readonly NotifierConfigField[];
}

/** The transport a delivery needs, injected so the retry loop is testable without
 *  a running plexer and without sleeping on the real clock. */
export interface NotificationIo {
  send: (args: readonly string[]) => string;
  wait: (ms: number) => void;
}
