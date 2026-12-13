Read first: orch-fixes/findings/L3.md. Goal: closing a worktree agent removes its worktree when it holds no work. Code is under packages/orch/. Rule 13: no `as` casts, no `any`.

## T1 Close removes an empty worktree
Edit packages/orch/src/worktrees/repository.ts:
- After `worktreeHasChanges` (about L97), add:
```ts
/** What a worktree holds that removing it would lose, as words ("unmerged commits and
 *  uncommitted changes"), or "" when it holds nothing. */
export function worktreeHeldWork(worktree: string, base: string): string {
  return [
    worktreeHasCommitsAheadOf(worktree, base) ? "unmerged commits" : "",
    worktreeHasChanges(worktree) ? "uncommitted changes" : "",
  ].filter(Boolean).join(" and ");
}
```
Edit packages/orch/src/daemon/server/handlers/clean.ts:
- In `cleanOneWorktree`, replace the `const held = [ ... ].filter(Boolean).join(" and ");` block with `const held = worktreeHeldWork(worktree, baseBranch);`.
- Import `worktreeHeldWork` from repository.ts; drop `worktreeHasChanges` and `worktreeHasCommitsAheadOf` from that import if nothing else in the file uses them.
Edit packages/orch/src/daemon/server/handlers/review.ts:
- After `actOnWorktreeHere`, add:
```ts
/** A closed agent's worktree goes with it when it holds no work; one that holds work stays for
 *  review. Discards on removal, because nothing is held and `git branch -d` would judge the
 *  branch against the root's HEAD, not its base. */
export function removeEmptyWorktreeHere(directory: OrchDir, config: WorktreeConfig, agent: HereAgent): "removed" | "kept" | "none" {
  const worktree = worktreeOf(directory, agent);
  if (worktree === null) return "none";
  if (worktreeHeldWork(worktree.path, worktree.base) !== "") return "kept";
  worktreeProvider(worktree.provider, config).remove({ root: repositoryCommonRoot(worktree.path), worktree: worktree.path, branch: worktree.branch, discard: true });
  return "removed";
}
```
- Add `worktreeHeldWork` to its repository.ts import.
Edit packages/orch/src/daemon/server/handlers/drive.ts:
- In `closeHere`, add `releaseWorktree(state, agent);` right after each `closeAgent(state, record);` (there are two: the shared-process branch and the normal branch).
- Add above `closeHere`:
```ts
/** Remove a closed agent's worktree when it holds no work. A failure keeps the worktree and is logged: the close itself stands. */
function releaseWorktree(state: DaemonState, agent: HereAgent): void {
  try {
    const outcome = removeEmptyWorktreeHere(state.directory, agentSettings(state, agent.id).worktrees, agent);
    if (outcome !== "none") state.services.logger.info("close.worktree", { outcome }, { agentId: agent.id });
  } catch (error: unknown) {
    state.services.logger.warn("close.worktree-failed", { message: errorMessage(error) }, { agentId: agent.id });
  }
}
```
- Import `removeEmptyWorktreeHere` from "./review.ts". `agentSettings` and `errorMessage` are already imported. Import `HereAgent` from "../../../types/agent-place.ts" if it is not there. If the logger type has no `info`, use the level other routine events in drive.ts use.
Verify: src/worktrees/repository.ts src/daemon/server/handlers/clean.ts src/daemon/server/handlers/review.ts src/daemon/server/handlers/drive.ts
Verify means: the repo's typecheck over packages/orch and oxlint on those four files. Run no tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
