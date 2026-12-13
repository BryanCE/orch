/** Shared fixtures for the worktree parity scripts: a recording exec and complete worktree configs. */
import type { WorktreeConfig, WorktreeExec } from "../../../src/types/worktree.ts";

/** One command a provider ran through its exec. */
export interface Ran {
  file: string;
  args: string[];
  timeoutMs: number | undefined;
}

/** An exec that answers every command with `reply` and records each command in `ran`. The reply THROW fails
 *  each command, as a tool that exits non-zero does. */
export function recording(reply: string, ran: Ran[]): WorktreeExec {
  return (file, args, timeoutMs) => {
    ran.push({ file, args: [...args], timeoutMs });
    if (reply === "THROW") throw new Error(`${file} failed`);
    return reply;
  };
}

/** A complete worktrees section that uses worktrunk with the given commands. */
export function worktrunkConfig(commands: string[]): WorktreeConfig {
  return { provider: "worktrunk", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: commands, copy_ignored: true, timeout_ms: 5000 };
}

/** A complete worktrees section that uses plain git. */
export function gitConfig(): WorktreeConfig {
  return { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: [], copy_ignored: false, timeout_ms: 5000 };
}
