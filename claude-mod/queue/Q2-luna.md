Job: orch's Claude integration is a Claude Code mod (a plugin with a hooks module) in `packages/orch/extensions/claude/`.
The source of truth for Claude's mods API is the type file `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts` (25 000 lines: search it, do not read it whole).
Use nothing about that API from memory. These tasks are lookups: change no file but your report under `claude-mod/findings/`.
Run no `orch` verb, no build, no test, no git command. Give each fact as `<line range>` with the quoted type or comment text.
## T1 Lookup: the `classic.PermissionRequest` event for a mod
Goal of the reader: when Claude shows a permission prompt, the mod records the question in orch and waits, for
minutes, for the lead's answer; a person at the pane can answer the prompt first. Earlier notes are in
`claude-mod/findings/mods-permission.md`: do not repeat them.
Write `claude-mod/findings/mods-permission-request.md`:
1. `ClassicEventOf` (starts L1778) and its header comment: how a mod hooks a classic event (`on("classic.PermissionRequest", ...)`),
   the hook's input type and result type for `PermissionRequest` (L1803-1903, L10830-10900), and what `next(e)` does
   for a classic event: which hooks it runs and what it resolves to when no settings hook answers.
2. When `classic.PermissionRequest` fires in relation to the permission dialog: before the dialog is drawn, or while
   it is on screen. Does the dialog stay open for the person while a hook of this event has not returned? What
   happens to a hook that is still pending when the person answers the dialog (search `next.signal`, `abandoned`,
   `settled first`)? Quote every sentence that bears on this; say plainly when the file does not state it.
3. The budget of a hook on a `classic.*` event (`HookBudget` L7660-7730, and L9500-9530, L9790-9800, L18896): how long
   may it wait on a `$.http.fetch` that is in flight for minutes, and is any total limit stated for this event?
4. What a hook returns for: allow one time; allow and add the suggested rules (`permission_suggestions`,
   `updatedPermissions`, `PermissionUpdate` L10860-10897); deny with a message. Give each as an exact object literal.
5. In a `-p` (headless) run: does `classic.PermissionRequest` fire, and who answers when no hook does?
6. The test notes near L24188 about `classic.PermissionRequest`: quote them in full.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
