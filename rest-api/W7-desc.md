Read first: rest-api/findings/descriptions.md. Goal: every schema and field of orchd's protocol carries a description in zod, so the OpenAPI document and every generated client document themselves. zod is the one place the text lives.

Rules, for every file the task names:
1. A named schema (`const X = z.....meta({ id: "N" })`, enums included) gets its description in that meta: `.meta({ id: "N", description: "<text>" })`. The text is the `/** */` comment above the const when it has one: move it there and delete the comment. When it has none, write one.
2. An object field whose value is built inline (z.string(), z.number(), z.boolean(), an inline z.enum, z.array(...), an inline z.object, z.record, z.union, z.literal, nonBlank, optionalText, or any value that is not a named schema const) gets `.describe("<text>")` as the last call of its chain. The text is the field's `/** */` comment when it has one: move it there and delete the comment. When it has none, write one.
3. A field whose value is a named schema (a const with `.meta({ id })`, alone or followed by `.optional()`, `.nullable()` or `.array()`) is left as it is. Never call `.describe()` on it: `.describe()` drops the id.
4. A `//` comment stays. A `/** */` comment that explains the code (why, or how it is used) rather than what the value holds stays where it is.
5. Text you write: one plain sentence saying what the value holds or means, ending with a period. Read the file and the code that uses the field to know. Double quotes; escape a double quote inside with \".
6. Change no type, no name and no behavior. Add no import unless a rule needs one.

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

