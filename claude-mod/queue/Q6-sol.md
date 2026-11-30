Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.
## T1 The `await-answer` request: a caller waits for a question to settle
The Claude mod records a question with choices (the request `question`) and must wait, for minutes, for its answer
from inside a hook. A hook's time budget stops only while a call to orchd is in flight, so the wait is one request
that orchd holds open. The answer itself still travels as now: `answerHere` (`src/daemon/server/handlers/write.ts`
L371-399) delivers it and then settles the question. Do not edit `src/daemon/server/rpc.ts`,
`src/daemon/server/http-envelope.ts`, `src/control/` or a file under `extensions/`.
- `src/daemon/client/protocol.ts`: a new method `await-answer`, params
  `{ agentId: nonBlank, questionId: nonBlank, waitMs: z.number().int().positive() }`, result one of
  `{ state: "answered", answer: string, optionId: string | null }`, `{ state: "dropped" }`, `{ state: "pending" }`.
  Add it to `src/daemon/client/wire.ts` (the `parseRequest` switch), to `src/daemon/server/handlers/table.ts` beside
  `question`, and to `test/helpers/rpc-handlers.ts`.
- New file `src/daemon/server/question-waiters.ts`: `questionsChanged(agentId: string): void` wakes every waiter of that
  agent, and `nextQuestionChange(agentId: string, waitMs: number): Promise<void>` resolves at the next wake or after
  `waitMs`, and leaves no timer and no map entry behind in both cases.
- The handler `awaitAnswer` in `src/daemon/server/handlers/lifecycle.ts`: read the question row by id. A row that is
  absent or belongs to another agent throws `question <id> is not a question of <agentId>`. A row with `answeredAt`
  set gives `answered` (with the id of the option whose label is the answer, or null when the question has no
  options) or `dropped` when `answer` is null. An open row waits on `nextQuestionChange` until the row settles, and
  gives `pending` when `waitMs` passed from the handler's start. Add the row read to `src/store/question-rows.ts` if none exists.
- Call `questionsChanged(agentId)` after every write that settles a question: `answerHere` after `settleQuestion`,
  `dropAgentQuestion` and `recordAgentQuestion` in `lifecycle.ts`, and `onAsk` and `onAskDropped` in
  `src/daemon/server/session-agents.ts`. Search `src/` for `settleQuestion(`, `dropQuestion(` and `recordQuestion(` and cover each caller.
- Tests in `test/answer-dispatch.test.ts`: an `await-answer` on an open question resolves `answered` with the option id
  after `answer` delivers; it resolves `dropped` after `drop-question`; it resolves `pending` after a `waitMs` of 20;
  an unknown question id is refused.
Run the test files you touched once.
Verify: src/daemon/server/question-waiters.ts src/daemon/server/handlers/lifecycle.ts src/daemon/client/protocol.ts src/daemon/client/wire.ts test/answer-dispatch.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
