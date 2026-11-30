Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.
## T1 The `watch` answer says where the stream is
A watcher that posts `watch` with no `since` gets only later events. The mod learns a sequence only from a monitor
line, so an event between its first two posts is lost. Do not edit a file under `extensions/`.
- `src/daemon/client/protocol.ts`: the `watch` result becomes `{ watching: z.literal(true), seq: z.number().int() }`.
- `src/daemon/server/rpc.ts`, `watchRequest`: `seq` is the sequence of the newest event the replay buffer holds when the
  request arrives, read before the replay, and 0 when the buffer is empty. Add a read for that to
  `src/daemon/server/replay.ts` if none exists.
- `test/helpers/rpc-handlers.ts` and each test that reads the `watch` result: the new field.
- Test in `test/orchd-rpc-http.test.ts`: after two emitted events, a `watch` with no `since` answers the second event's `seq`;
  a `watch` on a fresh server answers `seq: 0`.
Run `test/orchd-rpc-http.test.ts` once.
Verify: src/daemon/server/rpc.ts src/daemon/server/replay.ts src/daemon/client/protocol.ts test/orchd-rpc-http.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
