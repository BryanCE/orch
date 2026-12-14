import { AGENT_STATES, agentStateFrom, displayStatusState, isAgentState, isRunEndState, isTurnState } from "../../src/agent-state.ts";
import { call, printCalls } from "./calls.ts";

const inputs: unknown[] = [...AGENT_STATES, "", "nope", "WORKING"];
const calls = inputs.flatMap((state) => [
  call("isTurnState", isTurnState, state),
  call("isRunEndState", isRunEndState, state),
  call("isAgentState", isAgentState, state),
  call("agentStateFrom", agentStateFrom, state),
]);
const rows = [
  { state: "working", alive: true, exited: false },
  { state: "working", alive: false, exited: false },
  { state: "working", alive: true, exited: true },
];

printCalls([...calls, ...rows.map((row) => call("displayStatusState", displayStatusState, row))]);
