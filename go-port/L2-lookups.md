# go-port: lookups for checkpoints 2 to 5

Each section is a read-only lookup. Read the code, write the one report file the section names, edit nothing else.
Give every fact as `path:line`. Quote code verbatim in fenced blocks where the section asks for source. Write what the code says; where the code does not answer, write "not found" for that item.

## L5 The store readers of slice 1, and how a store is seeded
Question: what exactly does each TypeScript reader return, and how does a script build a store with the real writers?
Read: packages/orch/src/store/, packages/orch/src/presence/store.ts, packages/orch/src/protocol/shapes/, packages/orch/scripts/laws/topics/close.ts, packages/orch/scripts/laws/topics/callers.ts, packages/orch/test/helpers/tempdir.ts, packages/orch/test/helpers/agent.ts.
Answer shape, in go-port/findings/L5-readers.md:
- For each of: the agent view (one agent, and every agent), live processes, outbox, leases, questions, agent status, runs: every exported read function in packages/orch/src/store/ for it, with its full source quoted, its path:line, and its result type written out field by field with each field's TypeScript type, resolving every named type down to its fields.
- For the agent view: every table it joins and every derived field, with the expression that derives it.
- For each table those readers read: the exported writer functions that insert or update it, as `name(params): return` with path:line.
- The full source of the code in close.ts and callers.ts that makes a temporary store, seeds it and removes it, and of every helper those lines call.
- How a store is opened and closed for a script: the calls and their path:line, and how queued writes are flushed before the file is read by another process.
Report: one line. "done: go-port/findings/L5-readers.md" or "blocked: <exact error>".

## L6 The caller credential and the CLI's output
Question: what does the TypeScript CLI send as its caller credential, and how do `whoami`, `status`, `questions` and `result` print?
Read: packages/orch/src/identity/, packages/orch/src/protocol/http.ts, packages/orch/src/daemon/server/http-envelope.ts, packages/orch/src/commands/whoami.ts, packages/orch/src/commands/results.ts, packages/orch/src/commands/status/, packages/orch/src/table.ts, packages/orch/src/format.ts, packages/orch/src/cli/.
Answer shape, in go-port/findings/L6-caller-output.md:
- The CallerCredential schema field by field, with path:line.
- The full source of `callerCredential()` and of every function it calls down to the environment reads and process reads, quoted, with path:line. A list of every environment variable read, and for each harness how its session is detected.
- How http-envelope.ts reads the `orch-caller` header and what it does when the header is absent or malformed, with the source quoted.
- For `whoami`: the full source of the command, and the exact text output for an orch caller and for a plain shell, built from the code.
- For `questions`, `result` and `status`: the functions that build the text output and the `--json` output, quoted, with every helper they call in table.ts and format.ts named with path:line. How column widths, truncation, colour and the terminal width are decided.
- How the CLI parses global flags and a verb's flags: the entry point, the parse function and the usage error path, with path:line.
- The exit code of each of the four verbs on success, on a refusal and on a daemon that is not running.
Report: one line. "done: go-port/findings/L6-caller-output.md" or "blocked: <exact error>".

## L7 Settings, read to the last key
Question: what must a Go settings reader do to hold the same settings as the TypeScript one?
Read: packages/orch/src/settings/, packages/orch/scripts/protocol/export.ts, packages/orch/protocol/openapi.json (search `TunedSettings` and `x-orch-settings-defaults`), packages/orch-go/internal/orchd/orchd.gen.go (search `TunedSettings`), packages/orch-go/internal/orchd/constants.gen.go.
Answer shape, in go-port/findings/L7-settings.md:
- The full source, quoted with path:line, of: `parseSettingsText`, the function that maps the validated file into full settings, the functions in read.ts that fill defaults, and the project merge in project.ts.
- The merge rule in plain words: for an object, an array, a record and a scalar, what the project file's value does to the install file's value, each with the path:line that decides it.
- Which keys are install-only and where that list lives.
- How the project directory is chosen for a CLI call and for orchd answering an agent, with path:line.
- What happens on a settings file that is missing, empty, not JSON, or fails the schema, with the exact message text.
- Whether the Go type `TunedSettings` in orchd.gen.go has every key of `SETTINGS_DEFAULTS`: list any key of one that the other lacks. How the settings with a record or union type came out in Go.
- Where `daemon.request_timeout_ms` is defined, its default, and every place the CLI reads it.
Report: one line. "done: go-port/findings/L7-settings.md" or "blocked: <exact error>".

## L8 How orchd boots, and how the store is migrated
Question: what does orchd do from process start to serving its first request, and how are the migration files applied?
Read: packages/orch/src/daemon/server/orchd.ts, packages/orch/src/daemon/server/rpc.ts (startRpcServer), packages/orch/src/daemon/server/http-envelope.ts, packages/orch/src/protocol/discovery.ts, packages/orch/src/store/connection.ts, packages/orch/drizzle/ (the folder layout and one migration folder), packages/orch/src/daemon/server/store-recovery.ts.
Answer shape, in go-port/findings/L8-boot.md:
- The boot sequence as a numbered list, each step with path:line: what is read, what is written, what is started, in order.
- `orchd.lock`: the record's fields, how it is taken, how a stale one is detected, and what a second orchd does when it finds a live one, with the source quoted.
- `orchd.sock`, `orchd.port`, `orchd.token`: who writes each, when, with what content and file mode.
- How one connection is told apart as a line-protocol client or an HTTP client, with the source quoted.
- How an HTTP request becomes a call to the one dispatcher and how its result becomes the response: status codes, error body shape, headers, with path:line.
- Migrations: the layout of packages/orch/drizzle/, how connection.ts applies it, the name and columns of the table that records applied migrations, how a migration's hash or tag is computed and compared, and whether statements run in one transaction, each with path:line. Quote the code that applies them.
- Every pragma set on open, in order, with path:line.
Report: one line. "done: go-port/findings/L8-boot.md" or "blocked: <exact error>".
