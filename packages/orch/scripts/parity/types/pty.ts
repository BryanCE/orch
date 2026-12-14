// parity: live
import { call, printCalls } from "../calls.ts";
import { heldId } from "../../../src/types/pty.ts";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { placeLocation } from "../../../src/process-place.ts";
import { agentIdFromRow } from "../../../src/shared/agent-id.ts";

const host = hostIdentity();
const agent = placeLocation(agentIdFromRow("agent-1"), { host: host.id, cwd: "/work", since: 1 }, new Map());
if (agent.kind !== "here") throw new Error("expected the agent to run here");

printCalls([
  call("heldId", heldId, { kind: "agent", agent: agent.agent }),
  call("heldId", heldId, { kind: "login", id: "login-1" }),
]);
