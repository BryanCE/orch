import type { OrchDir } from "../types/core.ts";
import type { CallerCredential } from "../protocol/shapes/caller.ts";
import type { Entity } from "../protocol/shapes/fleet.ts";
import { checkWall } from "../policy/space.ts";
import { selfIdentityOf } from "../identity/self.ts";
import { callerKindOf } from "../policy/caller.ts";
import { holdsLease } from "../store/lease-rows.ts";
import { ambiguousTargetRefusal, die } from "../refusal.ts";
import type { OrchSettings } from "../types/settings.ts";
import { buildEntities } from "./inventory.ts";
import { scopeEntitiesToSpaceFor } from "./space.ts";
import { notDead } from "../types/presence.ts";
import type { Here } from "../protocol/shapes/host.ts";

function dedupeEntities(entities: Entity[]): Entity[] {
  const seen = new Set<string>();
  return entities.filter((entity) => !seen.has(entity.key) && !!seen.add(entity.key));
}

function ambiguous(target: string, entities: Entity[]): never {
  // U3: one wording, built in one place (src/refusal.ts). This site is the one
  // an ambiguous `orch dispatch` hits, and it used to print a bare list.
  throw ambiguousTargetRefusal(target, entities.map((entity) => ({
    key: entity.key,
    name: entity.name,
    detail: [entity.tabLabel, entity.agent].filter(Boolean).join(" ") || null,
  })));
}

/** An agent orch has not recorded an ending for and whose process has not gone. */
function stillRunning(entity: Entity): boolean {
  return !entity.ended && (entity.presence === null || notDead(entity.presence));
}

/** A session or spawned agent may resolve only an agent it currently holds.
 *  Ownership is the open lease, never the immutable spawner or a display label. */
export function callerMayResolveFor(here: Here, root: OrchDir, credential: CallerCredential, entity: Pick<Entity, "key">): boolean {
  if (callerKindOf(here, root, credential) === "operator") return true;
  const caller = selfIdentityOf(here, root, credential)?.id;
  if (caller === undefined) return false;
  try {
    return holdsLease(root, entity.key, caller);
  } catch {
    return false;
  }
}

export function refuseForeignTarget(target: string): never {
  die(`No target matches "${target}". Run 'orch status' to list agents.`);
}

/**
 * The agents answering to the NAME `localTarget`: the running ones alone when any
 * is running, else the ones that have stopped.
 *
 * A name is a slot the next holder of the slice takes over. A dead fleet keeping
 * its names made every dispatch to the panes that replaced it an ambiguity
 * refusal; falling back keeps `orch result <name>` answering for a closed agent
 * nothing has replaced.
 */
function nameHolders(entities: Entity[], localTarget: string): Entity[] {
  const named = entities.filter((entity) => entity.name === localTarget);
  const running = named.filter(stillRunning);
  return running.length > 0 ? running : named;
}

/** The one match, or null when there is none; more than one is an ambiguity refusal. */
function onlyMatch(matches: Entity[], target: string): Entity | null {
  const [only] = matches;
  if (matches.length > 1) ambiguous(target, matches);
  return matches.length === 1 && only !== undefined ? only : null;
}

function matchInPool(entities: Entity[], target: string): Entity | null {
  const addressed = entities.filter((entity) => entity.key === target || entity.paneId === target);
  const exact = onlyMatch(dedupeEntities([...addressed, ...nameHolders(entities, target)]), target);
  if (exact !== null) return exact;

  const suffix = onlyMatch(dedupeEntities(entities.filter((entity) => [entity.key, entity.paneId].filter((id): id is string => Boolean(id)).some((value) => {
    const short = value.slice(value.lastIndexOf(":") + 1);
    return value === target || value.endsWith(":" + target) || short.startsWith(target) || value.endsWith(target);
  }))), target);
  if (suffix !== null) return suffix;

  return onlyMatch(dedupeEntities(entities.filter((entity) => entity.agent === target)), target);
}

// Every control/read target resolves within the caller's own space by
// default — crossing the wall is never an accident of typing a foreign key.
// An --all target opts out; headless runs (no current space) are unscoped.
export async function resolveTargetFor(here: Here, 
  root: OrchDir,
  settings: OrchSettings,
  credential: CallerCredential,
  target: string,
  opts?: { all?: boolean; crossSpace?: boolean },
): Promise<Entity> {
  const everything = await buildEntities(here, root, settings);
  const crossSpace = opts?.crossSpace === true;
  const crossWall = opts?.all === true || crossSpace;
  const pool = scopeEntitiesToSpaceFor(here, root, credential, everything, { all: crossWall });

  const match = matchInPool(pool, target);
  if (match) {
    if (callerMayResolveFor(here, root, credential, match)) return match;
    refuseForeignTarget(target);
  }

  if (!crossWall) refuseBehindWall(here, root, credential, everything, target);
  refuseForeignTarget(target);
}

/** A target outside the caller's space: an operator learns why the wall refused it, anyone else that nothing matched. */
function refuseBehindWall(here: Here, root: OrchDir, credential: CallerCredential, everything: Entity[], target: string): never {
  if (callerKindOf(here, root, credential) !== "operator") refuseForeignTarget(target);
  const foreign = matchInPool(everything, target);
  if (foreign) {
    // The wall decision lives in policy/space.ts alone; this only relays it.
    const decision = checkWall(here, root, selfIdentityOf(here, root, credential)?.id ?? null, foreign.key, { crossSpace: false });
    if (!decision.allowed) die(decision.reason);
  }
  refuseForeignTarget(target);
}

