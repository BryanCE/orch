import { globalSettings } from "../project-settings.ts";
// The fleet as orchd holds it, served whole: a command reads views, presence
// and entities from one answer instead of opening the store.
import { buildEntities, sortEntities } from "../../../entities/inventory.ts";
import { resolveTargetFor } from "../../../entities/resolve.ts";
import { loadPresence, presenceEntry } from "../../../presence/store.ts";
import { callerKindOf } from "../../../policy/caller.ts";
import { scopeCapacity } from "../../../policy/capacity.ts";
import { agentViews } from "../../../store/agent-view.ts";
import { selectRun, selectRuns } from "../../../store/run-rows.ts";
import { selectAgentStatus } from "../../../store/status-rows.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { CallerCredential } from "../../../protocol/shapes/caller.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { DaemonState } from "../state.ts";
import { heldCapacity } from "../capacity.ts";
import { phaseClock } from "../phase-clock.ts";
import { recordedProcessIsLive } from "../../../process-place.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

export async function fleetSnapshot(state: DaemonState, params: ParamsOf<"fleet">): Promise<ResultOf<"fleet">> {
  const directory = state.directory;
  const settings = globalSettings(state);
  const clock = phaseClock();
  const views = agentViews(directory);
  clock.lap("views");
  const presence = [...loadPresence(state.services.here, directory).values()];
  clock.lap("presence");
  const entities = sortEntities(await buildEntities(state.services.here, directory, settings, { skipBackends: params?.skipBackends === true }));
  clock.lap("entities");
  state.services.logger.trace("fleet.phases", clock.phases());
  return { views, presence, entities };
}

/** A reaped agent has no presence, only history; an operator may still read it by exact key. */
function reapedExactKey(here: Here, directory: OrchDir, credential: CallerCredential, target: string): boolean {
  return callerKindOf(here, directory, credential) === "operator"
    && presenceEntry(here, directory, target) === undefined
    && selectRuns(directory, { agentKey: target, limit: 1 }).length > 0;
}

export function capacityOf(state: DaemonState, params: ParamsOf<"capacity">): ResultOf<"capacity"> {
  return scopeCapacity(heldCapacity(state.services.here, state.directory, globalSettings(state)), params);
}

export async function runsOf(state: DaemonState, params: ParamsOf<"runs">): Promise<ResultOf<"runs">> {
  const directory = state.directory;
  const target = params.target;
  const agentKey = target === undefined ? undefined
    : reapedExactKey(state.services.here, directory, params.caller, target) ? target
    : (await resolveTargetFor(state.services.here, directory, globalSettings(state), params.caller, target)).key;
  return { runs: selectRuns(directory, { ...(agentKey === undefined ? {} : { agentKey }), ...(params.limit === undefined ? {} : { limit: params.limit }) }) };
}

export function runOf(directory: OrchDir, params: ParamsOf<"run">): ResultOf<"run"> {
  return { run: selectRun(directory, params.dispatchId) ?? null };
}

export function agentStatusOf(directory: OrchDir, params: ParamsOf<"agent-status">): ResultOf<"agent-status"> {
  return { status: selectAgentStatus(directory, params.target) ?? null };
}

export function processLive(here: Here, directory: OrchDir, params: ParamsOf<"process-live">): ResultOf<"process-live"> {
  return { live: recordedProcessIsLive(here, directory, params.target) };
}
