# W1 lookups: the exact Claude mods API

The one source is the type file
`/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`
(25,411 lines). Search it with grep, then read the parts you need. Use no other source and
nothing from memory: this API changes between releases.

Every task here is a lookup. Change no file outside `claude-mod/findings/`. Write one report
file there. Copy each type and each signature in full, with the line number in the type file.
Copy the sentences of a doc comment that state a limit, a wait, an order, or a refusal. Write
no opinion and no recommendation. A fact you did not find is the line
"not found: <what you searched>". Run no `orch` verb, no build, no test, no git command.

## T1 Events
Write `claude-mod/findings/mods-events.md` with these sections:
1. The module contract: the export a hooks module gives (`register`), the full type of `on`,
   the full type of a hook function (its arguments, what `next` is, what it returns), and how a
   hook passes an event on, changes it, or ends it.
2. For each of these events: its exact name string, its input type copied in full with every
   nested type, what a hook may return, and when it fires:
   `session.start`, `session.end`, `session.stop`, `prompt.submit`, `turn.start`, `turn.step`,
   `turn.complete`, `tool.call`, `tool.check`, `tool.run`, `tool.list`, `session.compact`.
3. For `tool.call`: how a hook reads the tool name and input for `Bash`, `Edit`, `Write` and
   `AskUserQuestion`, how it denies a call with a message, how it changes the input, and how it
   answers with its own result.
4. The time limits: each budget the file states for a hook, and what time counts against it.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Calls on `$`
Write `claude-mod/findings/mods-calls.md`. For each call: the full signature, each argument
type and result type copied in full, and the doc sentences on limits, waits and refusals:
1. `$.http.fetch` and `$.http.stream`, with `HttpInit` (every field, `socketPath`, `timeout`),
   the result types, `HttpStreamChunk`, and how a stream ends or is aborted.
2. `$.prompt.submit`, with every result shape (`drop` and the rest).
3. `$.session.append`, `$.session.id`, `$.session.cwd`, `$.session.model`, `$.session.usage`,
   `$.session.compact`.
4. `$.turn.abort` and every other member of `$.turn`.
5. `$.env.get` and `$.env.set`, `$.fs` (every member), `$.clock` (every member).
6. `$.tool.register`, `$.command.run`, `$.command.register`, `$.ui.status`, `$.ui.toast`.
7. `$.process.hookEnv`, `$.process.run`, `$.process.spawn`.
8. How a call started in `session.start` and not awaited keeps running, and what ends it.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 The plugin and its module
Write `claude-mod/findings/mods-plugin.md` with these sections:
1. The plugin layout the file states: `.claude-plugin/plugin.json` fields, `hooks/hooks.json`
   and its `modules` key, and where the engine writes the type file beside a mod.
2. How `options` reach `register(on, options)`: where the plugin declares them and where a
   person or a launcher sets them.
3. The module `claude-code`: its `declare module` line, every value and type it exports, and
   how a TypeScript project points at the type file.
4. What a hooks module may import and which globals it has or lacks (`setTimeout`, `fetch`,
   `process`, `Buffer`, `crypto`, `TextEncoder`, `console`).
5. `claude plugin validate`: what it reports and what it refuses.
6. How a plugin loads for one session (`--plugin-dir`, `CLAUDE_CODE_PLUGIN_DIRS`), what the
   file says about trust, and the debug or log line that shows a module loaded.
7. Each complete example of a hooks module in the doc comments that uses `$.http`,
   `$.prompt.submit`, `$.session.append` or a `tool.call` hook, copied in full with its line.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
