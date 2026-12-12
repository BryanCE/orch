Read first: rest-api/findings/descriptions.md. Goal: every schema and field of orchd's protocol carries a description in zod, so the OpenAPI document and every generated client document themselves. zod is the one place the text lives.

Rules, for every file the task names:
1. A named schema (`const X = z.....meta({ id: "N" })`, enums included) gets its description in that meta: `.meta({ id: "N", description: "<text>" })`. The text is the `/** */` comment above the const when it has one: move it there and delete the comment. When it has none, write one.
2. An object field whose value is built inline (z.string(), z.number(), z.boolean(), an inline z.enum, z.array(...), an inline z.object, z.record, z.union, z.literal, nonBlank, optionalText, or any value that is not a named schema const) gets `.describe("<text>")` as the last call of its chain. The text is the field's `/** */` comment when it has one: move it there and delete the comment. When it has none, write one.
3. A field whose value is a named schema (a const with `.meta({ id })`, alone or followed by `.optional()`, `.nullable()` or `.array()`) is left as it is. Never call `.describe()` on it: `.describe()` drops the id.
4. A `//` comment stays. A `/** */` comment that explains the code (why, or how it is used) rather than what the value holds stays where it is.
5. Text you write: one plain sentence saying what the value holds or means, ending with a period. Read the file and the code that uses the field to know. Double quotes; escape a double quote inside with \".
6. Change no type, no name and no behavior. Add no import unless a rule needs one.

## D1 Describe packages/orch/src/protocol/shapes/fleet.ts
Files: packages/orch/src/protocol/shapes/fleet.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/fleet.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D2 Describe packages/orch/src/protocol/shapes/spawn.ts
Files: packages/orch/src/protocol/shapes/spawn.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/spawn.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D3 Describe packages/orch/src/protocol/shapes/pane.ts
Files: packages/orch/src/protocol/shapes/pane.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/pane.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D4 Describe packages/orch/src/protocol/shapes/session.ts, packages/orch/src/protocol/shapes/worktree.ts, packages/orch/src/protocol/shapes/log.ts
Files: packages/orch/src/protocol/shapes/session.ts, packages/orch/src/protocol/shapes/worktree.ts, packages/orch/src/protocol/shapes/log.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/session.ts, packages/orch/src/protocol/shapes/worktree.ts, packages/orch/src/protocol/shapes/log.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D5 Describe packages/orch/src/protocol/shapes/machine.ts, packages/orch/src/protocol/shapes/queue.ts, packages/orch/src/protocol/shapes/grants.ts
Files: packages/orch/src/protocol/shapes/machine.ts, packages/orch/src/protocol/shapes/queue.ts, packages/orch/src/protocol/shapes/grants.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/machine.ts, packages/orch/src/protocol/shapes/queue.ts, packages/orch/src/protocol/shapes/grants.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D6 Describe packages/orch/src/protocol/shapes/caller.ts, packages/orch/src/protocol/shapes/council.ts, packages/orch/src/protocol/shapes/host.ts
Files: packages/orch/src/protocol/shapes/caller.ts, packages/orch/src/protocol/shapes/council.ts, packages/orch/src/protocol/shapes/host.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/caller.ts, packages/orch/src/protocol/shapes/council.ts, packages/orch/src/protocol/shapes/host.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D7 Describe packages/orch/src/protocol/shapes/reports.ts, packages/orch/src/protocol/bridge.ts, packages/orch/src/protocol/notify.ts
Files: packages/orch/src/protocol/shapes/reports.ts, packages/orch/src/protocol/bridge.ts, packages/orch/src/protocol/notify.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/reports.ts, packages/orch/src/protocol/bridge.ts, packages/orch/src/protocol/notify.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D8 Describe packages/orch/src/protocol/lines.ts, packages/orch/src/protocol/discovery.ts, packages/orch/src/protocol/token-totals.ts, packages/orch/src/protocol/event-log-place.ts, packages/orch/src/protocol/screen.ts, packages/orch/src/protocol/host-settings.ts, packages/orch/src/protocol/cli.ts
Files: packages/orch/src/protocol/lines.ts, packages/orch/src/protocol/discovery.ts, packages/orch/src/protocol/token-totals.ts, packages/orch/src/protocol/event-log-place.ts, packages/orch/src/protocol/screen.ts, packages/orch/src/protocol/host-settings.ts, packages/orch/src/protocol/cli.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/lines.ts, packages/orch/src/protocol/discovery.ts, packages/orch/src/protocol/token-totals.ts, packages/orch/src/protocol/event-log-place.ts, packages/orch/src/protocol/screen.ts, packages/orch/src/protocol/host-settings.ts, packages/orch/src/protocol/cli.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D9 Describe packages/orch/src/protocol/enums.ts
Files: packages/orch/src/protocol/enums.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/enums.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D10 Describe packages/orch/src/protocol/shapes/machine.ts, packages/orch/src/protocol/shapes/grants.ts
Files: packages/orch/src/protocol/shapes/machine.ts, packages/orch/src/protocol/shapes/grants.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/machine.ts, packages/orch/src/protocol/shapes/grants.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D11 Describe packages/orch/src/protocol/discovery.ts, packages/orch/src/protocol/token-totals.ts, packages/orch/src/protocol/event-log-place.ts, packages/orch/src/protocol/screen.ts, packages/orch/src/protocol/host-settings.ts, packages/orch/src/protocol/cli.ts
Files: packages/orch/src/protocol/discovery.ts, packages/orch/src/protocol/token-totals.ts, packages/orch/src/protocol/event-log-place.ts, packages/orch/src/protocol/screen.ts, packages/orch/src/protocol/host-settings.ts, packages/orch/src/protocol/cli.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/discovery.ts, packages/orch/src/protocol/token-totals.ts, packages/orch/src/protocol/event-log-place.ts, packages/orch/src/protocol/screen.ts, packages/orch/src/protocol/host-settings.ts, packages/orch/src/protocol/cli.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D12 Describe packages/orch/src/protocol/shapes/queue.ts
Files: packages/orch/src/protocol/shapes/queue.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/shapes/queue.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D13 Describe packages/orch/src/protocol/lines.ts
Files: packages/orch/src/protocol/lines.ts.
Apply the rules above to every named schema and every object field in these files.
Verify: packages/orch/src/protocol/lines.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D14 Describe packages/orch/src/protocol/methods.ts
Files: packages/orch/src/protocol/methods.ts.
Apply the rules above to every named schema and every object field in these files.
Only the entries of RPC_PARAMS (from `export const RPC_PARAMS` to its closing `} as const;`), and the local schemas declared above it (WATCH, ORCH_PAIR, ...). Leave RPC_RESULTS for another task.
Verify: packages/orch/src/protocol/methods.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## D15 Describe packages/orch/src/protocol/methods.ts
Files: packages/orch/src/protocol/methods.ts.
Apply the rules above to every named schema and every object field in these files.
Only the entries of RPC_RESULTS (from `export const RPC_RESULTS` to its closing `} as const;`). RPC_PARAMS is already done.
Verify: packages/orch/src/protocol/methods.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
