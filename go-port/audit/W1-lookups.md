# Wave 1 lookups: the facts the edit waves build on

Every section is a lookup. You change no source file and run no command. You write exactly one
file, the one your section names, under `go-port/audit/`. Paths are relative to the repo root
`/home/bryan/orch`. TypeScript orch is `packages/orch/`. The Go port is `packages/orch-go/`.

Rules for every sheet:
- Every row carries a `file:line`. A row you could not confirm in the code is left out.
- Facts only, in the answer shape the section gives. No praise, no plan, no prose around the table.
- End with a line `Not checked:` listing what you skipped.

## L1 What each Go client package uses from a server package
Sheet: `go-port/audit/L1-client-server-uses.md`
Read `go-port/audit/T5-go-layers.md` section 2 and `go-port/audit/go-imports.tsv`.
For each of these import edges, open every importing file and list each symbol it uses from the
imported package: `internal/commands*` to `internal/identity`, `internal/queue`,
`internal/policy`, `internal/policy/authority`, `internal/presence`, `internal/grants/garm`,
`internal/notify`, `internal/council`; `internal/setup*` to `internal/policy`,
`internal/policy/authority`, `internal/identity`; `internal/shared/session` to `internal/policy`;
`internal/daemon/server/command-names.go`, `fleet-rows.go` and `work-loop.go` to
`internal/commands` and `internal/commands/status`.
Answer shape: one table per edge. Columns: importing `file:line`, symbol used, where the symbol
is declared `file:line`, its kind (type, constant, function), and for a function whether its
body or anything it calls reaches `internal/store`, starts a process or opens a file (yes with
the `file:line`, or no). Under each table, one line: the TypeScript import that matches, as
`file:line` in `packages/orch/src`, and whether it is `import type`.

## L2 The hand-written Go enums and their generated twins
Sheet: `go-port/audit/L2-enums.md`
For each of `MailDelivery`, `UpdateChannel`, `NotificationPosition`
(`packages/orch-go/internal/types/settings.go`), `FormId` (`types/form.go`), `ThinkingLevel`,
`Role` (`types/policy.go`), `BackendId`, `TileFirstSplit` (`types/backend.go`),
`CouncilContext`, `CouncilStopMode` (`types/council.go`), and `SettingSource`
(`types/settings.go:427`):
Answer shape, one block per enum:
1. The hand declaration: `file:line`, its underlying type, each constant name with its value.
2. Every method declared on the hand type: `file:line` and signature. "none" when there is none.
3. The generated type in `packages/orch-go/internal/orchd/orchd.gen.go`: `file:line`, each
   constant name with its value. "none" when the generated file has no such type.
4. Values on one side only.
5. How many non-test Go files name the hand type or one of its constants, and the five files that name it most.
Then one more block: every other `type X string` or `type X int` in
`packages/orch-go/internal/types/*.go` with constants, whose name also exists as a type in
`orchd.gen.go`: hand `file:line`, generated `file:line`.

## L3 Every small or single-use Go package
Sheet: `go-port/audit/L3-small-packages.md`
Read `go-port/audit/go-packages.tsv` and `go-port/audit/go-imports.tsv`. Take every package
under `internal/` with under 150 lines, or imported by at most one package. Open every file of each.
Answer shape: one row per package: package, lines, each exported symbol, each importing package,
the TypeScript file it ports (from `packages/orch-go/parity.tsv`), and the importing package
that uses it most. Then a second table: every exported function in those packages whose whole
body is one call to another function with the same arguments: `file:line` and the function it calls.

## L4 Every `--json` output shape
Sheet: `go-port/audit/L4-json-outputs.md`
Grep `packages/orch/src/commands` for `json`, `--json`, `JSON.stringify`, `printJson` and the
helper names you find. Do the same in `packages/orch-go/internal/commands`.
Answer shape: one row per verb that prints JSON: verb, TypeScript `file:line` where the value
is built, its TypeScript type name or "inline object", whether that type is a schema under
`packages/orch/src/protocol/` (name it) or a local type, the Go `file:line` that prints the
same verb's JSON, and how Go builds it: a struct, a `map[string]any`, or a generated `orchd.` type.

## L5 Every exit code
Sheet: `go-port/audit/L5-exit-codes.md`
Grep `packages/orch/src/commands`, `packages/orch/src/cli` and `packages/orch/bin` for
`process.exit`, `exitCode`, `return 1`, `return 2` and the exit helper names you find. Do the
same in `packages/orch-go/internal/commands`, `internal/cli` and `cmd/orch` for `os.Exit`,
`ExitCode` and returned codes.
Answer shape: one row per place a verb chooses an exit code: verb, the code, the condition in
one phrase, TypeScript `file:line`, Go `file:line`. Mark each row where the two sides differ or
one side has no match.

## L6 Every tagged union and its variants
Sheet: `go-port/audit/L6-unions.md`
Grep `packages/orch/src/protocol` and `packages/orch/src/settings` for `z.discriminatedUnion`
and `z.union(`.
Answer shape: one block per union: the zod declaration `file:line`, its `.meta({ id })` name or
"unnamed", the tag property, and one row per variant: the tag literal, whether the variant has
its own `.meta({ id })` (the name, or "none"), and the name `<Union><Literal>` in PascalCase it
would take. Then one table: every reference in non-generated Go under
`packages/orch-go/internal` to a numbered generated variant type or accessor, matching
`orchd\.[A-Za-z]+[0-9]+\b` or `\.As[A-Za-z]+[0-9]+\(`: `file:line` and the name.

## L7 How each side finds and starts orchd
Sheet: `go-port/audit/L7-daemon-start.md`
Read `packages/orch/src/daemon/client/process.ts`, `packages/orch/src/runtime.ts`,
`packages/orch/src/runtimes.ts`, `packages/orch-go/internal/daemon/client/process.go`,
`packages/orch-go/internal/runtime/runtime.go`, `packages/orch-go/internal/runtimes/runtimes.go`,
`packages/orch-go/internal/util/util.go` (`OrchEntrypoint`, `PackageRoot` and the like),
`packages/orch/scripts/parity/daemon/client/process.ts`, and
`packages/orch-go/internal/daemon/client/process_test.go`.
Answer shape:
1. Every caller of `daemonEntrypoint` in TypeScript and `DaemonEntrypoint` in Go: `file:line`, and what it does with the path.
2. The argv each side builds to start orchd: `file:line`, the runtime, the arguments, the environment.
3. Every parity case that compares the entrypoint or the start argv between the two sides: script `file:line`, Go test `file:line`, the compared value.
4. Every Go function that returns a path ending in `.js`, `.ts` or `.ps1`, or a path under `dist/`, `help/`, `skills/` or `scripts/`: `file:line`, the path, and each caller `file:line`.
5. How `packageRoot` is found on each side: `file:line`.

## L8 A description for every route
Sheet: `go-port/audit/L8-route-descriptions.tsv`
Read `packages/orch/src/protocol/route-table.ts` for the 130 methods and their summaries. For
each method, find its handler under `packages/orch/src/daemon/server/` (grep the method name in
quotes) and read the handler, its doc comment, and the method's params and result schemas in
`packages/orch/src/protocol/methods.ts`.
Answer shape: a tab-separated file, header `method	description	handler`, one row per method in
route-table order. `description` is two or three plain sentences a caller in another language
needs and the summary does not say: what the call changes, what it refuses and with which error
code, and what a caller must send first. No sentence repeats the summary. `handler` is the
handler's `file:line`. A method whose handler you could not find gets `handler` `not found` and
an empty description.
