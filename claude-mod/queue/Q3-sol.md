Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.

## T1 The mod hands monitor lines to Claude
orchd has the request `watch` (params `{ caller, since? }`, result `{ watching: true }`) and pushes the line
`{"monitor":{"seq":<n>,"line":"<text>"}}` down a `POST /next` response, which ends at the first pushed line.
Read `watch` in `src/daemon/client/protocol.ts` and `src/daemon/server/rpc.ts` first.
- `extensions/claude/mod-api.ts`: add `Engine.process.hookEnv(): Promise<Record<string, string>>` (type file: search `hookEnv`).
- `extensions/claude/daemon.ts`: `nextDeliveries` becomes `nextPushes($, options, requests)`: it posts the given request
  lines to `/next` and resolves `{ deliveries: BridgeDelivery[]; monitor: { seq: number; line: string }[] }`. It rejects
  when the body holds neither.
- `extensions/claude/index.ts`: every session with the plugin watches, an orch agent or not. The caller credential is
  `{ launch: <ORCH_AGENT_ID or null>, session: { harnessId: "claude", sessionId: <$.session.id()>, pid: <CLAUDE_PID from hookEnv> }, pid: <the same pid> }`
  (the shape of `CALLER` in `src/daemon/client/protocol.ts`). One loop per session posts `watch { caller, since }`, plus
  `attach { key }` when the session is an orch agent, in one `/next` body. `since` is absent on the first post.
  For each monitor line it keeps `seq` as the next `since` and calls `$.prompt.submit({ text: line, wait: false })`, so the
  line enters a running turn or starts one. Deliveries go on as now. A session that is not an orch agent makes no
  report and no tool gate call. Split the session state: what every session has (the watch) and what only an orch
  agent has (`AgentSession`).
- Tests in `test/claude-mod.test.ts` and `test/claude-mod-daemon.test.ts`: a session with no `ORCH_AGENT_ID` posts only
  `watch` with `launch: null`; a monitor line reaches `prompt.submit` with `wait: false` and no `asUser`; the next post
  carries `since` equal to that line's `seq`; an agent session posts `attach` and `watch` in one body; a session with
  no `ORCH_AGENT_ID` makes the `/next` post and nothing else. Keep every earlier case.
Also in `index.ts`: the `question` notice the mod sends at a turn's end gains `options: []` (another task adds that
field to `AgentNotice` in `src/shared/bridge-message.ts`; if the field is not there yet, add it to the notice anyway and say so in the report).
Part B, a report waits for orchd. Today a report that orchd does not answer (orchd restarts at each build) is lost,
and the agent's state stays stale.
- `daemon.ts`: `report` resolves `"accepted" | "refused" | "unreachable"`: `unreachable` when `exchange` rejects,
  `refused` when an answer line has no `result`.
- `index.ts`: `sendAfter` sends the same requests again after `retryMs` while the answer is `unreachable`, so reports
  stay in order. `reportStart` repeats until `accepted`, as now. Each other caller of `report` reads the new answer.
- Tests: a report that is `unreachable` one time goes out again after `retryMs` and before the next report; a
  `refused` report goes out one time.
Run the two test files once.
Verify: extensions/claude/index.ts extensions/claude/daemon.ts extensions/claude/mod-api.ts test/claude-mod.test.ts test/claude-mod-daemon.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
