# Wave 3 landing: T8 onto main after T13

## L8 Rebase orch/api-kind onto main
You work in the worktrunk worktree `/mnt/c/dev/personal/orch.orch-api-kind` (branch
`orch/api-kind`, 2 commits: `503948fe` Tag every RPC wire line, `c4217a97` Define one Go RPC error
type). T13 is on `main` now (`019e65c3`, `6c4b00b9`). Run `git rebase main` there and resolve each
commit; never a merge commit, never touch `main`. node_modules is linked; never run `bun install`.

Expected conflicts on the first commit, and the end state of each:
- packages/orch/src/protocol/lines.ts: this branch's version (every line has `kind`, `RPC_ERROR`
  with `.meta({ id: "RPCError" })`, `SERVER_LINE = z.discriminatedUnion("kind", [...])`,
  `SCREEN_CHUNK` import), minus `GAP_LINE`: delete its `export const` and its entry in
  `SERVER_LINE`. Main removed the gap line in T13.
- packages/orch/src/protocol/codec.ts: this branch's version (`RpcLine = z.infer<typeof SERVER_LINE>`,
  `parseRpcLine` returns `parsed.success ? parsed.data : null`, `encodeLine` returns
  `` `${JSON.stringify(line)}\n` ``). No `gap` case, no `screenChunkOf`.
- packages/orch/test/claude-mod-daemon.test.ts, claude-mod.test.ts, hosts-link.test.ts,
  orchd-rpc-http.test.ts: keep every test and value `main` has (the `watch` and `subscribe-events`
  answers carry `place: { seq, log }`, no `since`, no gap test). Write every raw wire line in this
  branch's shape, with the key order the rest of the same file uses on this branch:
  `{ kind: "reply", id, result }`, `{ kind: "error", id, error }`, `{ kind: "event", event, seq }`,
  `{ kind: "delivery", delivery }`, `{ kind: "monitor", seq, line }`,
  `{ kind: "snapshot-required" }`, `{ kind: "screen", key, chunk }`.

After the rebase, find every raw wire line `main` added that has no `kind` yet, in files that did
not conflict too: `git diff 4dcfa2fa main --name-only -- packages/orch/test packages/web` lists
them. Change each to the shape above. `grep -rnE "gap|GAP_LINE|snapshotRequired" packages/orch/src packages/orch/test packages/orch/extensions packages/web/src`
must show no wire use.

Verify, in packages/orch: `bun run tc` shows no error. Then
`bun test test/claude-mod-daemon.test.ts test/claude-mod.test.ts test/hosts-link.test.ts test/orchd-rpc-http.test.ts test/orchd-rpc-reconnect.test.ts test/daemon-rpc.test.ts test/bridge-client.test.ts test/bridge-link-server.test.ts test/one-spelling-per-fact.test.ts`
passes. `bun run check:protocol` may fail only with "does not match" (Bryan regenerates the file).
Commit each resolved commit with its own message (`git rebase --continue`); the extra test edits
from the paragraph above go in a commit `Tag T13 wire lines in tests`.
Check: `git log --oneline -4` shows this branch's commits directly on `6c4b00b9`, `git status` is clean.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
