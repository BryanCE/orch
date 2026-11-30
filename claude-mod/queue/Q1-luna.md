Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in `packages/orch/extensions/claude/`.
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts` (25 000 lines: search it, do not read it whole).
Use nothing about that API from memory. These tasks are lookups: change no file but your report under `claude-mod/findings/`.
Run no `orch` verb, no build, no test, no git command. Give each fact as `<line range>` with the quoted type or comment text.

## T1 Lookup: how a mod answers a permission prompt
Goal of the reader: when Claude asks a person to allow a tool call, orch shows that question with its choices
(allow once, allow always, reject) to the lead, and the lead's answer settles the prompt. A person at the pane can still answer it there.
Write `claude-mod/findings/mods-permission.md`:
1. Each event between a tool call and its run, in order (`tool.call`, `tool.check`, `tool.judge`, `tool.run`, and any other
   such as a permission or ask event): input type, result type, and the full comment of each.
2. The event or call where the prompt the person sees is raised and settled. Can a hook see it open, and answer it
   in place of the person while the prompt stays on screen? Quote the text. Search `permission`, `approver`, `ToolCheckApprover`, `ask`, `waitingFor`.
3. What an "allow always" answer is in this API (a rule, a mode, a field of the result) and how a hook grants it.
4. The `HookBudget` text (L7660-7730) for a hook that waits minutes for an answer: which waits cost budget and which do not.
5. What happens to hooks beneath and to the prompt when a hook returns while `next(e)` is pending (search `pending aborts`).
6. `$.ui.ask`: signature, input, result, and whether a hook may call it for its own question.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Lookup: how a mod answers AskUserQuestion
Goal of the reader: when Claude calls the tool `AskUserQuestion`, orch shows the questions and their options to the
lead, and the lead's answer becomes the tool's result. A person at the pane can still answer it there.
Write `claude-mod/findings/mods-question.md`:
1. Every place the type file names `AskUserQuestion`: line range and full text (render props near L14648, the note near L3165, others).
2. The input of the tool as a hook sees it at `tool.call` (fields beside `tool`: `questions`, each question's `question`,
   `header`, `options`, `multiSelect`): quote what the type file states; say plainly what it does not state.
3. The result a `tool.call` hook returns in place of the tool (`{ result, context? }`, L5716-5723 and `ToolCallResult`):
   the exact type, and what `result` must be for this tool, if stated. Search `BuiltinToolResults` and `answers`.
4. How a hook answers first while the question stays on screen for the person: the text about returning while
   `next(e)` is pending, `next.signal`, and `Promise.race` examples if any.
5. `HookBudget` (L7660-7730): what a `tool.call` hook that waits minutes costs.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 Lookup: every text that still names the Claude hooks
Claude's hook shim, the hooks block in Claude's settings, the prompt echo and the adapter role `hooks` are gone.
The mod (loaded with `--plugin-dir`, built by `build:mod` to `dist/extensions/claude-mod.js`) replaced them.
Search every `*.md` under `docs/`, `packages/orch/docs/`, `packages/orch/skills/`, `README.md`, `packages/orch/README.md`
and every comment in `packages/orch/src/`, `packages/orch/extensions/`, `packages/orch/scripts/` and `packages/orch/test/` for:
`claude-hooks`, `hook shim`, `build:hooks`, `transcript-usage`, `Stop hook`, `SessionStart`, `UserPromptSubmit`, `PreToolUse`,
`echoesPrompts`, `HookReportRole`, `prompt echo`, `hooks block`. Skip `learnings/` and `claude-mod/`.
Write `claude-mod/findings/stale-text.md`: one line per hit as `path:line: <the line>`, then one line that says whether the
hit is about Claude (stale) or about another harness (stays).
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
