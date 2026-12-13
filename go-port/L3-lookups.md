# go-port: lookups for the Go orchd and the parity tests

Each section is a read-only lookup. Read the code, write the one report file the section names, edit nothing else.
Give every fact as `path:line`. Quote code verbatim in fenced blocks where the section asks for source. Write what the code says; where the code does not answer, write "not found" for that item.

## L9 How drizzle applies the migration files
Question: what must a Go program do to apply `packages/orch/drizzle/` to a store so that drizzle's own migrator then sees every migration as applied, and the reverse?
Read: node_modules/drizzle-orm/ (the SQLite migrator that `packages/orch/src/store/connection.ts` imports as `migrate`, and the `readMigrationFiles` it calls; follow the imports to the real `.js` files), packages/orch/drizzle/ (every folder), packages/orch/src/store/connection.ts, packages/orch/scripts/db/.
Answer shape, in go-port/findings/L9-migrator.md:
- The exact import of `migrate` in connection.ts and the `.js` file it resolves to.
- The full source, quoted, of the migrator function and of the function that reads the migration folder.
- The table that records applied migrations: its exact `CREATE TABLE` statement, each column, and what value each column holds for one migration.
- How a migration's hash is computed: the exact bytes hashed, the algorithm, the encoding. How its timestamp or name is derived from the folder name.
- How the migrator decides which migrations to run: the exact comparison.
- How `migration.sql` is split into statements: the exact separator.
- The transaction boundary: one transaction for all, one per migration, or none, and what happens to foreign key enforcement during it.
- What `predatesMigrations` in connection.ts checks, quoted.
- For each folder in packages/orch/drizzle/: its name and the number of statements in its `migration.sql`.
Report: one line. "done: go-port/findings/L9-migrator.md" or "blocked: <exact error>".

## L10 How a law and its facts are added
Question: what files and what syntax does a new law with a new facts file need, so a Go program can feed the laws?
Read: packages/orch/laws/ (LAWS.bend, PROOF.bend, one small topic in full such as Thinking: its model, laws, proof and facts files, and Facts.bend), packages/orch/scripts/laws/ (facts.ts, bend.ts, source.ts, topics/thinking.ts), scripts/bend.ts at the repo root, the `laws` script in packages/orch/package.json, packages/garm/laws/ and the `check` script in packages/garm/package.json.
Answer shape, in go-port/findings/L10-laws-how.md:
- Every file of the Thinking topic, quoted in full, with one line on what each is for.
- The full source of packages/orch/scripts/laws/bend.ts and of facts.ts, quoted.
- How PROOF.bend and LAWS.bend pull in a topic: the exact lines for Thinking.
- For two source laws in LAWS.bend, `runtime_portable` and `no_import_cycles`: the law, its proof, and the definitions in Facts.bend it reads, quoted, plus the code in source.ts that produces those definitions.
- The command `bun check` runs to prove the laws, step by step, and what its output looks like when a proof fails. Do not run it; read scripts/bend.ts.
- How garm, a Rust crate, produces its facts files: the Rust example programs, what they write and where, and how its `check` script runs them.
- A numbered list: the exact files to create or edit to add a topic `GoLayers` whose facts a Go program writes into `packages/orch-go/laws/GoLayersFacts.bend`.
Report: one line. "done: go-port/findings/L10-laws-how.md" or "blocked: <exact error>".

