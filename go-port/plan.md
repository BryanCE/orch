# go-port

Port orch to Go, one to one, in `packages/orch-go`. The TypeScript orch loses nothing. The two implementations live side by side, are interchangeable on one orch dir, and stay in parity.

Facts this spec builds on are in `go-port/findings/`.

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

`bun run protocol` writes every exported file and every generated Go file. Bryan runs it.

## Parity tests

Every parity test has two halves. A TypeScript script under `packages/orch/scripts/parity/`, at the same path as the source it covers, calls the TypeScript functions over a list of cases and prints `{ calls: [{ fn, args, result }] }` with `printCalls` from `scripts/parity/calls.ts`. The Go test beside the port runs the script with `parity.Calls`, calls the Go port of the function each call names, and compares with `parity.Same`, from `internal/parity`. A null and a missing key compare equal.

- **Store reads.** `packages/orch/scripts/store-fixture.ts` builds a store in a temp dir with the real TypeScript writers and prints, as JSON, the result of each TypeScript reader. The Go test runs the script, reads the same store through `internal/store`, and compares each Go read with the printed result of the TypeScript reader it ports.
- **Verbs.** The test runs the TypeScript verb and the Go verb against one stub orchd and compares stdout and the exit code, for text and for `--json`.
- **Policy.** `cmd/lawfacts` writes the facts a Go policy function produces into its own facts file. The law proved over the TypeScript facts is proved over the Go facts too.
- **orchd.** The TypeScript CLI tests run against the Go orchd. A route the Go orchd does not have answers the error code `NOT_PORTED`. The count of passing tests is the progress measure.

`check:parity` (`packages/orch/scripts/check-parity.ts`, in both `check:orch` and `check:go`) holds the pairing. `packages/orch-go/parity.tsv` pairs every TypeScript module with the Go packages that port it. A module or a Go package with no row fails. A pair is matched by behaviour: a parity script calls the module and its output is a committed case file, `check:parity-cases` holds that file to what TypeScript prints, and a Go test runs the same cases against Go. A pair with no parity test and a parity script no Go test runs both fail, except the ones listed in `packages/orch-go/parity-baseline.json`. That list only shrinks. The check reads no Go declaration: a Go package names its functions and types as Go does. `bun run build:orch:dev` builds `cmd/orch` into the package as `orch-go`.

## Order

1. A Go store package that reads.
2. Go read verbs over REST: `status`, `result`, `questions`, `whoami`.
3. A Go orchd that boots on an orch dir, takes `orchd.lock`, applies the migrations and serves the read routes.
4. Store writes, then the report and dispatch handlers, the outbox and the work loop.
5. Adapters and backends, then hosts and grants.
6. The remaining CLI verbs.

## Slice 1: the Go store reads

Package `internal/store`, on `database/sql` with `modernc.org/sqlite`. The driver is pure Go, so the Windows cross-compile works.

- Add `packages/orch/scripts/protocol/store-schema.ts`. It writes `packages/orch/protocol/store-schema.json` from the drizzle tables: every table with its columns in declared order, each column's SQLite type, whether it is nullable, and the primary key columns. `bun run protocol` writes it and `bun run check:protocol` checks it.
- Add a store generator to `cmd/apigen`. It writes `internal/store/schema.gen.go`: one row struct per table, the table name and the column list as constants, and one scan function per table.
- Write the reads: the agent view, live processes, outbox, leases, questions, agent status and runs. Each Go read returns the result shape of its TypeScript reader in `packages/orch/src/store/`.
- Write the store parity test.
- The slice writes nothing to the store.

Done when `bun check` is clean and the store parity test compares every read in the list.

## Slice 2: the Go read verbs

One binary, `cmd/orch`, with `status`, `result`, `questions` and `whoami`. Delete `cmd/orch-status`: `orch status` covers it.

