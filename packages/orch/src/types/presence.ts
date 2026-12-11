import type { AdapterId } from "./adapter.ts";
import type { BackendId } from "./backend.ts";
import type { JsonRecord } from "./core.ts";
import type { PresenceEntry } from "../protocol/shapes/fleet.ts";
import type { StatusPatch } from "../protocol/shapes/reports.ts";

/** Whether an agent's process is alive. `unknown`: it runs on a linked host orch cannot ask
 *  right now. Unknown is never dead: nothing is reaped, closed or replaced for it. */
export const LIVENESS = ["alive", "dead", "unknown"] as const;
export type Liveness = (typeof LIVENESS)[number];


/** Whether an agent may still be running: alive, or on a host orch cannot ask right now.
 *  What everything that must not drop, close or replace a live agent asks. */
export function notDead(entry: PresenceEntry | null | undefined): boolean {
  return entry !== null && entry !== undefined && entry.liveness !== "dead";
}

/**
 * What a caller may state about an agent orch is registering or adopting.
 *
 * A1: the old `spawned` table welded identity, provenance, ownership and
 * environment into one wide row whose primary key was the PANE, so moving an
 * agent minted a new identity. These are the same facts as an argument list,
 * fanned out to the table that owns each one; nothing stores them together.
 * Reads go through {@link AgentView}, never back through a flat row.
 */
export interface AgentFacts {
  /** Harness the agent runs (`agents.harness_id`). */
  adapter?: AdapterId;
  /** Tuning — survives a move, so never environment. */
  model?: string;
  /** Environment: the plexer the agent is in. */
  backend?: BackendId;
  /** Environment: orch's own grouping. */
  space?: string;
  /** Environment: the plexer's shortcut to it. An agent without one is an agent
   *  without a shortcut, never one orch cannot reach. */
  handle?: string;
  name?: string;
  cwd?: string;
  worktree?: string;
  branch?: string;
  /** Ownership: the orch to lease it to. A lease, never a second id space. */
  owner?: string;
  /** Provenance: the agent that spawned it. Immutable once written. */
  spawnedBy?: string;
  /** Ignored: a spawner's label is READ from the spawner, never copied here. */
  spawnedByLabel?: string;
}

/** A presence protocol record. Domain name for the shared JSON record shape. */
export type PresenceRecord = JsonRecord;


/** The fields of a status report that describe the machine the agent runs on: its session
 *  file, the files it works on, its project directory, the extension build it loaded. Only an
 *  agent here writes them; on any other host they would name paths this machine does not have. */
export type MachineStatusField = "sessionPath" | "currentFile" | "filesTouched" | "project" | "extensionHash";

/** A status write that names no machine, for an agent wherever it runs: its state as orchd
 *  or another host's events learned it. */
export type PlaceFreeStatusPatch = Omit<StatusPatch, MachineStatusField> & Partial<Readonly<Record<MachineStatusField, never>>>;

