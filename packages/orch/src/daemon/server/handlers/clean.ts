// The sweep `orch clean` asks for, run by orchd: every row and every presence directory is
// reaped here, and so are the orphan worktrees of the repository the command names.
import * as path from "node:path";
import { closeOutboxForDeadTargets, loadPresence, reapDeadAgentRecords, reapExpiredPresenceDirs, reapMalformedPresenceDirs, spawnedRecords } from "../../../presence/store.ts";
import { livePresenceHolders } from "../../../store/connection.ts";
import { worktreeOf } from "../../../store/agent-rows.ts";
import { hereAgents } from "../../../process-place.ts";
import { listAgentWorktrees } from "../../../worktrees/agent.ts";
import { checkedOutBranch, repositoryCommonRoot, worktreeHeldWork } from "../../../worktrees/repository.ts";
import { worktreeProvider } from "../../../worktrees/registry.ts";
import { errorMessage } from "../../../util.ts";
import type { Logger, OrchDir } from "../../../types/core.ts";
import type { WorktreeConfig, WorktreeProvider } from "../../../types/worktree.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { Machine } from "../../../machine.ts";
import { notDead } from "../../../types/presence.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

type WorktreesCleaned = NonNullable<ResultOf<"clean">["worktrees"]>;
type WorktreeCleaned = Extract<WorktreesCleaned, { cleaned: unknown }>["cleaned"][number];

/** The resolved worktree paths of every agent here still alive: the ones a clean leaves in
 *  place. A worktree is a directory on this machine, so only an agent placed here has one. */
function liveWorktreePaths(here: Here, directory: OrchDir): string[] {
  const presence = loadPresence(here, directory);
  const live = [...spawnedRecords(directory).values()].filter((view) => notDead(presence.get(view.id))).map((view) => view.id);
  return hereAgents(here, directory, live).flatMap((agent) => {
    const worktree = worktreeOf(directory, agent);
    return worktree === null ? [] : [path.resolve(worktree.path)];
  });
}

/** Whether a live agent still runs from this worktree. The match is by resolved path alone. */
export function liveWorktreeOwner(worktreePath: string, liveWorktrees: readonly string[]): boolean {
  return liveWorktrees.includes(path.resolve(worktreePath));
}

/** One orphan: removed when it holds nothing, kept when it holds work, or discarded with `all`. */
function cleanOneWorktree(provider: WorktreeProvider, root: string, baseBranch: string, worktree: string, all: boolean, logger: Logger): WorktreeCleaned {
  let branch: string | null = null;
  try {
    branch = checkedOutBranch(worktree);
    const held = worktreeHeldWork(worktree, baseBranch);
    if (!held) {
      provider.remove({ root, worktree, branch, discard: false });
      return { path: worktree, branch, outcome: "removed", reason: null };
    }
    if (!all) return { path: worktree, branch, outcome: "kept", reason: held };
    provider.remove({ root, worktree, branch, discard: true });
    return { path: worktree, branch, outcome: "discarded", reason: held };
  } catch (error: unknown) {
    const message = errorMessage(error);
    logger.error("clean.worktree-failed", { path: worktree, error: message });
    return { path: worktree, branch, outcome: "failed", reason: message };
  }
}

/** The orphan worktrees of the repository `from` sits in. An orphan has no record to name its
 *  tool, so the one configured now removes it. */
function cleanWorktrees(here: Here, directory: OrchDir, config: WorktreeConfig, from: string, all: boolean, logger: Logger, getenv: Machine["getenv"]): WorktreesCleaned {
  let root: string;
  try {
    root = repositoryCommonRoot(from);
  } catch (error: unknown) {
    return { outcome: "refused", refused: errorMessage(error) };
  }
  const baseBranch = checkedOutBranch(root);
  const worktrees = listAgentWorktrees(root, config.branch_prefix);
  const provider = worktreeProvider(config.provider, config, getenv);
  const live = liveWorktreePaths(here, directory);
  const cleaned = worktrees
    .filter((worktree) => !liveWorktreeOwner(worktree, live))
    .map((worktree) => cleanOneWorktree(provider, root, baseBranch, worktree, all, logger));
  return { outcome: "cleaned", found: worktrees.length, cleaned };
}

/** Bare clean removes what names no agent and closes writes nobody will read.
 *  `all` is the operator's "now": every dead agent's rows and history go at once. */
export function cleanStore(here: Here, directory: OrchDir, config: WorktreeConfig, logger: Logger, params: ParamsOf<"clean">, now: () => number, getenv: Machine["getenv"]): ResultOf<"clean"> {
  const malformed = reapMalformedPresenceDirs(directory);
  const closed = closeOutboxForDeadTargets(here, directory);
  const reaped = params.all ? reapDeadAgentRecords(here, directory, 0, now()) : [];
  const removed = params.all ? reapExpiredPresenceDirs(here, directory, new Date(now())) : [];
  const live = livePresenceHolders(here, directory);
  const worktrees = params.worktreesIn === null ? null : cleanWorktrees(here, directory, config, params.worktreesIn, params.all, logger, getenv);
  return { malformed, closed, reaped, removed, liveHolders: [...live.workers, ...live.registered], worktrees };
}
