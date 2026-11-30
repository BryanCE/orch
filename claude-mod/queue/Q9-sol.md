Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.
## T1 The mod starts an agent before its watch, and resumes the watch with no gap
Two defects in `extensions/claude/index.ts`. Read `session.start` in `register`, `watchCaller` and `followPushes` first.
- `session.start`: `watchCaller` runs before the agent wiring and throws when `hookEnv` has no valid `CLAUDE_PID`, so an
  orch agent then gets no session at all. Build the `AgentSession` and start its reports first. Then build the caller
  in a `try`: with no caller, an orch agent's loop posts only `attach`, and a session that is no orch agent starts no loop.
- The `watch` answer is now `{ watching: true, seq: number }`. `extensions/claude/daemon.ts`, `nextPushes`: `Pushes` gains
  `seq: number | undefined`, the `seq` of the `watch` answer line when the body holds one. `followPushes`: when
  `session.since` is undefined after a post, it takes that `seq`; a monitor line's `seq` still replaces it.
- Tests in `test/claude-mod.test.ts` and `test/claude-mod-daemon.test.ts`: an agent session whose `hookEnv` has no
  `CLAUDE_PID` still reports its start and posts `attach` with no `watch`; a session that is no agent and has no
  `CLAUDE_PID` posts nothing; after a `watch` answer with `seq: 7` and no monitor line, the next post carries `since: 7`.
Run the two test files once.
Verify: extensions/claude/index.ts extensions/claude/daemon.ts test/claude-mod.test.ts test/claude-mod-daemon.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
