import { announceUnleasedAgents, nonEmpty } from "../../../../src/daemon/client/registration.ts";
import { call, printCalls } from "../../calls.ts";

const registered: { id: string; label: string; kind: "session"; unleased: { id: string; name: string; }[]; registrationWarning?: string } = {
  id: "session-1",
  label: "operator",
  kind: "session",
  unleased: [{ id: "agent-1", name: "worker" }, { id: "agent-2", name: "reviewer" }],
};
function nonEmptyValue(value: string): string | null {
  return nonEmpty(value) ?? null;
}
function announced(identity: typeof registered): string {
  let output = "";
  announceUnleasedAgents(identity, (text) => { output += text; });
  return output;
}
printCalls([
  call("nonEmptyValue", nonEmptyValue, ""),
  call("nonEmptyValue", nonEmptyValue, "value"),
  call("announced", announced, { ...registered, unleased: [] }),
  call("announced", announced, registered),
]);
