Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.
## T1 A question from an agent carries its choices, and an agent can drop it
The Claude mod will record a question that has choices (the `AskUserQuestion` tool, a permission prompt) and will
drop it when a person answers at the pane. An agent that orchd drives over ACP already does both in process
(`onAsk` and `onAskDropped` in `src/daemon/server/session-agents.ts` L121-131). The `question` request has no choices,
and no request drops a question. Do not edit `src/daemon/server/rpc.ts`, `src/daemon/server/http-envelope.ts` or a file
under `extensions/`.
- `src/types/question.ts`: `QUESTION_OPTION_KINDS` gains `"choice"`: a choice that is no permission answer.
- `src/shared/bridge-message.ts`: `AgentNotice` gains `readonly options: readonly QuestionOption[]`, and `isAgentNotice`
  checks it (an array whose members have string `id`, string `label` and a `kind` that `isQuestionOptionKind` accepts).
- `src/daemon/server/handlers/lifecycle.ts`, `recordAgentQuestion`: pass `options: params.options` to `recordQuestion`.
- `src/agent/tools.ts` L131: the notice gains `options: []`.
- `src/daemon/client/protocol.ts`: a new method `drop-question`, params `{ agentId: nonBlank, questionId: nonBlank }`,
  result `{ ok: z.literal(true) }`. Add it to `src/daemon/client/wire.ts` (the `parseRequest` switch), to the handler
  table (`src/daemon/server/handlers/table.ts`, beside `question`) and to `test/helpers/rpc-handlers.ts`. Its handler in
  `lifecycle.ts`, `dropAgentQuestion`, throws when the agent does not exist, else calls `dropQuestion(directory, questionId, Date.now())`.
- Every place that lists or prints a question option by `kind` (search `src/` for `QuestionOptionKind`, `allow-once`,
  `option.kind`): a `choice` prints as its label with no permission wording.
- Tests, in the file that tests `recordAgentQuestion` (search `test/` for `"question"` requests and `pendingQuestions`):
  a `question` with two `choice` options is listed by `questions` with both options in order; `answer` with `2`
  delivers the second option's `id` as `optionId` and its label as the text; `drop-question` closes the question
  so `answer` is refused with `is not asking a question`; a notice with an option of an unknown `kind` is refused.
Run the test files you touched once.
Verify: src/shared/bridge-message.ts src/types/question.ts src/daemon/server/handlers/lifecycle.ts src/daemon/client/protocol.ts src/daemon/client/wire.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 The HTTP envelope and the link refuse what they cannot deliver
Three defects from `claude-mod/findings/server-review.md` (entries 1, 4 and 5): read them first. Do not edit
`src/daemon/client/protocol.ts`, `src/daemon/client/wire.ts`, `src/daemon/server/handlers/` or a file under `extensions/`.
- `src/daemon/server/http-envelope.ts`: a body line that is longer than the bytes still unread of `Content-Length`
  is not dispatched: the envelope answers `400` and closes. A body whose last line has no newline is dispatched
  when `Content-Length` bytes arrived. A peer that closes before the whole body arrived gets no dispatch of the partial line.
- `src/daemon/server/rpc.ts`, `attachRequest`: the link's `push` throws `LinkDetachedError(key)` when the socket is
  destroyed or its write side ended, in place of a silent return. A `/next` response that ends after its first
  delivery detaches its link at that moment, not at the socket's close. Read `deliverAbort` in
  `src/control/dispatch.ts` L218-233: with no link it sends Escape through the backend, and that is the wanted path
  for an abort that arrives between two `/next` posts. Check each caller of `push` (`pushToLink`, the outbox
  delivery in `src/daemon/server/outbox.ts`): a throw there leaves the row open for the next attach, as a detached link does now.
- `src/control/agent-links.ts`, `attachLink`: when a link for the key exists and is not the new one, install the
  new link, then call the prior link's `close()`.
- Tests in `test/orchd-rpc-http.test.ts`: the `400` for the long line; the dispatch of a last line with no newline;
  a second `/next` for one agent ends the first response; an abort after a delivery ended the response does not
  resolve as delivered over the link. Keep every case that is in the file.
Run `test/orchd-rpc-http.test.ts`, `test/bridge-link-server.test.ts` and `test/control-dispatch.test.ts` once.
Verify: src/daemon/server/http-envelope.ts src/daemon/server/rpc.ts src/control/agent-links.ts test/orchd-rpc-http.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
