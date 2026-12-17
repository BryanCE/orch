// What orchd records as it lets go of the PTYs it holds: a stop or a reload ends each one,
// and each agent in them ends saying why, so the host that asked for it reads the reason.
import { isAgentState } from "../../agent-state.ts";
import { writeAgentStatus } from "./status-report.ts";
import { agentView } from "../../store/agent-view.ts";
import { endAgent } from "../../store/agent-rows.ts";
import { placeHere } from "../../process-place.ts";
import { publishFromOrchd } from "./events.ts";
import { reexecSelf } from "./ownership.ts";
import { transitionEventFromRow } from "./status-events.ts";
import type { DaemonState } from "./state.ts";

/** End every live agent whose PTY this orchd holds, with `why` orchd is going as its reason,
 *  and publish its ending. Called before the PTYs go, so the events name live agents. */
export function endHeldAgents(state: DaemonState, why: string): void {
  const directory = state.directory;
  const reason = `orchd on ${state.services.here.host.name} ${why}, which ended the PTY it held`;
  for (const id of state.held.ids()) {
    // A login terminal is held too, and is no agent.
    if (agentView(directory, id)?.endedAt !== null) continue;
    const now = state.services.machine.now();
    const { previous, current } = writeAgentStatus(state.services.here, directory, placeHere(state.services.here, directory, id), { state: "exited", lastError: reason }, now);
    const was = previous !== undefined && isAgentState(previous.state) ? previous.state : "unknown";
    publishFromOrchd(state, transitionEventFromRow(directory, current, was, "exited", new Date(state.services.machine.now())));
    endAgent(directory, id, now, null);
  }
}

/** Hand orchd over to the code installed now: a reload, or the end of orch update. The new
 *  process holds none of these PTYs, so each agent in one ends, saying why. The caller runs
 *  it once the reply that asked for it has been written. */
export function restartOrchd(state: DaemonState): void {
  endHeldAgents(state, "restarted");
  void state.server?.close().then(() => reexecSelf(state.directory, state.services.machine.environ(), state.services.machine.getenv));
}
