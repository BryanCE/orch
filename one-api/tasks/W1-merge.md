# Wave 1 landing: bring each branch up to date before it lands

Each task runs in the existing worktree of one branch. A worktrunk worktree (a sibling folder
`../orch.<branch>`, the default from now on) lands by rebasing each commit onto `main`, so bring
it up to date with `git rebase main` and resolve per commit; never a merge commit. A git-provider
worktree (`.orch-worktrees/<name>`, M2 and M3 only) took `git merge main`. Never touch `main`
itself. Resolve the conflicts below, run `bun run tc` in packages/orch (no error may remain),
and commit. node_modules is linked; never run `bun install`.

## M2 orch/api-notify (T2: NotifyEvent in src/protocol/notify.ts)
Expected conflict: packages/orch/src/daemon/client/wire.ts imports. `main` moved the bridge
guard to `../../protocol/bridge.ts` (`BRIDGE_DELIVERY`, `BridgeDelivery`); this branch moved the
notify schema to `../../protocol/notify.ts` (`NOTIFY_EVENT`, `NotifyEvent`). Keep both. No
import from `shared/bridge-message.ts`, `notify/event.ts` or `types/notify.ts` remains.
Report: one line. "done: tc clean" or "blocked: <exact error>".

## M3 orch/api-screen (T3: ScreenChunk in src/protocol/screen.ts, Lane in src/protocol/lane.ts)
Expected conflict: packages/orch/src/daemon/client/wire.ts imports and the `screenSchema`
line. Keep `main`'s imports from `../../protocol/bridge.ts` and `../../protocol/notify.ts`, and
this branch's `SCREEN_CHUNK_KEYED`, `ScreenChunk` from `../../protocol/screen.ts` and
`const screenSchema = z.object({ screen: SCREEN_CHUNK_KEYED }).strict();`.
Report: one line. "done: tc clean" or "blocked: <exact error>".

## M7b orch/api-timeout: one linear commit on top of main
This branch was made by worktrunk, which lands by rebasing each commit onto `main`; the merge
commit from M7 does not survive that. The branch tree is already the resolved result. Make it
one commit on top of `main`: `git reset --soft main`, then
`git commit -m "Add daemon.request_timeout_ms for every request that waits for orchd"`.
Check: `git log --oneline -2` shows that commit directly on `main`'s tip, `git status` is clean,
and `bun run tc` in packages/orch shows no error.
Report: one line. "done: tc clean" or "blocked: <exact error>".

## M7 orch/api-timeout (T7: daemon.request_timeout_ms)
Expected conflicts: packages/orch/test/daemon-rpc.test.ts, and packages/orch/src/daemon/client/wire.ts
if `main` changed its imports. Keep every `main` change, and keep this branch's rule: every
`subscribeEvents` call passes `timeoutMs` in its `opts`, every `rpcCall` and
`rpcRegisterSession` call passes `request_timeout_ms`, and `DEFAULT_TIMEOUT_MS` is gone.
Report: one line. "done: tc clean" or "blocked: <exact error>".
