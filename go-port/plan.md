# go-port

Port orch to Go, one to one, in `packages/orch-go`. The TypeScript orch loses nothing. The two implementations live side by side, are interchangeable on one orch dir, and stay in parity.

## The spec

1. **One to one.** Every piece of the TypeScript orch that this spec does not list under "TypeScript only" gets a Go piece that does the same thing at its contracts: the protocol, the store, the settings file, CLI output, and what a backend or adapter sends. Parity is in what a piece does there. How Go does it inside a package is Go: see "Go rules".
2. **Nothing leaves TypeScript.** No TypeScript module, verb, route, test or setting is removed or reduced because its Go piece exists.
3. **One store.** Both implementations read and write the same `$ORCH_DIR/orch.db`, with the same schema, created and upgraded by the same migration files in `packages/orch/drizzle/`.
4. **One protocol.** Both speak the protocol defined by the zod schemas in `packages/orch/src/protocol/`. Either CLI talks to either orchd.
5. **One settings file.** Both read `$ORCH_DIR/settings.json` and the project settings file, with the same schema, the same defaults and the same merge.
6. **Same output.** A Go verb prints the same text and the same `--json` as its TypeScript verb.
7. **Interchangeable.** Stop one orchd, start the other on the same orch dir, and every agent, lease, queue task, question and setting carries over.
8. **One orchd holds an orch dir at a time.** `orchd.lock` names the holder. Two orchds never run on one store together, because an orchd keeps agent status in memory and writes rows behind it.
9. **Parity is checked.** Every ported piece has a parity test: it runs the TypeScript piece and the Go piece on the same input and compares the results. `bun check` runs it.
10. **A feature lands in both.** A TypeScript change that a ported Go piece mirrors changes the Go piece in the same commit. The parity test fails until it does.

## TypeScript only

- The pi and omp extensions, which load inside pi.
- The Claude mod, which runs inside Claude Code.
- The web UI.

garm is Rust. Both implementations reach it only through its command line and JSON protocol.

## One source for each shared thing

Each shared thing has one source in TypeScript. Go code is generated from it by `cmd/apigen`, and `apigen -check` in `bun check` fails when the generated Go is behind.

| Shared thing | Source | Exported as | Generated Go |
|---|---|---|---|
| Protocol types, routes, client | `packages/orch/src/protocol/` | `packages/orch/protocol/openapi.json` | `internal/orchd/orchd.gen.go` |
| Tagged unions | the same | the same | `internal/orchd/unions.gen.go` |
| Constants and settings defaults | `x-orch-constants`, `SETTINGS_DEFAULTS` | the same | `internal/orchd/constants.gen.go` |
| Settings file shape | `SETTINGS_FILE_SCHEMA` | a `SettingsFile` component in `openapi.json` | `internal/orchd/orchd.gen.go` |
| Store tables | `packages/orch/src/db/schema.ts` | `packages/orch/protocol/store-schema.json` | `internal/store/schema.gen.go` |
| Migrations | `packages/orch/drizzle/` | the migration files themselves | none: the Go orchd applies the files |

`bun run protocol` writes every exported file and every generated Go file.

## Parity tests

Every parity test has two halves. A TypeScript script under `packages/orch/scripts/parity/`, at the same path as the source it covers, calls the TypeScript functions over a list of cases and prints `{ calls: [{ fn, args, result }] }` with `printCalls` from `scripts/parity/calls.ts`. The Go test beside the port runs the script with `parity.Calls`, calls the Go port of the function each call names, and compares with `parity.Same`, from `internal/parity`. A null and a missing key compare equal.

- **Store reads.** `packages/orch/scripts/store-fixture.ts` builds a store in a temp dir with the real TypeScript writers and prints, as JSON, the result of each TypeScript reader. The Go test runs the script, reads the same store through `internal/store`, and compares each Go read with the printed result of the TypeScript reader it ports.
- **Verbs.** The test runs the TypeScript verb and the Go verb against one stub orchd and compares stdout and the exit code, for text and for `--json`.
- **Policy.** `cmd/lawfacts` writes the facts a Go policy function produces into its own facts file. The law proved over the TypeScript facts is proved over the Go facts too.
- **orchd.** The TypeScript CLI tests run against the Go orchd. A route the Go orchd does not have answers the error code `NOT_PORTED`. The count of passing tests is the progress measure.

