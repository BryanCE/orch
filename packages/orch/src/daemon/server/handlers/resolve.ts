import { globalSettings } from "../project-settings.ts";
// One target, resolved inside orchd for the caller the credential names.
import { lifecycleResolutionFor, type LifecycleResolution } from "../../../entities/lifecycle.ts";
import { placeAgentIfAny } from "../../../process-place.ts";
import { hostById } from "../../../store/agent-rows.ts";
import { resolveTargetFor } from "../../../entities/resolve.ts";
import { callerOwns } from "../../../policy/ownership.ts";
import { agentView } from "../../../store/agent-view.ts";
import { currentLease } from "../../../store/lease-rows.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { LifecyclePlace } from "../../../protocol/shapes/pane.ts";
import type { DaemonState } from "../state.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

function ownershipOf(here: Here, directory: DaemonState["directory"], credential: ParamsOf<"resolve-target">["caller"], key: string): { holder: string | null; callerOwns: boolean } {
  const holder = currentLease(directory, key)?.orchId ?? null;
  return { holder, callerOwns: callerOwns(here, directory, credential, key, holder) };
}

export async function resolveTargetEntity(state: DaemonState, params: ParamsOf<"resolve-target">): Promise<ResultOf<"resolve-target">> {
  const settings = globalSettings(state);
  const opts = { ...(params.all === true ? { all: true } : {}), ...(params.crossSpace === true ? { crossSpace: true } : {}) };
  const entity = await resolveTargetFor(state.services.here, state.directory, settings, params.caller, params.target, opts);
  return {
    entity,
    view: agentView(state.directory, entity.key),
    ...ownershipOf(state.services.here, state.directory, params.caller, entity.key),
  };
}

/** Where a resolved agent runs, as the caller is told it: the pane coordinates of one on this
 *  machine, or only the name of the host whose orchd acts on it. A target with no agent row is
 *  a pane this machine's plexer listed, so its coordinates are this machine's. */
function lifecyclePlace(here: Here, directory: DaemonState["directory"], resolution: LifecycleResolution): LifecyclePlace {
  const onThisHost: LifecyclePlace = { kind: "here", plexer: resolution.backendId, handle: resolution.handle };
  const place = placeAgentIfAny(here, directory, resolution.key);
  if (place === null) return onThisHost;
  switch (place.kind) {
    case "here":
      return onThisHost;
    case "linked":
      return { kind: "host", host: place.host.name };
    case "unreachable":
      return { kind: "host", host: hostById(directory, place.host)?.name ?? place.host };
    default: {
      const exhaustive: never = place;
      throw new Error(`unknown agent place ${String(exhaustive)}`);
    }
  }
}

export async function resolveLifecycleEntity(state: DaemonState, params: ParamsOf<"resolve-lifecycle">): Promise<ResultOf<"resolve-lifecycle">> {
  const resolution = await lifecycleResolutionFor(state.services.here, state.directory, globalSettings(state), params.caller, params.target);
  const { entity, key, view } = resolution;
  return { entity, key, view, place: lifecyclePlace(state.services.here, state.directory, resolution), ...ownershipOf(state.services.here, state.directory, params.caller, key) };
}
