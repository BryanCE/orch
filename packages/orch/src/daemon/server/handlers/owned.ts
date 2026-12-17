import { globalSettings } from "../project-settings.ts";
// The agents a caller holds, by identity key: what `--all` on a drive verb means.
import { buildEntities } from "../../../entities/inventory.ts";
import { viewForKey } from "../../../shared/lookup.ts";
import { spawnedRecords } from "../../../presence/store.ts";
import { callerOwns } from "../../../policy/ownership.ts";
import { notDead } from "../../../types/presence.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { DaemonState } from "../state.ts";

export async function ownedAgents(state: DaemonState, params: ParamsOf<"owned-agents">): Promise<ResultOf<"owned-agents">> {
  const directory = state.directory;
  const views = spawnedRecords(directory);
  const keys = (await buildEntities(state.services.here, directory, globalSettings(state)))
    .filter((entity) => entity.presence !== null && (!params.live || notDead(entity.presence)))
    .filter((entity) => callerOwns(state.services.here, directory, params.caller, entity.key, viewForKey(views, entity.key)?.heldBy?.orchId ?? null))
    .map((entity) => entity.key);
  return { keys };
}
