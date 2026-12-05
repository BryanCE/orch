/** Facts about src/agent-state.ts: every declared state and a set of values that name none, and
 *  what agentStateFrom, isRunEndState and isTurnState answer for each. */
import { AGENT_STATES, agentStateFrom, isRunEndState, isTurnState, type AgentState } from "../../../src/agent-state.ts";
import { bendBool, bendDef, bendList, bendString, type FactsFile } from "../bend.ts";

const STATE_TERMS: Record<AgentState, string> = {
  idle: "AgentStates.AgentIdle{}",
  working: "AgentStates.AgentWorking{}",
  waiting: "AgentStates.AgentWaiting{}",
  blocked: "AgentStates.AgentBlocked{}",
  asking: "AgentStates.AgentAsking{}",
  done: "AgentStates.AgentDone{}",
  error: "AgentStates.AgentError{}",
  aborted: "AgentStates.AgentAborted{}",
  exited: "AgentStates.AgentExited{}",
  unknown: "AgentStates.AgentUnknown{}",
};

/** Values that name no state: a near miss of each kind, and the non-strings. */
const JUNK: readonly unknown[] = ["", "Idle", "done ", "running", null, 0, undefined];

/** A junk value as AgentStates.domain() spells it. */
function shown(value: unknown): string {
  return typeof value === "string" ? JSON.stringify(value) : String(value);
}

function row(input: string, value: unknown): string {
  const fields = [input, STATE_TERMS[agentStateFrom(value)], bendBool(isRunEndState(value)), bendBool(isTurnState(value))];
  return `AgentStates.AgentRow{${fields.join(", ")}}`;
}

export function facts(): FactsFile {
  const rows = [
    ...AGENT_STATES.map((state) => row(`AgentStates.AgentNamed{${STATE_TERMS[state]}}`, state)),
    ...JUNK.map((value) => row(`AgentStates.AgentJunk{${bendString(shown(value))}}`, value)),
  ];
  return {
    topic: "AgentStates",
    defs: [bendDef("Every state and junk value, and what src/agent-state.ts answers for it.", "agent_state_rows", "List<AgentStates.AgentRow>", bendList(rows))],
  };
}
