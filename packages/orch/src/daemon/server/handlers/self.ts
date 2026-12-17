// Who a caller is, answered by orchd from the credential it sent.
import { selfIdentityOf, spaceOfAgent } from "../../../identity/self.ts";
import { callerKindOf } from "../../../policy/caller.ts";
import { depthOf } from "../../../policy/provenance.ts";
import { agentView } from "../../../store/agent-view.ts";
import { agentById, hostById } from "../../../store/agent-rows.ts";
import { callerProcess } from "../../../store/interval-rows.ts";
import { presenceEntry } from "../../../presence/store.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

type StoredIdentity = NonNullable<ResultOf<"self">["stored"]>;

/** The process orchd keys this agent's liveness on, with its host. */
function storedProcess(here: Here, directory: OrchDir, id: string): StoredIdentity["process"] {
  // The caller's own process, wherever it registered from: a caller is placed by its process.
  const process = callerProcess(directory, id);
  if (process === undefined) return null;
  return {
    pid: process.pid,
    startToken: process.startToken,
    since: process.since,
    host: hostById(directory, process.host),
    liveness: presenceEntry(here, directory, id)?.liveness ?? "dead",
  };
}

/** Everything orchd stored for the row when it registered it. */
function storedIdentity(here: Here, directory: OrchDir, id: string): StoredIdentity | null {
  const row = agentById(directory, id);
  if (row === null) return null;
  return { process: storedProcess(here, directory, id), sessionToken: row.sessionToken, claimedAt: row.claimedAt };
}

export function callerSelf(here: Here, directory: OrchDir, params: ParamsOf<"self">): ResultOf<"self"> {
  const credential = params.caller;
  const id = selfIdentityOf(here, directory, credential)?.id ?? null;
  return {
    id,
    kind: callerKindOf(here, directory, credential),
    space: id === null ? null : spaceOfAgent(directory, id),
    view: id === null ? null : agentView(directory, id),
    depth: id === null ? 0 : depthOf((agentId) => agentView(directory, agentId), id),
    stored: id === null ? null : storedIdentity(here, directory, id),
  };
}
