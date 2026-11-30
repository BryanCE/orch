# W6: sweep what still names the Claude hooks

Context. Read the top of `claude-mod/tasks/W4-mod.md`. Claude's integration is now a mod (a Claude Code
plugin with a hooks module, loaded with `--plugin-dir`). The hook shim, the hooks block in Claude's
settings, the prompt echo and the adapter role `hooks` are gone. Other agents edit
`packages/orch/src/adapters/claude.ts`, `claude-plugin.ts` and the `test/claude-*.test.ts` files: do not edit them.

## T1 Wire literals and stale text
Edit `packages/orch/scripts/check-bridge.ts`, the list `ADAPTER_WIRE_LITERALS`: the literals owned by
`claude` become exactly `session.start`, `prompt.submit`, `turn.complete`, `tool.call`, `--plugin-dir` and
`claude-mod`. Delete the old Claude hook event names from the list. Run `bun scripts/check-bridge.ts` from
`packages/orch` once. If a literal now hits code outside Claude's files, put the exact output in your report
message and remove that one literal from the list.
Then search `packages/orch/src`, `packages/orch/bin`, `packages/orch/skills`, `packages/orch/extensions`
(not `extensions/claude`), `packages/web/src`, `docs/rules` and the root `CLAUDE.md` for text that is no
longer true: a comment, a help string, a doctor or setup message that says Claude reports through hooks or a
hook shim, or that names `UserPromptSubmit`, `SessionStart`, `PreToolUse`, a `Stop` hook, `claude-hooks`,
`report-prompt` as an echo or an ack of typed text, or a typed prompt that waits for its echo.
- In a file under `packages/orch/src`, `bin`, `skills` or `packages/web/src`: rewrite the sentence so it
  says what is true now, in as few words as the old one. Change no code.
- In `docs/rules/` and `CLAUDE.md`: change nothing. List each hit as `path:line` with its text in your report message.
Verify: scripts/check-bridge.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
