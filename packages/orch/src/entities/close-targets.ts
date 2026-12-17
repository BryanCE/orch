import { getBackend } from "../backends/registry.ts";
import { lifecycleResolutionFor } from "./lifecycle.ts";
import { addressOf, indexPresenceById } from "../shared/lookup.ts";
import { callerAuthority, refuseClose, sweeps } from "../policy/close-authority.ts";
import { callerKindOf } from "../policy/caller.ts";
import { selfIdentityOf } from "../identity/self.ts";
import { agentView, liveAgentViews, paneOf } from "../store/agent-view.ts";
import { currentProcess } from "../store/interval-rows.ts";
import { hostById } from "../store/agent-rows.ts";
import { hostOfPlace, placeAgentIfAny } from "../process-place.ts";
import { loadPresence } from "../presence/store.ts";
import type { Backend, BackendHandle } from "../types/backend.ts";
import type { OrchDir } from "../types/core.ts";
import type { CallerCredential } from "../protocol/shapes/caller.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { HereAgent } from "../types/agent-place.ts";
import type { CloseTargetWire } from "../protocol/shapes/fleet.ts";
import type { Here } from "../protocol/shapes/host.ts";


/** Where a close target runs, read through the agent placed there. */
type TargetPlace = Pick<CloseTargetWire, "backendId" | "handle" | "recorded" | "host">;

/** The machine-specific half of an agent this orchd runs, read through its `HereAgent`: its
 *  pane, and the launch identity from its process interval. Presence status carries liveness
 *  only and can never authorize a signal. */
function hereTarget(here: Here, orchDir: OrchDir, agent: HereAgent): TargetPlace {
  const pane = paneOf(orchDir, agent);
  const row = currentProcess(orchDir, agent);
  return { backendId: pane.plexer, handle: pane.handle, host: here.host, recorded: row === undefined ? null : { pid: row.pid, startToken: row.startToken } };
}

/** Where a close target runs. An agent here carries its pane and recorded process; one on
 *  another host carries only that host, whose orchd ends it over its link. A target with no
 *  agent row is a pane this machine's plexer listed (`listed`), so it is on this host. */
function targetPlace(here: Here, orchDir: OrchDir, key: string, listed: Pick<CloseTargetWire, "backendId" | "handle">): TargetPlace {
  const place = placeAgentIfAny(here, orchDir, key);
  if (place === null) return { ...listed, host: here.host, recorded: null };
  if (place.kind === "here") return hereTarget(here, orchDir, place.agent);
  // `agent_hosts.host_id` references `hosts`, so the row is there.
  const host = hostById(orchDir, hostOfPlace(place));
  if (host === null) throw new Error(`${key} runs on host ${hostOfPlace(place)}, which the store does not hold`);
  return { backendId: null, handle: null, host, recorded: null };
}

type CloseWarn = (address: string, backendId: string | null) => void;

/** Render a native handle without falling back to Object.prototype.toString. */
function describeHandle(handle: BackendHandle): string {
  return typeof handle === "string" ? handle : handle.toString();
}

/** Whether the environment still lists this handle (U1). An environment that
 *  cannot answer says nothing either way, so the recorded handle stands. */
async function plexerStillHasPane(backend: Backend | null, handle: BackendHandle): Promise<boolean | null> {
  const inventory = backend?.placementInventory;
  if (!inventory) return null;
  try {
    return (await inventory.list()).some((entry) => describeHandle(entry.handle) === describeHandle(handle));
  } catch {
    return null;
  }
}

/** Every live store record, before close authority filters it. */
function sweptCloseTargets(here: Here, orchDir: OrchDir, warn: CloseWarn): Promise<CloseTargetWire[]> {
  const presence = indexPresenceById(loadPresence(here, orchDir).values());
  return Promise.all(liveAgentViews(orchDir).map((view) => {
    const address = addressOf(view, presence);
    return closeTargetAt(here, view.name ?? address, address, targetPlace(here, orchDir, view.id, { backendId: null, handle: null }), warn);
  }));
}

/** One live agent as a close target, from where it runs alone: no caller, no authority. An
 *  agent on another host has no pane here to check, and its close goes over the link. */
async function closeTargetAt(here: Here, name: string, address: string, place: TargetPlace, warn: CloseWarn): Promise<CloseTargetWire> {
  const onThisHost = place.host.id === here.host.id;
  const backend = place.backendId === null ? null : getBackend(place.backendId) ?? null;
  if (onThisHost && backend === null) warn(address, place.backendId);
  const paneState = place.handle === null ? false : await plexerStillHasPane(backend, place.handle);
  return {
    ...place,
    key: address,
    name,
    // Unknown inventory still permits a real recorded handle to be handed to
    // the plexer; a null handle is never replaced with the agent id.
    placeKnown: place.handle !== null && paneState !== false,
  };
}

/** An agent this host runs, as a close target, for a close a linked host's orchd ruled on;
 *  null when it has no row or has already ended. */
export async function closeTargetOfAgent(here: Here, orchDir: OrchDir, agent: HereAgent, warn: CloseWarn): Promise<CloseTargetWire | null> {
  const view = agentView(orchDir, agent.id);
  if (view?.endedAt !== null) return null;
  return await closeTargetAt(here, view.name ?? agent.id, agent.id, hereTarget(here, orchDir, agent), warn);
}

/** Resolve targets named on the command line through the daemon's lifecycle seam. */
function namedCloseTargets(here: Here, 
  orchDir: OrchDir,
  settings: OrchSettings,
  credential: CallerCredential,
  positional: readonly string[],
): Promise<CloseTargetWire[]> {
  return Promise.all(positional.map(async (target) => {
    const resolved = await lifecycleResolutionFor(here, orchDir, settings, credential, target);
    const place = targetPlace(here, orchDir, resolved.key, { backendId: resolved.entity.backend, handle: resolved.entity.paneId });
    const backend = place.backendId === null ? null : getBackend(place.backendId) ?? null;
    return {
      ...place,
      key: resolved.key,
      name: resolved.view?.name ?? resolved.entity.name ?? resolved.key,
      // A pane-capable backend's stale registry row may outlive its pane. Do
      // not invoke a provider with an opaque identity handle in that case.
      placeKnown: backend !== null && place.handle !== null
        && (backend.placementInventory === null || resolved.entity.paneId !== null),
    };
  }));
}

export async function closeTargetsFor(here: Here, 
  orchDir: OrchDir,
  settings: OrchSettings,
  credential: CallerCredential,
  positional: readonly string[],
  all: boolean,
  warn: CloseWarn,
): Promise<{ targets: CloseTargetWire[]; refusal: string | null }> {
  const self = selfIdentityOf(here, orchDir, credential);
  const authority = callerAuthority(callerKindOf(here, orchDir, credential), self);
  if (authority === null) return { targets: [], refusal: "cannot close: this caller is not the human and has no orch row. Run orch whoami to register it, then retry." };
  const named = await namedCloseTargets(here, orchDir, settings, credential, positional);
  const refusal = named
    .map((target) => refuseClose(orchDir, authority, target.key))
    .find((reason) => reason !== null) ?? null;
  if (refusal !== null) return { targets: [], refusal };
  // A sweep takes only the caller's own tree, the human's too; a named target is refused when not the caller's.
  const swept = all && self !== null
    ? (await sweptCloseTargets(here, orchDir, warn)).filter((target) => sweeps(orchDir, self.id, target.key))
    : [];
  return { targets: [...swept, ...named], refusal: null };
}