- `internal/daemon/dial.go` sends the `orch-caller` header on every request, holding the caller credential the TypeScript CLI builds in `packages/orch/src/identity/credential.ts`.
- Add `internal/settings`. It reads `$ORCH_DIR/settings.json`, lays the project file over it by the rule in `packages/orch/src/settings/project.ts`, and fills every missing key from the generated defaults.
- The request timeout is the setting `daemon.request_timeout_ms`.
- Routes: `GET /self`, `GET /agents`, `GET /fleet/capacity`, `GET /targets/{target}`, `POST /agents/{key}/read`, `GET /runs`, `GET /questions`.
- Write the verb parity test for each verb.

Done when `bun check` is clean and each of the four verbs passes its parity test.

## The ACP client is its own Go module

The TypeScript side drives ACP agents through the npm package `@agentclientprotocol/sdk`. The Go side gets its own implementation of the protocol, written from `go-port/findings/ACP-spec.md`.

- It is a separate Go module, `packages/acp-go`, package `acp`, standard library only, publishable on its own.
- It names no orch type, path, setting or word. It knows the Agent Client Protocol and nothing else.
- `packages/orch-go` depends on it as a module. `packages/orch/src/acp/*.ts` ports one to one into `packages/orch-go/internal/acp/`, and calls package `acp` where the TypeScript calls the SDK.
- It is tested against a scripted fake agent over an in-memory pipe, with message shapes taken from the protocol's schema.

## Go rules

- **`go-port/layout.tsv` says where every file goes.** It names, for each of the 497 files under `packages/orch/src/`, the Go directory, package and file of its port. A file keeps its name. A directory is one Go package where Go allows it. Go forbids two packages importing each other, directly or through others, and TypeScript directories do, so sixteen directories are split: the files that reach up into other directories sit in a sub-package, such as `internal/shared/session` beside `internal/shared`. The table is computed from the TypeScript import graph as the coarsest grouping with no cycle. A file directly in `src/` is its own package. Every file of `src/types/` is in `internal/types`, which imports only the generated protocol package. When Go still reports a cycle, the file that closes it moves to a sub-package and the table is updated in the same change. Inside a package, Go names its functions and types and shapes their parameters as Go does. A TypeScript `throw` is a returned `error` with the same message. A function that reads `process.env` takes `getenv func(string) string` first.
- **Strings count as TypeScript counts them.** A TypeScript `.length`, `slice` or `padEnd` counts UTF-16 code units, and the Go port counts the same units.
- **Numbers hold what JavaScript holds.** A protocol number is `float64` and a protocol integer is `int64`, so a time in milliseconds keeps every digit.
- **Written as Go.** A Go piece uses what Go is best at. Work that can run at once runs in goroutines: one per connection, per subscriber, per agent link, per host link, per outbox delivery, and per independent store read or probe in a fan-out. Goroutines talk over channels, every one takes a `context.Context` and ends when it is cancelled, and shared state has one owning goroutine or a mutex. Waiting is a channel receive or a `select`, never a sleep loop or a poll.
- **Standard library first.** Go code uses the standard library: `net/http`, `database/sql`, `encoding/json`, `flag`, `context`, `sync`, `os/exec`, `log/slog`, `testing`, `go/parser`, `go/types`. A library comes in only where the standard library has nothing and writing it here would be an unreasonable amount of work. The allowed libraries are `modernc.org/sqlite`, because the standard library has no SQLite driver, and `oapi-codegen` with its runtime, which generates the protocol types and client. Any other library needs Bryan's yes first.
- **Tagged unions.** `unions.gen.go` gives each tagged union a discriminator type with one constant per literal, a `Kind()` method that reads the tag, and one accessor per literal, such as `AsTail`. Go code switches on `Kind()` and never calls a numbered accessor such as `AsAgentRead0`. A Go source law holds that every `switch` on a `Kind()` value names every constant of its type: an extractor on `go/parser` and `go/types` writes the facts, and the law is proved in `bun check`. The untagged unions `JsonValue`, `WorktreesCleaned` and `EnvironmentLabelsResult` keep the generated wrapper.
- **Nothing hardcoded.** Every number, path and name in Go is a generated constant or a settings read.
- **Client and server.** `cmd/orch` never imports `internal/store`. A Go source law holds this: an extractor over `go list` writes the import facts, and the law is proved in `bun check`.
- **One writer of generated files.** Nobody edits a `*.gen.go` file. A change goes into the source and the generator.

