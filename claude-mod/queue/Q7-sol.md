Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in
`packages/orch/extensions/claude/` (`index.ts`, `daemon.ts`, `tool-gate.ts`, `mod-api.ts`, `vocabulary.ts`).
The mod talks to orchd by HTTP over the daemon socket (`packages/orch/src/daemon/server/http-envelope.ts`,
and `answer` and `attachRequest` in `packages/orch/src/daemon/server/rpc.ts`).
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.
Use nothing about that API from memory. All paths are inside `packages/orch/`. No `as` casts, no `any`.
Functions stay under cyclomatic 12. Run no build, no `orch` verb, no git command and no `bun check`: the lead runs the check.
Run a test file with: `"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd 'C:\dev\personal\orch\packages\orch'; bun test test/<file>"`.
## T1 The mod puts Claude's questions and permission prompts to orch
When Claude asks (the tool `AskUserQuestion`, or a permission prompt), the mod records the question with its choices
in orchd and waits for the first answer: from the pane, or from `orch answer`. That answer becomes the tool's
result or the permission decision.
orchd side, already there or landing now (build against these shapes; do not edit `src/`):
- request `question`, params `AgentNotice` with `options: { id, label, kind }[]` (`src/shared/bridge-message.ts`,
  `src/types/question.ts`: kinds `allow-once`, `allow-always`, `reject-once`, `reject-always`, `choice`);
- request `drop-question` `{ agentId, questionId }`;
- request `await-answer` `{ agentId, questionId, waitMs }`, which orchd holds open and answers
  `{ state: "answered", answer, optionId }`, `{ state: "dropped" }` or `{ state: "pending" }` (after `waitMs`);
- an answer also arrives as the delivery `{ action: "answer", text, questionId, optionId }`.
Read in the type file: `tool.call` (L5636-5661) and `ToolCallResult` (L20371-20476), `ClassicEventOf` (L1758-1806),
`PermissionRequestDecision` and its input (L10830-10897), `SessionStartInput.isInteractive` (L17948-17962), the hook
budget (L7672-7688: a wait costs nothing only while `next(e)` or a `$` call is in flight), `next.signal` (L9466-9473).
- `extensions/claude/mod-api.ts`: `SessionStartInput` gains `isInteractive: boolean`. `ToolCallResult` gains the member
  `{ result: unknown }`. Add the event `classic.PermissionRequest`: input
  `{ tool_name: string; tool_input: unknown; permission_suggestions?: readonly unknown[] }`, result
  `{ decision?: { behavior: "allow"; updatedPermissions?: readonly unknown[] } | { behavior: "deny"; message?: string } }`.
- New file `extensions/claude/asks.ts`, pure, no `$`:
  `askOfQuestions(questions: unknown): Ask | undefined` reads the `AskUserQuestion` input: an array of
  `{ question: string; options: { label: string }[]; multiSelect?: boolean }`; any other shape gives undefined.
  One question that is not `multiSelect` gives `{ question, options }` with one `choice` option per label (`id` is the
  label's index as text). Every other valid input gives one question text that holds each question and its labels,
  one per line, and no options. `Ask` also has `resultOf(text: string)`: `{ questions, answers }` where `answers` maps
  each question's text to `text`.
  `askOfPermission(event): PermissionAsk` gives the question `Claude asks to use <tool_name>: <tool_input as one line of JSON, truncated to 400>`
  with the options `{ id: "allow", label: "Allow", kind: "allow-once" }`, then
  `{ id: "always", label: "Allow always", kind: "allow-always" }` only when `permission_suggestions` holds entries,
  then `{ id: "reject", label: "Reject", kind: "reject-once" }`, and `decisionOf(optionId)`: `allow` gives
  `{ behavior: "allow" }`, `always` gives `{ behavior: "allow", updatedPermissions: <the suggestions> }`, each other id gives
  `{ behavior: "deny", message: "The lead of this orch agent rejected the call" }`.
- `extensions/claude/daemon.ts`: `awaitAnswer($, options, agentId, questionId, stopped: () => boolean)`: posts `await-answer`
  to `/rpc` with `waitMs` of `HTTP_MAX_TIMEOUT_MS - options.reportTimeoutMs` and the fetch timeout `HTTP_MAX_TIMEOUT_MS`, again
  while the state is `pending`, and after `retryMs` when orchd does not answer. It resolves `{ answer, optionId }`, or
  undefined on `dropped` or when `stopped()` is true before a post.
- `extensions/claude/index.ts`. `AgentSession` gains `isInteractive` (from `session.start`) and `asks: Set<string>`, the ids of
  the questions that wait. One function `askOrch($, session, question, options, stopped)` sends the `question` notice
  through `sendAfter`, adds the id to `asks`, awaits `awaitAnswer`, removes the id, and resolves the answer or undefined.
  - `tool.call` with `tool === "AskUserQuestion"` in an orch agent, when `askOfQuestions` gives an ask: with a person at
    the prompt (`isInteractive`) start `next(event)` and `askOrch` together and take the first. The dialog first: send
    `drop-question` through `sendAfter` and return the dialog's result. orch first: return `{ result: ask.resultOf(answer) }`
    (a return with `next` pending ends the dialog). With no person, do not call `next`: return the orch answer's result,
    or `{ deny: "orch dropped the question" }` on undefined. Every other tool goes on as now.
  - `classic.PermissionRequest` in an orch agent: `const beneath = await next(event)`. A `beneath` that holds a decision is
    returned as it is. Else `askOrch` with `askOfPermission(event)`; an answer returns `{ ...beneath, decision: decisionOf(optionId) }`,
    undefined returns `beneath`. `stopped` reads `next.signal.aborted`. Give the registration
    `.catch(($, event, next) => next(event))`.
  - `session.state`: when the status leaves `waiting`, send `drop-question` for each id in `asks` (a person answered at
    the pane), after the status report that is there now.
  - `takeDelivery`: an `answer` whose `questionId` is in `asks` gets its `ack` and nothing else: no prompt, no prompt report.
- Tests. New `test/claude-asks.test.ts` for `asks.ts`: one single-select question; two questions; a `multiSelect`
  question; a bad shape; the three permission options with and without suggestions; each `decisionOf`.
  `test/claude-mod.test.ts` (the fake engine answers `await-answer` from a queue): `AskUserQuestion` answered by orch
  returns `{ result: { questions, answers } }` and never resolves from the dialog; answered at the dialog sends
  `drop-question`; a session with `isInteractive: false` does not call `next`; a permission request with no decision
  beneath records the question with `Allow`, `Allow always`, `Reject` and returns the decision of the answered option;
  a decision beneath is passed with no question; an `answer` delivery for a waiting question sends `ack` and no
  `prompt.submit`; a `session.state` that leaves `waiting` drops each waiting question.
Run the three test files (`claude-asks`, `claude-mod`, `claude-mod-daemon`) once, and `bun scripts/check-bridge.ts` from `packages/orch`.
Verify: extensions/claude/index.ts extensions/claude/asks.ts extensions/claude/daemon.ts extensions/claude/mod-api.ts test/claude-mod.test.ts test/claude-asks.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