## L11 The handlers behind the read routes
Question: what does orchd do to answer `self`, `status`, `capacity`, `resolve-target`, `agent-read`, `runs`, `questions` and `daemon-status`?
Read: packages/orch/src/daemon/server/handlers/ (table.ts and the files it imports handlers from), packages/orch/src/daemon/server/fleet-status.ts, fleet-rows.ts, capacity.ts, packages/orch/src/identity/, packages/orch/src/policy/caller.ts, packages/orch/src/commands/target.ts, packages/orch/src/presence/store.ts, packages/orch/src/protocol/methods.ts.
Answer shape, in go-port/findings/L11-read-handlers.md:
- For each of the eight methods: its params and result schema names with path:line, the handler function with path:line, and the handler's full call tree down to store reads and in-memory state, as an indented list with path:line on every entry.
- For each method: every piece of in-memory state it reads that is not a store query, such as the held presence maps, liveness, the session registry, with where that state is built and what keeps it current.
- For each method: every side effect, such as a registration write on `self`, with path:line.
- How the caller credential in the params becomes a caller identity: the full source of the function that resolves it, quoted.
- How liveness of an agent is decided: the full source, quoted, and what process probing it does.
- Which of the eight an orchd could answer from the store alone, and for the others exactly what else it needs.
Report: one line. "done: go-port/findings/L11-read-handlers.md" or "blocked: <exact error>".

## L12 How the tests stand up an orchd
Question: how do the TypeScript tests start an orchd or a stub of one, and how does a CLI verb's test run the verb?
Read: packages/orch/test/helpers/ (every file), packages/orch/test/commands-events.test.ts, packages/orch/test/daemon-rpc.test.ts, packages/orch/test/daemon-events.test.ts, and the test files whose names start with `commands-` or `rest-`.
Answer shape, in go-port/findings/L12-test-orchd.md:
- Every helper in packages/orch/test/helpers/ that starts an RPC server, a stub handler table or a full orchd: its signature, its full source quoted, and which test files use it.
- How a test seeds agents, leases, status and questions before it asks orchd: the helpers and their signatures.
- How a test runs a CLI verb in process and captures stdout and the exit code: the helper or the pattern, with one full example test quoted.
- Whether any test runs the CLI as a child process against an orchd it started, with the file and the code quoted.
- Which tests exercise the REST envelope over a real socket, with the code that builds the HTTP request quoted.
- Which of these tests are Bryan-only because they open a pane, a terminal or a real plexer. List them by file, with the line that shows it.
- How the orch dir of a test is chosen and passed to both the server and the client.
Report: one line. "done: go-port/findings/L12-test-orchd.md" or "blocked: <exact error>".

## L13 The line protocol and the streams
Question: what does a Go orchd have to speak so the TypeScript CLI, the pi extension and the Claude mod can talk to it unchanged?
Read: packages/orch/src/protocol/lines.ts, packages/orch/src/daemon/client/ (every file), packages/orch/src/daemon/server/rpc.ts, packages/orch/src/daemon/server/replay.ts, packages/orch/src/daemon/server/event-bus.ts, packages/orch/src/daemon/server/http-envelope.ts.
Answer shape, in go-port/findings/L13-line-protocol.md:
- Every line shape, client to server and server to client, field by field, with one example line each, built from the schemas in lines.ts.
- The connection lifecycle over the unix socket and over TCP: the first line a client sends, how the token is checked on TCP, the `hello` exchange if there is one, with the source quoted.
- How a request is matched to its reply: ids, ordering, whether a client pipelines several requests on one connection.
- `subscribe-events`: the request, every line the server then sends, how `place`, `seq` and `log` work, what `snapshot-required` means and when it is sent, how a slow subscriber is dropped, with the source quoted from rpc.ts and replay.ts.
- `watch` and `await-pushes`: the same detail, including how long a call is held open and what ends it.
- `attach` and the bridge link: which methods a bridge calls, in what order, and what the server pushes to it.
- How the client finds the server: socket first or port first, the files read, the retry and backoff, and how it starts orchd when none answers, with path:line.
- Every timeout and size limit on the wire, and the setting or constant each comes from.
Report: one line. "done: go-port/findings/L13-line-protocol.md" or "blocked: <exact error>".

