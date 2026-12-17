import { gitWorktrees } from "./git.ts";
import { worktrunkWorktrees } from "./worktrunk.ts";
import { runWorktreeCommand } from "./repository.ts";
import type { WorktreeConfig, WorktreeExec, WorktreeProvider, WorktreeProviderId } from "../types/worktree.ts";
import type { Machine } from "../machine.ts";

const PROVIDERS: Readonly<Record<WorktreeProviderId, (config: WorktreeConfig, exec: WorktreeExec, getenv: Machine["getenv"]) => WorktreeProvider>> = {
  git: gitWorktrees,
  worktrunk: worktrunkWorktrees,
};

/** The one way core reaches a worktree provider. */
export function worktreeProvider(id: WorktreeProviderId, config: WorktreeConfig, getenv: Machine["getenv"], exec: WorktreeExec = runWorktreeCommand): WorktreeProvider {
  return PROVIDERS[id](config, exec, getenv);
}
