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
