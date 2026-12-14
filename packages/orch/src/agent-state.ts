/**
 * Orch's agent-state vocabulary: the ONE place the set of states is written.
 *
 * A leaf on purpose — it imports nothing, so any module may read the vocabulary
 * without dragging in the adapter port (and without the import cycle that costs).
 * Every narrower view of a state is DERIVED from this list with `Extract`, never
 * re-spelled: a second literal union wearing the same name is how two different
 * meanings end up behind one identifier.
 */
export const AGENT_STATES = ["idle", "working", "waiting", "blocked", "asking", "done", "error", "aborted", "exited", "unknown"] as const;

export type AgentState = (typeof AGENT_STATES)[number];

/** The states a run ends in. A run in one has settled, whether or not its result report landed. */
const RUN_END_STATES: ReadonlySet<AgentState> = new Set<AgentState>(["done", "error", "aborted", "exited"]);

/** The states of an agent inside a turn, which an abort ends. */
const TURN_STATES: ReadonlySet<AgentState> = new Set<AgentState>(["working", "waiting", "blocked"]);

/** Whether a state is one inside a turn. */
export function isTurnState(value: unknown): boolean {
  return isAgentState(value) && TURN_STATES.has(value);
}

/** Whether a state is one a run ends in. */
export function isRunEndState(value: unknown): boolean {
  return isAgentState(value) && RUN_END_STATES.has(value);
}

/** Verify that an unknown value is one of orch's declared agent states. */
export function isAgentState(value: unknown): value is AgentState {
  return typeof value === "string" && AGENT_STATES.some((state) => state === value);
}

/** The declared state a value names, or `unknown`. */
export function agentStateFrom(value: unknown): AgentState {
  return isAgentState(value) ? value : "unknown";
}

/** A row's state, or "exited" for a row that is gone. */
export function displayStatusState(row: { readonly state: string; readonly alive: boolean; readonly exited: boolean }): string {
  return row.exited || !row.alive ? "exited" : row.state;
}
