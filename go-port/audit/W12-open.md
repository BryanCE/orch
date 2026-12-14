# Wave 12

Read `go-port/audit/AGENT-RULES.md` first. Each section is one agent's task.

## U: name every variant of a tagged union (TypeScript only)

The rule, the same for U1 to U4. For each `z.discriminatedUnion("<tag>", [ ... ])` in your files:

1. The union itself has an id. If it has `.meta({ id: "U", ... })` keep it. If it has none, give it
   `.meta({ id: "<Name>", description: "<one sentence>" })`: a PascalCase name for what the value is,
   that no other schema under `packages/orch/src/protocol/` holds. Grep `id: "<Name>"` before you choose.
2. Each variant written inline as `z.object({ ... })` gets
   `.meta({ id: "<U><Tag>", description: "<one sentence saying what this variant is>" })`, where
   `<Tag>` is the variant's tag literal in PascalCase: `gave-up` is `GaveUp`, `land` is `Land`. If a schema
   under `src/protocol/` already holds the id `<U><Tag>`, the variant is `<U><Tag>Variant`.
3. A variant that is already a named constant with its own id stays as it is.
4. Each variant's tag property has a description: `z.literal("land").describe("Discriminator: <what it says>.")`.
5. A variant whose tag is not one literal (a `z.enum` tag) stays inline. List it under OPEN.

The worked example is `WORKTREES_CLEANED` in `packages/orch/src/protocol/shapes/worktree.ts`. A union
whose variants are all named is written to the document with a discriminator mapping, and Go then gets
named variant types. You edit no Go: the lead renames the Go uses after regenerating. Change no field,
no tag value and no existing id.

Report: for each union, its id and each variant id you gave.

## U1
Files: `packages/orch/src/protocol/methods.ts`.

## U2
Files: `packages/orch/src/protocol/shapes/pane.ts`.

## U3
Files: `packages/orch/src/protocol/shapes/session.ts`, `packages/orch/src/protocol/lines.ts`,
`packages/orch/src/protocol/bridge.ts`, `packages/orch/src/protocol/shapes/worktree.ts`.

## U4
Files: `packages/orch/src/protocol/shapes/spawn.ts`, `packages/orch/src/protocol/notify.ts`,
`packages/orch/src/protocol/shapes/council.ts`, `packages/orch/src/protocol/shapes/grants.ts`,
`packages/orch/src/protocol/shapes/fleet.ts`, `packages/orch/src/protocol/shapes/reports.ts`,
`packages/orch/src/protocol/screen.ts`.

## S1: `internal/session` joins `internal/adapters`

`packages/orch-go/internal/session/` has one importer, `packages/orch-go/internal/adapters/pi.go`.
- Create `packages/orch-go/internal/adapters/session.go` with the whole of
  `packages/orch-go/internal/session/session.go`, its package clause `package adapters`.
- Create `packages/orch-go/internal/adapters/session_test.go` with the whole of
  `packages/orch-go/internal/session/session_test.go`, its package clause the one the other tests in
  `internal/adapters` use.
- If a name the moved file declares is already declared in package `adapters`, rename the moved one
  with the prefix `session` or `Session` and list each rename in your report.
- In `packages/orch-go/internal/adapters/pi.go` delete the import of `internal/session` and write each
  `session.X` as `X`.
- Delete the two files under `packages/orch-go/internal/session/` and the directory.
- In `packages/orch-go/tools/layers/main.go` delete the line `"internal/session",` (L48).
Report the parity row to change: `src/session.ts` now pairs with `internal/adapters/session.go`.

## J2: the JSON round trips nobody has read yet

The task is section J1 of `go-port/audit/W10-open.md`, for these calls of `orchjson.Reshape[`:
`packages/orch-go/internal/backends/herdr/notify.go`, `packages/orch-go/internal/backends/herdr/hud.go`,
`packages/orch-go/internal/notify/sinks/sinks.go`, `packages/orch-go/internal/daemon/client/reach.go`,
`packages/orch-go/internal/daemon/client/rpc.go`, `packages/orch-go/internal/daemon/server/status-events.go`,
`packages/orch-go/internal/commands/verbs/events.go`.
A call is converted when a typed value is built field by field or through a generated `As…`, `From…` or
`New…` function. A call is kept only when the target is a map with no struct form, and then you say so
with the type's name and file:line.

## T1: lookup, the timers the todo names (you edit nothing but your report)

Write `go-port/audit/T1-timers.md`. For each of lines 45, 46, 49, 50, 51, 54, 55, 57, 58, 59, 60 and 61 of
`go-port/todo.md`: quote the line's first eight words, then for each timer the line names say, for
TypeScript and for Go separately, `GONE` or `file:line` of the timer as it stands now, and what the timer
is: `POLL` (it repeats to look for a change orch's own code makes), `DEADLINE` (it bounds one wait),
`BACKOFF` (it waits before retrying a call another program refused) or `UI` (it draws). For each setting
line 61 names, say whether `packages/orch/src/settings/schema.ts` still declares it, with the line.
End with one list: every `POLL` still in the code, as `file:line`.

## C1: lookup, the `--json` output of every verb (you edit nothing but your report)

Write `go-port/audit/C1-json-output.md`. For every verb under `packages/orch/src/commands/` that reads a
`--json` flag: the verb, the `file:line` where the JSON value is written, and the type of that value as
one of `PROTOCOL <schema id>` (the value is a method's result or a schema under `src/protocol/`, printed
as it is), `RESHAPED <file:line>` (command code builds a new object from it) or `LOCAL <file:line>` (the
value never came from orchd). Then the same three columns for the Go verb under
`packages/orch-go/internal/commands/`. End with the count of each kind per side and the list of verbs
whose two sides differ in kind.

## Every task ends with
Do only this. If something does not fit, report it in one line and stop.
Report: RESULT: done | partial | blocked. FILES: each file you changed. PARITY ROWS: rows the lead must
change. NEEDS: `bun run protocol` if a protocol schema changed, or none. OPEN: what you found and left.
