# W0 lookups for the Claude mod job

Every task here is a lookup. Change no file outside `claude-mod/findings/`. Write one report
file there. Give every fact as `path:line` from the repo root. Copy a type or a zod schema in
full when a section asks for it. Write no opinion and no recommendation. A fact you did not
find is the line "not found: <what you searched>". Run no `orch` verb, no build, no test, no
git command.

## T1 The bridge link inside orchd
Read `packages/orch/src/daemon/server/rpc.ts`, `packages/orch/src/control/dispatch.ts`,
`packages/orch/src/daemon/server/status-report.ts`, `packages/orch/src/shared/bridge-message.ts`,
`packages/orch/src/daemon/client/protocol.ts`, and the handlers they call.
Write `claude-mod/findings/link.md` with these sections:
1. `attach`: its params and reply, what `attachRequest` stores for the connection, each refusal
   with its message, and what orchd does when that socket closes.
2. Push: the function that sends a delivery to an attached agent, the exact frame it writes
   (copy the type), where orchd keeps a delivery while no link is attached, and what orchd sends
   again on a new attach.
3. `ack`: params, handler, and what the handler changes.
4. `report-status`, `report-result`, `question`, `control-outcome`: each zod params schema
   copied in full, each nested type as `path:line`, and each handler function.
5. Negotiated capabilities: how a link states what it takes (see `rpc.ts` near L111), and
   where the dispatcher reads that.
6. Startup: how a spawn waits for a bridge attach and how it waits for a hook start report
   (`packages/orch/src/daemon/server/spawn/index.ts` near L61), with the name of each timeout
   setting.
7. The agent link type: the interface the dispatcher calls for dispatch, steer, answer, model,
   reset and abort over a live link (copy it in full), and each implementation of it.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Every user of the Claude hook role and the prompt echo
Search `packages/orch/src/`, `packages/orch/extensions/`, `packages/orch/test/`,
`packages/orch/scripts/`, `packages/orch/skills/`, `packages/orch/package.json`,
`packages/web/src/`, `docs/` and `CLAUDE.md`.
Write `claude-mod/findings/roles.md` with these sections, each entry as `path:line` plus the
line of code:
1. Every reference to `claudeHookCommand`, `claudeShimPath`, `claudeSettingsPath`,
   `installClaudeHooks`, `diagnoseClaudeShim`, `claudeHooks`, and each other export of
   `packages/orch/src/adapters/claude-hooks.ts`.
2. Every reference to the adapter role `hooks` (type `HookReportRole`), to `echoesPrompts`,
   `expectEcho`, `takeEcho`, `acceptPromptReport` and the string `report-prompt`.
3. Every place that names `claude-hooks` or `build:hooks` (scripts, file lists, bundle
   metadata, doctor text, help text, docs, skills).
4. The types `ShimRole`, `HookReportRole` and `BridgeRole` in
   `packages/orch/src/types/adapter.ts`, copied in full.
5. For each test file that section 1 or 2 names: the title of each test that covers hooks,
   the hook shim, or the prompt echo.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 Identity of a harness session, and how events reach the lead
Read `packages/orch/src/identity/`, `packages/orch/src/policy/caller.ts`,
`packages/orch/extensions/claude/index.ts`, `packages/orch/src/daemon/client/`, and the
`message`, `monitor` and `events` commands with the server code they call.
Write `claude-mod/findings/identity.md` with these sections:
1. How the Claude hook shim identifies its session to orchd: `presenceSession()` and what it
   calls, each env var it reads, the `key` it sends, and the `register-session` and
   `claim-identity` params schemas copied in full, with when orch uses each one.
2. How orchd identifies a lead: a Claude session that a human started and that runs `orch`
   verbs. Give the `CALLER` schema in full and the code that registers or resolves it.
3. How a message to a lead arrives ("as a prompt"): the code path from the `message` RPC to
   the lead's session, with `path:line` for each step.
4. How `orch monitor` gets its lines: the `subscribe-events` params, how orchd selects events
   for one watcher (`shared.streams`), the settings `monitor.on` and `monitor.summary_chars`,
   and the function that turns an event into a monitor line.
5. How a client finds orchd: the socket path, when orchd binds TCP in place of the Unix
   socket, and how a TCP client proves it may talk (token, `peer-hello`), with `path:line`.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
