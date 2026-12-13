# Go port: lookups for the plan

Each section is a read-only lookup. Read the code, write the one report file the section names, edit nothing else.
Give every fact as `path:line`. Write what the code says; where the code does not answer, write "not found" for that item.

## L1 Store schema map
Question: what SQLite schema does drizzle write, and which read functions serve the agent view, processes, outbox, leases and questions?
Read: packages/orch/src/db/schema.ts, packages/orch/drizzle/ (newest migration only, to confirm names), packages/orch/src/store/.
Answer shape, in go-port/findings/L1-schema.md:
- One table per SQLite table: column name, SQLite type, nullable, default, primary key, foreign key, plus its indexes. Note every column drizzle stores as JSON text or as an integer timestamp or boolean.
- For each of: agent view, agent processes, outbox, leases, questions, agent status, runs, events: the exported read functions in packages/orch/src/store/ as `name(params): return type` with path:line, and the tables each one reads.
- How the connection is opened in packages/orch/src/store/connection.ts: pragmas set, WAL mode, busy timeout, where the db file path comes from.
Report: one line. "done: go-port/findings/L1-schema.md" or "blocked: <exact error>".

## L2 Read verbs over REST
Question: for the CLI verbs `ls`, `status`, `result`, `questions`, `whoami`, which RPC methods does each call and what is each one's REST route and generated Go client call?
Read: packages/orch/src/commands/registry.ts and the command files it names, packages/orch/src/protocol/routes.ts, packages/orch/src/protocol/methods.ts, packages/orch/protocol/openapi.json, packages/orch-go/internal/orchd/orchd.gen.go, packages/orch-go/internal/daemon/dial.go, packages/orch-go/cmd/orch-status/main.go.
Answer shape, in go-port/findings/L2-read-verbs.md:
- One table: verb, command function path:line, each RpcMethod it calls in order, that method's HTTP method and path from routes.ts, its params schema and result schema names, the operationId in openapi.json, and the generated Go client method name and its request and response type names in orchd.gen.go.
- For each verb: what the CLI does with the result beyond printing it, such as scope filtering, sorting, column building, with path:line.
- How the caller credential is sent on a REST call: header or body field, with path:line on the TS server side and in dial.go.
- What cmd/orch-status/main.go does, step by step.
Report: one line. "done: go-port/findings/L2-read-verbs.md" or "blocked: <exact error>".

## L3 Unions and settings
Question: how do the protocol's discriminated unions come out in Go today, and how is settings.json defined and loaded?
Read: packages/orch/src/protocol/ (every `z.discriminatedUnion` and `z.union`), packages/orch/protocol/openapi.json, packages/orch-go/internal/orchd/orchd.gen.go, packages/orch-go/internal/apigen/, packages/orch/src/settings/.
Answer shape, in go-port/findings/L3-unions-settings.md:
- One table of unions: zod name, path:line, discriminator field, variant list, the schema name in openapi.json, the Go type oapi-codegen generated for it, and the generated accessor methods for it, such as `AsX`, `FromX`, `Discriminator`, `ValueByDiscriminator`. Mark each union that came out as `interface{}`, `json.RawMessage` or a struct with no accessors.
- What packages/orch-go/internal/apigen/ changes in the oapi-codegen output or config, with path:line.
- Settings: where SETTINGS_FILE_SCHEMA and SETTINGS_DEFAULTS are defined, the top-level keys, how the global file and the project `--local` file are found and merged, with path:line. Whether any script already exports the settings schema as JSON Schema.
Report: one line. "done: go-port/findings/L3-unions-settings.md" or "blocked: <exact error>".

## L4 Laws and checks
Question: how do the laws and the check scripts read TypeScript source, so the plan can say how they cover Go?
Read: packages/orch/laws/LAWS.bend (the header), scripts/laws/ and packages/orch/scripts/ (facts.ts, check-layers.ts, check-bridge.ts, any check-protocol script), the `check` scripts in package.json at the root, in packages/orch and in packages/orch-go.
Answer shape, in go-port/findings/L4-laws.md:
- One table of fact extractors: topic, script path:line, which source files or directories it reads, how it reads them (TypeScript compiler API, regex, import graph), and the `*Facts.bend` file it writes.
- One table of laws grouped by the facts file they depend on: law name, one line on what it holds.
- Which laws and checks are about things a Go orchd would also have: the layer boundary, one dispatcher, wire formats in one adapter, garm reached only through its protocol, no hardcoded settings. For each, the path:line of the check.
- What `bun check` runs for packages/orch-go today, step by step.
Report: one line. "done: go-port/findings/L4-laws.md" or "blocked: <exact error>".
