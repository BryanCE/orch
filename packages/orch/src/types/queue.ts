/**
 * The queue domain: one task, its attempts, and the scope it was filed under.
 *
 * `TaskRow`/`AttemptRow` are the STORE's shapes: what a row holds, instants as
 * epoch millis. What a command hands back is `TaskRec`/`TaskAttemptRec`, beside
 * their schemas in src/protocol/shapes/queue.ts.
 */

/** Exactly one typed scope. The union makes two-at-once unconstructible. */
export type TaskScope =
  | { scopeAgentId: string; scopePackId?: never; scopeSpaceId?: never }
  | { scopePackId: string; scopeAgentId?: never; scopeSpaceId?: never }
  | { scopeSpaceId: string; scopeAgentId?: never; scopePackId?: never };

export type NewTask = TaskScope & {
  id: string;
  text: string;
  opts: unknown;
  enqueuedBy: string;
  createdAt?: number;
};

export interface TaskRow {
  id: string;
  text: string;
  opts: unknown;
  enqueuedBy: string;
  scopeAgentId: string | null;
  scopePackId: string | null;
  scopeSpaceId: string | null;
  createdAt: number;
}

/** A task whose scope names an agent, a pack or a space the store does not hold. */
export interface MissingTaskScope {
  readonly taskId: string;
  readonly kind: "agent" | "pack" | "space";
  readonly scopeId: string;
}

export interface AttemptRow {
  taskId: string;
  since: number;
  until: number | null;
  agentId: string;
  dispatchId: string;
  outcome: "done" | "failed" | null;
  result: unknown;
  error: string | null;
}

export const TASK_STATES = ["queued", "claimed", "done", "failed", "cancelled", "unrunnable"] as const;
export type TaskState = (typeof TASK_STATES)[number];

/** The same one-scope rule for a READ, phrased in the caller's vocabulary. */
export type ScopeQuery =
  | { agentId: string; packId?: never; spaceId?: never }
  | { packId: string; agentId?: never; spaceId?: never }
  | { spaceId: string; agentId?: never; packId?: never };




export interface TaskScopeSelection {
  agentId?: string;
  packId?: string;
  spaceId?: string;
}


