# Wave 14: the `--json` output of every verb is a schema (TypeScript only, this wave)

Read `go-port/audit/AGENT-RULES.md` first. The catalogue is `go-port/audit/C1-json-output.md`: one row
per verb, with the `file:line` of the first JSON write. A grouped row (`queue add/list/edit/…`) has one
write per subcommand: find each.

## The rule, the same for O1 to O6

For each verb in your section:
1. Find every place the command writes its `--json` value.
2. Where the written value is a method's result printed unchanged, write no schema. Report it as
   `PROTOCOL <Method>Result`.
3. Otherwise declare the value's schema in your output file, the one file your section names:
   `export const <VERB>_OUTPUT = z.object({ … }).meta({ id: "<Verb>Output", description: "<one sentence>" });`
   The id is the verb in PascalCase, then the subcommand, then `Output`: `QueueListOutput`. Every property
   has `.describe("…")`. A nested object or array element that is an object gets its own schema and id.
   The keys, their order and their optionality are exactly what the command writes today.
4. Where the value, or a part of it, is already a schema under `packages/orch/src/protocol/` (a method's
   result, a row, an enum), import that schema and use it. Never restate its fields. Grep
   `packages/orch/src/protocol/` for the field names before you write an object.
5. In the command, type the written value by the schema: `const output: z.infer<typeof X_OUTPUT> = { … }`
   or `satisfies z.infer<typeof X_OUTPUT>`. No `as`, no `any`, no parse of a value the command built.
6. Change no output: not a key, not an order, not a value.
You edit your output file and the command files of your verbs, nothing else. You edit no Go: the lead
generates the Go types from your schemas, and the Go commands follow in the next wave.

Report, per verb: the schema constant and its id, or `PROTOCOL <name>`. Under OPEN: every place a verb
writes a different shape from what the Go command of the same verb writes, as `DIFFERS: <verb> <field>`,
if you see one while reading the catalogue's Go column.

## O1
Output file: `packages/orch/src/protocol/output/daemon.ts`.
Verbs: `orchs`, `whoami`, `daemon status`, `daemon start`, `daemon stop`, `daemon reload`, `doctor`, `runs`.

## O2
Output file: `packages/orch/src/protocol/output/results.ts`.
Verbs: `result`, `questions`, `tail`, `session`, `review list`, `review approve`, `review reject`.

## O3
Output file: `packages/orch/src/protocol/output/control.ts`.
Verbs: `message`, `dispatch`, `pipe`, `model`, `clean`, `lease release`, `adopt`, `reap`.

## O4
Output file: `packages/orch/src/protocol/output/settings.ts`.
Verbs: `settings` (the list), `settings notify` (the list), `council send`, `council scores`,
`council close`, `models`.

## O5
Output file: `packages/orch/src/protocol/output/fleet.ts`.
Verbs: `spawn`, every `panes` and `tab` subcommand, every `queue` subcommand, `space`, every `host`
subcommand.

## O6
Output file: `packages/orch/src/protocol/output/lifecycle.ts`.
Verbs: `abort`, `close`, `reset`, `rename`, `status`, `events`, `monitor`.

## G1: lookup, garm's protocol as orch uses it (you edit nothing but your report)

Write `go-port/audit/G1-garm-protocol.md`. From `packages/orch/src/grants/garm/` and
`packages/orch-go/internal/grants/garm/`: every request orch sends to garm (the command line words and
the JSON written to it) and every reply field orch reads, each with `file:line` on both sides. Then from
`packages/garm/src/`: the Rust type that reads each request and writes each reply, with `file:line`, and
whether it derives `Serialize`/`Deserialize`. Say whether `packages/garm/` has a schema file or a schema
command today (grep `schemars`, `schema`), and list every field one side names that the other does not.

## Every task ends with
Do only this. If something does not fit, report it in one line and stop.
Report: RESULT: done | partial | blocked. FILES: each file you changed. PARITY ROWS: rows the lead must
change. NEEDS: `bun run protocol` if a protocol schema changed, or none. OPEN: what you found and left.

## S2: the smoke spawn names what it needs, not a backend

`packages/orch/src/setup/smoke.ts:18` and `packages/orch-go/internal/setup/smoke/smoke.go:42` spawn with
`"--plexer", "headless"`. A form needs a stdio (`FORM_STDIO` in `packages/orch/src/types/form.ts:20`:
`oneshot` needs `none`), and a backend states the stdio it offers (`getBackendOffering` in
`packages/orch/src/backends/registry.ts:34`).
- Read the spawn's placement in orchd (`packages/orch/src/daemon/server/spawn/placement.ts` and what calls
  it) and answer: does a spawn with `--form oneshot` and no `--plexer` land on the backend that offers
  stdio `none`?
- If yes: on both sides replace `"--plexer", "headless"` with `"--form", "oneshot"`, and rewrite the
  comment under the spawn to say the form decides the backend. Rename nothing else.
- If no: edit nothing, and report under OPEN the `file:line` where placement picks the backend and what
  it reads to pick it.

## L3: lookup, an exited agent reporting done (you edit nothing but your report)

Write `go-port/audit/L3-exited-done.md`. After `orch close` of a `done` agent the monitor printed
`EXITED x done→exited`, then `DONE x exited→done`, then `EXITED` again. Find, on both sides, every place
that writes an agent's status row (`writeAgentState` and its callers in
`packages/orch/src/daemon/server/`, and the Go twins): for each, `file:line`, what triggers it, and
whether it checks the row's current state before writing. Then say which path can move a row from
`exited` to `done` (a late report from the harness, a held-process ending, the liveness pass), with the
`file:line` of the missing check, and whether `packages/orch/src/agent-state.ts` has a table of allowed
transitions that the write could ask.
