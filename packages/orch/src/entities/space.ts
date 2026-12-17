import type { OrchDir } from "../types/core.ts";
import type { CallerCredential } from "../protocol/shapes/caller.ts";
import type { Entity } from "../protocol/shapes/fleet.ts";
import { spaceOf } from "../policy/space.ts";
import { sameSpace } from "../shared/space.ts";
import { callerSpaceOf } from "../identity/self.ts";
import type { Here } from "../protocol/shapes/host.ts";

export function entitySpace(root: OrchDir, e: Entity): string | null {
  return e.space ?? spaceOf(root, e.key);
}

export function scopeEntitiesToSpaceFor(here: Here, 
  root: OrchDir,
  credential: CallerCredential,
  entities: Entity[],
  opts?: { all?: boolean },
): Entity[] {
  const current = callerSpaceOf(here, root, credential);
  if (opts?.all === true || current === null) return entities;
  return entities.filter((entity) => sameSpace(entitySpace(root, entity), current));
}