## L14 Port inventory, first half
Question: what is every TypeScript module to port, what does it depend on, and in what order can the modules be ported?
Scope: packages/orch/src/ files directly in `src/`, and the directories `shared`, `policy`, `identity`, `protocol`, `settings`, `store`, `db`, `presence`, `notify`, `types`, `hosts`, `queue.ts`, `control`.
Answer shape, in go-port/findings/L14-inventory-a.md:
- One table row per `.ts` file in scope: path, line count, its exported functions and constants by name, the files in packages/orch/src/ it imports values from (not types), and one of `pure` (no file, network, process, clock, random or store access, directly or through an import), `store` (reads or writes the store), `io` (files, sockets, child processes, environment), `types` (declares types or zod schemas only).
- For each `pure` file: whether a laws topic in packages/orch/scripts/laws/topics/ already exercises it, and which test files in packages/orch/test/ import it.
- A port order: the files in scope grouped into rounds, where round 1 imports no value from an unported file in scope, round 2 imports values only from round 1, and so on. Name every file in exactly one round.
- Every import cycle among the files in scope.
Report: one line. "done: go-port/findings/L14-inventory-a.md" or "blocked: <exact error>".

## L15 Port inventory, second half
The same question and the same answer shape as L14, for this scope: packages/orch/src/ directories `daemon`, `commands`, `cli`, `adapters`, `backends`, `acp`, `agent`, `grants`, `council`, `entities`, `pty`, `setup`, `tui`, `worktrees`, `bridge-bundles`, `config.ts`.
Treat a file outside this scope as already ported when you build the rounds, and list for each round-1 file which outside files it needs.
Write go-port/findings/L15-inventory-b.md.
Report: one line. "done: go-port/findings/L15-inventory-b.md" or "blocked: <exact error>".

## L16 Check two landed tasks against their specs
Read the task sections and the working tree, and report every place the code differs from its section.
- go-port/W3.md section T1 against these files: packages/orch/src/protocol/discovery.ts, packages/orch/src/store/connection.ts, packages/orch/src/daemon/server/doctor/store.ts, packages/orch/src/shared/agent-id.ts, packages/orch/src/shared/session-env.ts, packages/orch/scripts/protocol/export.ts, packages/orch/scripts/protocol/openapi.ts.
- go-port/W2.md section T2 against packages/orch/scripts/store-fixture.ts and packages/orch/test/store-fixture.test.ts, once both files exist. If they do not exist yet, say so and check only the first.
Also report, for each file: any `as` cast other than `as const`, any `any`, any import the file no longer uses, any other use of the names `ID_PATTERN` or the literal `"orch.db"` left anywhere under packages/orch/src/.
Answer shape, in go-port/findings/L16-check.md: one line per finding as `path:line: what differs`, or "no findings" per task.
Report: one line. "done: go-port/findings/L16-check.md, <n> findings" or "blocked: <exact error>".

## L17 Protocol schemas the document leaves out
Question: which zod schemas of the protocol never reach packages/orch/protocol/openapi.json, so the Go side has no generated type for them?
Read: every file in packages/orch/src/protocol/ and packages/orch/src/protocol/shapes/, packages/orch/scripts/protocol/export.ts, packages/orch/scripts/protocol/openapi.ts, and the `components.schemas` keys of packages/orch/protocol/openapi.json.
Answer shape, in go-port/findings/L17-missing-schemas.md:
- How a schema gets into `components.schemas`: through a route, and through which explicit list in export.ts for schemas no route names, such as TunedSettings and ServerLine, with path:line and the code quoted.
- A table of every exported zod schema in the two directories: its constant name, its file:line, its `.meta({ id })` if it has one, whether that id is a key of `components.schemas`, and whether a TypeScript type is inferred from it and exported.
- The list of schemas that are missing from the document, each with: whether it has an id and a description, which schemas it is built from, and every file under packages/orch/src/ outside protocol/ that imports it or its inferred type, as path:line.
- For each missing schema, the exact edit that would add it by the mechanism export.ts already has, and any problem the export's own checks would raise for it, read from the check functions in export.ts.
Change nothing.
Report: one line. "done: go-port/findings/L17-missing-schemas.md, <n> missing" or "blocked: <exact error>".
