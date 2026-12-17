import { globalSettings } from "../project-settings.ts";
import { closeTargetsFor } from "../../../entities/close-targets.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { DaemonState } from "../state.ts";

export function closeTargets(state: DaemonState, params: ParamsOf<"close-targets">): Promise<ResultOf<"close-targets">> {
  return closeTargetsFor(state.services.here, 
    state.directory,
    globalSettings(state),
    params.caller,
    params.targets,
    params.all,
    (address, backendId) => state.services.logger.warn("close.unknown-backend", { backend: backendId, handle: address }),
  );
}