`check:parity` (`packages/orch/scripts/check-parity.ts`, in both `check:orch` and `check:go`) holds the pairing. `packages/orch-go/parity.tsv` pairs every TypeScript module with the Go packages that port it. A module or a Go package with no row fails. A pair is matched by behaviour: a parity script calls the module and its output is a committed case file, `check:parity-cases` holds that file to what TypeScript prints, and a Go test runs the same cases against Go. A pair with no parity test and a parity script no Go test runs both fail, except the ones listed in `packages/orch-go/parity-baseline.json`. That list only shrinks. The check reads no Go declaration: a Go package names its functions and types as Go does. `bun run build:orch:dev` builds `cmd/orch` into the package as `orch-go`.

## Go rules

Parity is at the contracts. Inside a package the code is Go, and each rule below has a check that fails when the code breaks it.

- **Go's own strengths, used hard.** One static binary with no interpreter. Goroutines for work that can run at once: one per connection, subscriber, agent link, host link and outbox delivery, and one per independent read or probe in a fan-out. Goroutines talk over channels, each takes a `context.Context` and ends when it is cancelled, and shared state has one owner goroutine or a mutex. Waiting is a channel receive or a `select`, never a sleep loop or a poll.
- **Types state the data.** No `any`, no `map[string]any`, no type assertion on a value the code built itself. Outside input is parsed one time at its boundary into a typed value. Check: `tools/habits`.
- **One declaration per shape.** A shape the protocol or the settings schema states is the generated type in `internal/orchd`. `internal/types` aliases it and never restates it. Nobody edits a `*.gen.go` file: a change goes into the source and the generator. Check: `apigen -check`.
- **A closed set is a sum type.** A tagged union is a sealed interface: an unexported marker method, one struct per variant, and a type switch with a case for every variant. Check: `tools/sumswitch`.
- **An optional is not a pointer.** A string, number or bool that can be absent uses its zero value, or a small type that says it is absent. A pointer is for a struct that is shared or large. Check: `tools/habits`.
- **Errors are values.** A function that can fail returns `error`. `panic` is for a broken program, and nothing recovers to turn a panic into a result. Check: `tools/habits`.
- **A function takes what it needs.** A small interface declared by the package that uses it, or one function value. No `Deps` struct with one implementation, no `nil` for a function parameter. Checks: `tools/habits`, `tools/nilfunc`.
- **Unexported first.** A name is exported only when another package uses it. A package shows a small set of names and hides the rest. Check: `tools/exported`.
- **The store is one package.** `database/sql` and the SQLite driver are imported in `internal/store` only. A unit of work is `Store.Atomically(ctx, run)`: the transaction rides in the context. Checks: `tools/layers`, `tools/unitctx`.
- **Client and server.** `cmd/orch` and the client packages never import server packages. Check: `tools/layers`.
- **No duplicate code.** Two functions that share a run of 50 tokens fail. Check: `tools/dupes`.
- **A package lays out its files as Go does.** `packages/orch-go/parity.tsv` pairs each TypeScript module with the Go packages that port it. Inside a package, files merge, split and rename freely.
- **Standard library first.** The allowed libraries are `modernc.org/sqlite`, `oapi-codegen` with its runtime, and `golang.org/x/tools` for the check tools. `golangci-lint` runs the ready-made linters. Any other library needs Bryan's yes first.
- **Strings count as TypeScript counts them** where a contract shows the count: a TypeScript `.length`, `slice` or `padEnd` counts UTF-16 code units, and the Go port counts the same units.
- **Numbers hold what JavaScript holds.** A protocol number is `float64` and a protocol integer is `int64`.
- **Nothing hardcoded.** Every number, path and name in Go is a generated constant or a settings read.

## What a Go orch runs under
A Go orch is one binary with no interpreter. `orch-go` starts the `orchd` binary that sits beside it, with the same name suffix: `internal/daemon/client/process.go` `DaemonEntrypoint` returns `ORCHD_ENTRYPOINT` when it is set, else the sibling binary. `orch` starts `dist/daemon/orchd.js` under its JavaScript runtime. Either CLI talks to either orchd.

`OrchRuntime` has no value for Go. The `runtime` setting names the JavaScript runtime that runs the harness-side TypeScript orch still ships: the pi extension and the Claude mod. The Go port of `runningRuntime` takes the versions table as a parameter so its logic matches TypeScript; a Go binary passes an empty table and reads `node`.
