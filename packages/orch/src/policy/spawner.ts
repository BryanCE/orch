import { LAUNCH_ENV } from "../identity/launch.ts";
import { ENVIRONMENT_ENV } from "../shared/environment.ts";
import type { BackendSpawnOpts } from "../types/backend.ts";
import { workerPlaceContext, type WorkerPlace } from "../worker-prompt.ts";
import type { ResultOf } from "../protocol/methods.ts";
import type { WorkerCallerContext } from "../protocol/shapes/caller.ts";
import type { OrchSettings } from "../types/settings.ts";

type CallerSelf = ResultOf<"self">;

/** Every ORCH_* variable carried through a spawn; tests import this vocabulary
 * so isolation cannot drift from the launch boundary. */
export const ORCH_ENV_VARS = [
  LAUNCH_ENV, ENVIRONMENT_ENV, "ORCH_DIR", "ORCH_PROJECT", "ORCH_SPACE", "ORCH_HARNESS",
] as const;

/** Whether a child launched by this caller may itself spawn under the depth limit. */
export function maySpawnBelow(self: CallerSelf, maxDepth: number): boolean {
  return self.depth + 1 < maxDepth;
}

/** The header context a caller sends with work for a worker. orchd adds the worker's project rules. */
export function workerHeaderContextOf(self: CallerSelf, settings: OrchSettings, place: WorkerPlace | undefined): WorkerCallerContext {
  return { maySpawn: maySpawnBelow(self, settings.fleet.max_depth), ...workerPlaceContext(place), spawnerRepliable: self.id !== null };
}

/**
 * The environment EVERY plexer launches an agent into.
 *
 * One builder, because three had already drifted: one plexer set `ORCH_PROJECT`,
 * headless set it, and another set none — so that plexer's worker in a worktree resolved
 * `projectRoot()` to its own cwd and `peers.ts` filtered it out of the fleet
 * that spawned it. Project scope is not a
 * per-plexer nicety; it is how a worker knows which fleet it belongs to.
 *
 * Only what the CALLER passed: `ORCH_PROJECT` is `opts.project`, the agent's project
 * directory as orchd decided it for this launch. orchd launches every agent, so reading this
 * process's own directory or `process.env` here would hand each agent orchd's project and
 * make the launched environment depend on this process's own ambient state. `extra` is for genuinely handle-specific vars (headless's
 * log path), and `opts.env` wins over everything — it is the caller's explicit
 * word.
 *
 * An empty value is an ABSENT one. Exporting `ORCH_DIR=` sets the variable to
 * the empty string, which every reader sees as configured, and that is worse
 * than leaving it unset.
 */
export function agentLaunchEnv(
  opts: Pick<BackendSpawnOpts, "key" | "orchDir" | "env" | "project">,
  extra: Readonly<Record<string, string | undefined>> = {},
): Record<string, string> {
  const values: Partial<Record<(typeof ORCH_ENV_VARS)[number], string | undefined>> = {
    [LAUNCH_ENV]: opts.key,
    ORCH_DIR: opts.orchDir,
    ORCH_PROJECT: opts.project,
  };
  const candidates: Record<string, string | undefined> = Object.fromEntries(
    ORCH_ENV_VARS.map((name) => [name, values[name]]),
  );
  Object.assign(candidates, extra, opts.env ?? {});
  return Object.fromEntries(
    Object.entries(candidates).filter((entry): entry is [string, string] => Boolean(entry[1])),
  );
}

