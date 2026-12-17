/**
 * Domain model for orch's pi-orchestrator integration: the pack as one pi
 * session sees it when that session is the MAIN harness driving orch.
 *
 * Adapted from Ben Davis's subagents extension (davis7dotsh/my-pi-setup,
 * extensions/subagents/src/domain.ts): the same normalized-event → folded
 * snapshot shape, but the events are orch daemon transitions and the agents
 * are orch-owned panes, not in-process subagent runs.
 */
import { Data } from "effect";
import type { NotifyEvent } from "orch/core/protocol/notify.ts";
import { MS_PER_SECOND, SECONDS_PER_MINUTE } from "orch/core/units.ts";

/** The name an event's agent goes by on the board: its label, else its harness, else its key. */
export function transitionName(event: NotifyEvent): string {
  const name = event.name ?? event.agent;
  return typeof name === "string" && name !== "" ? name : event.key;
}

/** States that should pull the operator's attention the moment they are entered. */
export const ALERT_STATES: ReadonlySet<string> = new Set(["blocked", "asking", "error", "aborted"]);

/** States meaning the agent is not currently running a turn. */
export const SETTLED_STATES: ReadonlySet<string> = new Set(["done", "idle", "error", "aborted", "exited"]);

/** The time since an instant in epoch millis, as `4m05s` or `12s`. */
export function formatElapsed(since: number, now: number): string {
  const totalSeconds = Math.max(0, Math.round((now - since) / MS_PER_SECOND));
  const minutes = Math.floor(totalSeconds / SECONDS_PER_MINUTE);
  const seconds = totalSeconds % SECONDS_PER_MINUTE;
  return minutes > 0 ? `${minutes}m${seconds.toString().padStart(2, "0")}s` : `${seconds}s`;
}

// --- Errors -------------------------------------------------------------------

export class PackSendError extends Data.TaggedError("PackSendError")<{
  readonly message: string;
}> {}

export class PackAbortError extends Data.TaggedError("PackAbortError")<{
  readonly message: string;
}> {}
