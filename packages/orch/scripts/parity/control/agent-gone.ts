import { AgentGoneError, isAgentGone } from "../../../src/control/agent-gone.ts";
import { call, printCalls } from "../calls.ts";

const gone = new AgentGoneError("worker", "closed");
printCalls([
  call("agentGoneError", (error: AgentGoneError) => ({ target: error.target, message: error.message, name: error.name }), gone),
  call("isAgentGone", isAgentGone, gone),
  call("isAgentGone", isAgentGone, new Error("other")),
  call("isAgentGone", isAgentGone, null),
]);
