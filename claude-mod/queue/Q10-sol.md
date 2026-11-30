Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.
## T1 Fallow findings in the server core
The file `claude-mod/findings/fallow.txt` (repo root) lists the duplication, the functions over cyclomatic 12 and the dead
code that this job added. Do not run the fallow script: the lead runs it again after you report. Act only on findings in
the files this task names:
- Duplication with an `existing` location: read the existing code, call or compose it, and delete the copy.
- Duplication with only `yours` locations: extract the shared part one time.
- Complexity `OVER`: split the function into functions that each do one thing, nameable in 2 to 4 words. Change no behavior.
- A new unused export: drop `export` when the file uses it, else delete it.
A finding that is two rows of one table of schemas or handlers (the same call with other names) stays: say so in the report.
Line numbers in the list can be a few lines off. Run the test files that import the files you changed, once.
Other agents edit other files now: do not edit a file this task does not name, and ignore findings there.
Your files: `src/daemon/server/rpc.ts`, `src/daemon/server/handlers/write.ts` (`deliverWrite` is over the limit),
`src/daemon/server/orchd.ts` (`startDaemon`), `src/control/dispatch.ts`, `src/commands/attach.ts` (`onLine`).
Verify: src/daemon/server/rpc.ts src/daemon/server/handlers/write.ts src/daemon/server/orchd.ts src/control/dispatch.ts src/commands/attach.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Fallow findings in the protocol, the handlers and the adapters
The file `claude-mod/findings/fallow.txt` (repo root) lists the duplication, the functions over cyclomatic 12 and the dead
code that this job added. Do not run the fallow script: the lead runs it again after you report. Act only on findings in
the files this task names:
- Duplication with an `existing` location: read the existing code, call or compose it, and delete the copy.
- Duplication with only `yours` locations: extract the shared part one time.
- Complexity `OVER`: split the function into functions that each do one thing, nameable in 2 to 4 words. Change no behavior.
- A new unused export: drop `export` when the file uses it, else delete it.
A finding that is two rows of one table of schemas or handlers (the same call with other names) stays: say so in the report.
Line numbers in the list can be a few lines off. Run the test files that import the files you changed, once.
Other agents edit other files now: do not edit a file this task does not name, and ignore findings there.
Your files: `src/daemon/client/protocol.ts`, `src/daemon/server/handlers/table.ts`, `src/daemon/server/handlers/lifecycle.ts`,
`src/store/question-rows.ts`, `src/agent/tools.ts`, `src/acp/link.ts`, `src/adapters/opencode-session.ts`, `src/adapters/claude.ts`,
`src/adapters/claude-plugin.ts` (`CLAUDE_PLUGIN_NAME`, `CLAUDE_MARKETPLACE_NAME`), `src/notify/monitor.ts` (`mailLine`).
Leave `parseTypedRequest` in `src/daemon/client/wire.ts` as it is: one case per request is how the types narrow there.
Verify: src/daemon/client/protocol.ts src/daemon/server/handlers/table.ts src/daemon/server/handlers/lifecycle.ts src/adapters/claude.ts src/notify/monitor.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