## Who runs what

- Bryan runs `bun run protocol`, `go build`, and every command CLAUDE.md Rule 1 names.
- `bun check` covers the Go side: `go vet`, `apigen -check` and `go test`.
- Agents type the edits. luna takes the lookups and the mechanical tasks. haiku takes the harder code.

## Checkpoints

The goal is the full port, so work always moves forward. A checkpoint is where the lead reviews and tests what has landed and commits it. It does not hold the next piece back.

- At a checkpoint the lead runs `bun check` and the touched tests, reviews the whole diff since the last checkpoint, and commits with `/cmt`: one commit per logical piece, each building on the last.
- A failure in what the checkpoint landed is fixed then.
- A check that is red only because a later piece is not built yet, or because Bryan has not run his command yet, is written down in the commit message and work goes on.
- While a checkpoint waits on Bryan, agents work the next checkpoint's tasks.

| # | What has landed | Bryan runs | Passes when |
|---|---|---|---|
| 1 | The store schema export, the store generator and the union generator, with their tests | `bun run protocol` | `bun check` is clean; `store-schema.json` lists every drizzle table; `schema.gen.go` and `unions.gen.go` read right on review |
| 2 | `internal/store` opens the store and reads the agent view and live processes; the fixture script and the store parity test | nothing | `bun check` is clean; the parity test compares both reads |
| 3 | The remaining reads: outbox, leases, questions, agent status, runs | nothing | `bun check` is clean; the parity test compares every read of slice 1 |
| 4 | `internal/settings`, the `orch-caller` header, and `cmd/orch` with `whoami` | `go build ./cmd/orch`, then `whoami` against the live orchd beside `orch whoami` | `bun check` is clean; the two `whoami` outputs match |
| 5 | `status`, `result` and `questions` in `cmd/orch`, each with its verb parity test; `cmd/orch-status` deleted | `go build ./cmd/orch`, then each verb beside its TypeScript verb on a live fleet | `bun check` is clean; every verb parity test passes; the live outputs match |
| 6 | The spec for slice 3, the Go orchd, written into this file | reads it | Bryan agrees to it |

## What a Go orch runs under
A Go orch is one binary with no interpreter. `orch-go` starts the `orchd` binary that sits beside it, with the same name suffix: `internal/daemon/client/process.go` `DaemonEntrypoint` returns `ORCHD_ENTRYPOINT` when it is set, else the sibling binary. `orch` starts `dist/daemon/orchd.js` under its JavaScript runtime. Either CLI talks to either orchd.

`OrchRuntime` has no value for Go. The `runtime` setting names the JavaScript runtime that runs the harness-side TypeScript orch still ships: the pi extension and the Claude mod. The Go port of `runningRuntime` takes the versions table as a parameter so its logic matches TypeScript; a Go binary passes an empty table and reads `node`.

## Open: the code under `extensions/`
`packages/orch/extensions/` holds 3,393 lines of per-harness code. `src/` imports nine of its files, 286 lines: the session-env files, which the generated `orchd.SessionEnvs` already covers, three tool vocabularies, and the codex event reader. Those port to `internal/extensions/<harness>/`. The rest runs inside a harness: a pi extension is TypeScript that pi loads, and it cannot be Go. Undecided: which of the remaining extension code a Go orch ships as it is and which it replaces with a Go program, such as a hook that a harness starts as a command.
