import { resolve } from "node:path";
import { repositoryRootOf } from "../worktrees/repository.ts";
import { agentView } from "../store/agent-view.ts";
import { agentLocation } from "../store/interval-rows.ts";
import { hereAgentIfAny } from "../process-place.ts";
import { sameSpace } from "../shared/space.ts";
import type { OrchDir } from "../types/core.ts";
import type { Here } from "../protocol/shapes/host.ts";

/** The space an agent is composed into, read from the store. */
export function spaceOf(orchDir: OrchDir, id: string | null | undefined): string | null {
  if (id === null || id === undefined) return null;
  return agentView(orchDir, id)?.environment.space ?? null;
}

/** The human operator of a space controls every agent keyed into it. */
export function operatorControls(
  orchDir: OrchDir,
  actor: string | null | undefined,
  agentKey: string | null | undefined,
  actorSpace: string | null | undefined,
  actorIsOperator: boolean,
): boolean {
  return actor !== null && actor !== undefined
    && actorIsOperator
    && sameSpace(actorSpace, spaceOf(orchDir, agentKey));
}

/**
 * The repo an agent's `cwd` sits in. A7: with no space set, THIS is the
 * reachability boundary — unspaced does not mean "reaches every agent on the
 * machine". A worktree belongs to its repository, wherever its tool put it. A
 * directory outside any repository is its own boundary, which is the honest
 * answer rather than widening to the filesystem.
 */
export function repoRootOf(cwd: string | null | undefined): string | null {
  if (cwd === null || cwd === undefined || cwd.length === 0) return null;
  return repositoryRootOf(cwd) ?? resolve(cwd);
}

/** The repository an agent works in, read on this machine's disk. An agent on another host
 *  works in a directory on that host's disk, which this one cannot read or compare, so it
 *  has no repo root here and the repo-root wall does not divide it from anyone. */
function repoRootFor(here: Here, orchDir: OrchDir, key: string | null | undefined): string | null {
  if (key === null || key === undefined) return null;
  const agent = hereAgentIfAny(here, orchDir, key);
  if (agent === null) return null;
  return repoRootOf(agentLocation(orchDir, agent.id)?.cwd);
}

/** The space wall's verdict: open, or walled with the reason. */
export type WallDecision = { allowed: true } | { allowed: false; reason: string };

/** The space wall's refusal of a message or a write: an answer, not a fault. */
export class WallRefusal extends Error {}

/** Returns when the wall lets the crossing through, and throws the wall's refusal when it does not. */
export function passWall(here: Here, 
  orchDir: OrchDir,
  ownKey: string | null | undefined,
  targetKey: string,
  opts: { crossSpace: boolean },
): void {
  const wall = checkWall(here, orchDir, ownKey, targetKey, opts);
  if (!wall.allowed) throw new WallRefusal(wall.reason);
}

/** Decide whether a caller may cross the space wall. */
export function checkWall(here: Here, 
  orchDir: OrchDir,
  ownKey: string | null | undefined,
  targetKey: string,
  opts: { crossSpace: boolean },
): WallDecision {
  const ownSpace = spaceOf(orchDir, ownKey);
  const targetSpace = spaceOf(orchDir, targetKey);

  if (sameSpace(ownSpace, targetSpace)) return { allowed: true };
  if (opts.crossSpace) return { allowed: true };

  // A7: with no space on either side the boundary falls back to the repo root.
  // A space, once created, OUTRANKS it — creating one is the statement "these
  // belong together", and it is what widens the wall past a single repo.
  if (ownSpace === null && targetSpace === null) {
    const ownRepo = repoRootFor(here, orchDir, ownKey);
    const targetRepo = repoRootFor(here, orchDir, targetKey);
    if (ownRepo === null || targetRepo === null || ownRepo === targetRepo) return { allowed: true };
    return {
      allowed: false,
      reason: `space wall: no space is set, so the boundary is the repo root — ${ownRepo} cannot write to ${targetRepo} (${targetKey})`,
    };
  }

  // One side is in a space and the other is not: an unplaced target is eligible,
  // because nothing has said it belongs anywhere else.
  if (ownSpace === null || targetSpace === null) return { allowed: true };

  return {
    allowed: false,
    reason: `space wall: actor space ${ownSpace} cannot write to target space ${targetSpace} (${targetKey})`,
  };
}
