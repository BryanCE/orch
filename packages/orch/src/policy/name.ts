import { sameSpace } from "../shared/space.ts";
import type { AgentView } from "../protocol/shapes/fleet.ts";
import { notDead } from "../types/presence.ts";
import type { PresenceEntry } from "../protocol/shapes/fleet.ts";

export function assertValidAgentName(name: string): void {
  if (!/^[a-z][a-z0-9_-]{0,31}$/.test(name)) {
    throw new Error(`invalid agent name "${name}": must match ^[a-z][a-z0-9_-]{0,31}$`);
  }
}

/**
 * Refuse a name a live agent in the same space already answers to.
 *
 * A1 / CLAUDE.md Rule 11: the space is read from the agent's composed
 * ENVIRONMENT, never sliced out of its identity key. Scoping uniqueness by a
 * key segment pinned the name to the space the agent was BORN in — a moved or
 * adopted agent went on holding a name where it no longer was, and left the
 * space it actually occupied open to a duplicate. The name itself is the
 * agent's mutable label on the hub row, read through the same composed view.
 */
export function assertNameFree(
  views: ReadonlyMap<string, AgentView>,
  presence: ReadonlyMap<string, PresenceEntry>,
  name: string,
  space: string | null,
): void {
  assertValidAgentName(name);
  const taken = [...views.values()].find((view) =>
    view.name === name
    && sameSpace(view.environment.space, space)
    && notDead(presence.get(view.id)));
  if (taken) throw new Error(`name "${name}" is already live as ${taken.id}; close it or pick another name`);
}
