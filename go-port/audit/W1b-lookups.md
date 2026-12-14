# Wave 1b lookups: small slices

Every section is a lookup. You change no source file and run no command. You write exactly one
file, the one your section names, under `go-port/audit/`. Paths are relative to the repo root
`/home/bryan/orch`. TypeScript orch is `packages/orch/`. The Go port is `packages/orch-go/`.
Every row carries a `file:line`. A row you could not confirm in the code is left out. Facts
only, in the answer shape given. End with a line `Not checked:` listing what you skipped.

## Uses: the shape of sections U1 to U5
For the import edge your section names, open every Go file of the importing packages that
imports the named package (grep the import path `orch-go/<package>"`). List each symbol the
file uses from it.
Answer shape: one table. Columns: importing `file:line`, symbol used, where the symbol is
declared `file:line`, its kind (type, constant, variable, function), and for a function whether
its body or a function it calls reaches `internal/store`, starts a process or opens a file: yes
with the `file:line`, or no. Under the table, for each importing Go file, one line: the
TypeScript file it ports (from `packages/orch-go/parity.tsv`), the matching TypeScript import
as `file:line`, and whether that import is `import type`.

## U1
Sheet: `go-port/audit/U1-commands-identity.md`
Edge: every package under `packages/orch-go/internal/commands/` to `internal/identity`.

## U2
Sheet: `go-port/audit/U2-commands-policy.md`
Edge: every package under `packages/orch-go/internal/commands/` to `internal/policy` and to `internal/policy/authority`.

## U3
Sheet: `go-port/audit/U3-commands-other.md`
Edge: every package under `packages/orch-go/internal/commands/` to `internal/queue`, `internal/presence`, `internal/grants/garm`, `internal/notify` and `internal/council`.

## U4
Sheet: `go-port/audit/U4-setup-session.md`
Edge: `packages/orch-go/internal/setup`, `internal/setup/composition` and `internal/setup/smoke` to `internal/policy`, `internal/policy/authority` and `internal/identity`; and `internal/shared/session` to `internal/policy`.

## U5
Sheet: `go-port/audit/U5-server-commands.md`
Edge: `packages/orch-go/internal/daemon/server/command-names.go`, `fleet-rows.go` and `work-loop.go` to `internal/commands` and `internal/commands/status`. Also list every other Go file under `packages/orch-go/internal/daemon/` that imports a package under `internal/commands` or `internal/tui` or `internal/cli`.

## Routes: the shape of sections R1 to R6
`packages/orch/src/protocol/route-table.ts` lists 130 methods, each with a `tag` and a
`summary`. Take only the methods your section names. For each, find its handler under
`packages/orch/src/daemon/server/` (grep the method name in quotes), read the handler and its
doc comment, and read the method's params and result schemas in
`packages/orch/src/protocol/methods.ts`.
Answer shape: a tab-separated file, header `method	description	handler`, one row per method in
route-table order. `description` is two or three plain sentences a caller in another language
needs and the summary does not say: what the call changes, what it refuses and with which error
code, and what the caller must have done first. No sentence repeats the summary. No tab and no
line break inside a description. `handler` is the handler's `file:line`. A method whose handler
you could not find gets `handler` `not found` and an empty description.

## R1
Sheet: `go-port/audit/R1-routes.tsv`
Methods: the first 16 with `tag: "agents"`, in table order.

## R2
Sheet: `go-port/audit/R2-routes.tsv`
Methods: the last 16 with `tag: "agents"`, in table order.

## R3
Sheet: `go-port/audit/R3-routes.tsv`
Methods: every method with `tag: "harness"`.

## R4
Sheet: `go-port/audit/R4-routes.tsv`
Methods: every method with `tag: "hosts"` or `tag: "peers"`.

## R5
Sheet: `go-port/audit/R5-routes.tsv`
Methods: every method with `tag: "grants"`, `tag: "daemon"` or `tag: "setup"`.

## R6
Sheet: `go-port/audit/R6-routes.tsv`
Methods: every method with `tag: "queue"`, `tag: "screens"`, `tag: "settings"`, `tag: "councils"`, `tag: "spaces"`, `tag: "reviews"`, `tag: "messages"` or `tag: "questions"`.

## Small packages: the shape of sections P1 and P2
For each Go package your section names, open every non-test file.
Answer shape: one row per package: package, lines, each exported symbol, each package that
imports it (from `go-port/audit/go-imports.tsv`), the TypeScript file it ports (from
`packages/orch-go/parity.tsv`), and the importing package that names its symbols most.

## P1
Sheet: `go-port/audit/P1-small.md`
Packages under `packages/orch-go/internal/`: `extensions/pi`, `protocol/lines`, `config`, `runtimes`, `grants/refusal`, `buildstamp`, `bridge-bundles`, `units`, `orchdir`, `extensions/claude`, `protocol/shapes`, `sessionview`, `protocol`, `recipient`, `groups`, `refusal`, `table`.

## P2
Sheet: `go-port/audit/P2-small.md`
Packages under `packages/orch-go/internal/`: `identity/launch`, `agentstate`, `localprocess`, `run`, `retry`, `text`, `runtime`, `json`, `grants/orch`, `daemon`, `daemon/server/handlers/self`, `services`, `grants/registry`, `format`, `daemon/server/spawn/project`, `settings/fileschema`, `processidentity`, `processplace`.

## X1 The exported TypeScript functions with no Go function, first half
Sheet: `go-port/audit/X1-no-go-func.md`
`packages/orch-go/parity-baseline.json` is a JSON list of strings. Take the lines that contain
`no Go func`, in file order, and do the first 27. Each reads
`<ts file>: no Go func <GoName>`: the TypeScript file exports a function whose PascalCase name
`<GoName>` no Go function in the paired Go package has. The pair is the row of
`packages/orch-go/parity.tsv` whose first column is that TypeScript file.
For each line, open the TypeScript function and the paired Go files.
Answer shape: one row per line: the TypeScript function `file:line`, the Go files of its pair,
and one verdict with its evidence: `renamed` with the Go function that does the same thing
under another name as `file:line`; `inlined` with the Go `file:line` where its body lives inside
another function; `missing` when Go has nothing for it, with every TypeScript caller of the
function as `file:line`; or `typescript-only` with the reason it cannot exist in Go.

## X2 The exported TypeScript functions with no Go function, second half
Sheet: `go-port/audit/X2-no-go-func.md`
The same as X1, for the lines after the first 27.

## X3 Parity scripts no Go test runs, and Go-only rows
Sheet: `go-port/audit/X3-untested-and-go-only.md`
Part 1: in `packages/orch-go/parity-baseline.json`, take the 15 lines that contain
`no Go test runs it`. Each names a script under `packages/orch/scripts/parity/`. For each: the
TypeScript module the script imports as `file:line`, the Go package paired with that module in
`packages/orch-go/parity.tsv`, the `_test.go` files that package has, and whether any Go test
anywhere names the script's path (grep the path under `packages/orch-go`).
Part 2: in `packages/orch-go/parity.tsv`, take every row whose first column is `-`. For each:
the Go file, its first doc comment line, and the TypeScript module whose code it ports, found by
reading the Go file and grepping `packages/orch/src` for its exported names: `file:line`, or
`none` when it ports no TypeScript.

## X4 Every timer left to replace in orchd, TypeScript side
Sheet: `go-port/audit/X4-timers-ts.md`
`packages/orch/timers-baseline.json` maps a file to its timer primitives and counts. Take every
key that starts with `packages/orch/src/daemon/` or `packages/orch/src/hosts/`. Open each file
and find each timer the baseline counts.
Answer shape: one row per timer: `file:line`, the primitive, what the code waits for in one
phrase, the delay and where it comes from (a setting name or a constant), and the event that
already exists in the code and tells it the same thing: the function that fires it as
`file:line`, or `none found`.

## X5 Every timer left to replace outside orchd, TypeScript side
Sheet: `go-port/audit/X5-timers-ts.md`
The same as X4, for every key of `packages/orch/timers-baseline.json` that starts with
`packages/orch/` and not with `packages/orch/src/daemon/` or `packages/orch/src/hosts/`.

## Pure functions: the shape of sections N1 to N6
`packages/orch-go/parity-baseline.json` is a JSON list of strings. A line
`<ts file>: no parity test` names a TypeScript module no parity test covers. Take the lines
your section names. For each module, open it and list its exported functions.
Answer shape: one row per exported function: `file:line`, its name, its parameter types and
return type as written, and `pure` or `not pure`. A function is pure when its result depends
only on its arguments: it reads no file, no environment variable, no clock, no store, no
socket, starts no process, and takes no callback or service object. For a `not pure` function,
name what it touches in three words. Then one line per module: the Go file paired with it in
`packages/orch-go/parity.tsv`, and whether a script already exists at
`packages/orch/scripts/parity/<the module's path under src/, same name>`.

## N1
Sheet: `go-port/audit/N1-pure.md`
Lines whose TypeScript file starts with `src/commands/`, first half in file order.

## N2
Sheet: `go-port/audit/N2-pure.md`
Lines whose TypeScript file starts with `src/commands/`, second half in file order.

## N3
Sheet: `go-port/audit/N3-pure.md`
Lines whose TypeScript file starts with `src/daemon/server/`, the first 27 in file order.

## N4
Sheet: `go-port/audit/N4-pure.md`
Lines whose TypeScript file starts with `src/daemon/server/`, numbers 28 to 54 in file order.

## N5
Sheet: `go-port/audit/N5-pure.md`
Lines whose TypeScript file starts with `src/daemon/server/`, from number 55 to the end, and every line whose file starts with `src/daemon/client/` or `src/daemon/`  outside `server/`.

## N6
Sheet: `go-port/audit/N6-pure.md`
Lines whose TypeScript file starts with `src/settings/`, `src/setup/`, `src/backends/` or `src/adapters/`.

## Wire formats: the shape of sections S1 to S4
Each section names one wire format that has no written specification. Find the code that
writes it and the code that reads it, in TypeScript under `packages/orch/src/` and in Go under
`packages/orch-go/internal/`. Answer shape, one sheet:
1. The format in full, as the code has it: framing, encoding, every field with its type, and
   which fields are optional, each with the `file:line` that proves it.
2. One real example, built from the code or a test fixture, with the fixture's `file:line`.
3. A table of every writer and reader: `file:line`, TypeScript or Go, writes or reads.
4. Every schema that already describes part of it: the zod schema's `file:line`, and its
   component name in `packages/orch/protocol/openapi.json` when it has one.
5. Any difference between the TypeScript and Go code, with both `file:line`s. "none found" when
   there is none.

## S1
Sheet: `go-port/audit/S1-socket-framing.md`
The daemon socket's line protocol: how a request, a reply, an error and a stream item are framed
on the Unix socket or named pipe between the CLI and orchd. Start at `src/daemon/client/` and
`src/daemon/server/` and the files whose names hold `rpc`, `socket` or `line`.

## S2
Sheet: `go-port/audit/S2-presence-files.md`
The files orchd writes under `$ORCH_DIR` that another process reads to find it: `orchd.*`
runtime files, the discovery file with the socket path and port, and `orchd.lock`. Start at
`src/presence/`, `src/daemon/client/process.ts` and `src/daemon/server/orchd.ts`.

## S3
Sheet: `go-port/audit/S3-host-link.md`
The link between two orchds on different hosts: how one orchd reaches another, what it sends to
authenticate, and how a request is forwarded. Start at `src/hosts/` and the files under
`src/daemon/server/` whose names hold `peer`, `link` or `forward`.

## S4
Sheet: `go-port/audit/S4-garm-protocol.md`
What orch sends to and reads from the `garm` command: every argv orch runs, the JSON it writes
to garm's stdin, and the JSON it reads from garm's stdout. Start at `src/grants/garm/`. On the
garm side read only `packages/garm/README.md` and any protocol document under `packages/garm/`;
do not read garm's source.

## N4a
Sheet: `go-port/audit/N4a-pure.md`
Shape: the "Pure functions" heading group above. Lines whose TypeScript file starts with `src/daemon/server/`, numbers 28 to 40 in file order.

## N4b
Sheet: `go-port/audit/N4b-pure.md`
Shape: the "Pure functions" heading group above. Lines whose TypeScript file starts with `src/daemon/server/`, numbers 41 to 54 in file order.

## N7
Sheet: `go-port/audit/N7-pure.md`
Shape: the "Pure functions" heading group above. These modules, each under `packages/orch/`:
- `src/acp/entries.ts`
- `src/acp/link.ts`
- `src/acp/session.ts`
- `src/agent/compaction.ts`
- `src/agent/daemon-client.ts`
- `src/agent/drive-state.ts`
- `src/agent/harness-bridge.ts`
- `src/agent/read.ts`
- `src/agent/tools.ts`
- `src/control/close-attempt.ts`

## N8
Sheet: `go-port/audit/N8-pure.md`
Shape: the "Pure functions" heading group above. These modules, each under `packages/orch/`:
- `src/control/dispatch.ts`
- `src/daemon/server/handlers/status.ts`
- `src/daemon/server/handlers/streams.ts`
- `src/daemon/server/handlers/table.ts`
- `src/daemon/server/handlers/tool-gate.ts`
- `src/daemon/server/handlers/wait.ts`
- `src/daemon/server/handlers/write.ts`
- `src/daemon/server/held-ending.ts`
- `src/daemon/server/held.ts`
- `src/daemon/server/home.ts`

## N9
Sheet: `go-port/audit/N9-pure.md`
Shape: the "Pure functions" heading group above. These modules, each under `packages/orch/`:
- `src/daemon/server/host-events.ts`
- `src/daemon/server/loop-watchdog.ts`
- `src/daemon/server/mail.ts`
- `src/daemon/server/notifier-probe.ts`
- `src/entities/census.ts`
- `src/entities/close-targets.ts`
- `src/entities/inventory.ts`
- `src/grants/garm/index.ts`
- `src/grants/garm/terminal.ts`
- `src/grants/orch/index.ts`

## N10
Sheet: `go-port/audit/N10-pure.md`
Shape: the "Pure functions" heading group above. These modules, each under `packages/orch/`:
- `src/grants/registry.ts`
- `src/grants/store.ts`
- `src/hosts/link.ts`
- `src/notify/monitor.ts`
- `src/notify/router.ts`
- `src/protocol/lane.ts`
- `src/pty/node-pty.ts`
- `src/services.ts`
- `src/shared/host-authorize.ts`
- `src/shared/lookup.ts`

## N11
Sheet: `go-port/audit/N11-pure.md`
Shape: the "Pure functions" heading group above. These modules, each under `packages/orch/`:
- `src/shared/prerequisites.ts`
- `src/shared/shell-prompt.ts`
- `src/shared/space.ts`
- `src/shared/tiling.ts`
- `src/shared/versions.ts`
- `src/types/adapter.ts`
- `src/types/agent-place.ts`
- `src/types/agent-read.ts`
- `src/types/agent.ts`
- `src/types/backend.ts`

## N12
Sheet: `go-port/audit/N12-pure.md`
Shape: the "Pure functions" heading group above. These modules, each under `packages/orch/`:
- `src/types/command.ts`
- `src/types/control.ts`
- `src/types/core.ts`
- `src/types/council.ts`
- `src/types/daemon.ts`
- `src/types/doctor.ts`
- `src/types/grants.ts`
- `src/types/held-session.ts`
- `src/types/notify.ts`
- `src/types/pipes.ts`

## N13
Sheet: `go-port/audit/N13-pure.md`
Shape: the "Pure functions" heading group above. These modules, each under `packages/orch/`:
- `src/types/plexer.ts`
- `src/types/policy.ts`
- `src/types/process.ts`
- `src/types/question.ts`
- `src/types/queue.ts`
- `src/types/screen.ts`
- `src/types/services.ts`
- `src/types/settings.ts`
- `src/types/store.ts`
- `src/worktrees/agent.ts`

## Timers: the shape of sections TM1 to TM7
orch is event driven: code waits on a clock only where no event can tell it what it waits for.
`packages/orch/timers-baseline.json` lists every timer still in runtime code, per file and per
primitive. Each section names files from it. For each timer in your files, read the code around
it and give one row. Find each timer by grepping the primitive in the file.
Answer shape: a tab-separated sheet with the header row
`file	primitive	line	waits_for	verdict	reason`, one row per timer, where:
- `file` is the path exactly as the section gives it, and `primitive` is the name the section gives.
- `waits_for` is five to ten words: what the code is waiting for.
- `verdict` is one of:
  - `deadline`: it bounds how long the code waits for something else, such as a reply, a process
    exit or a caller's own wait argument. The thing it waits for arrives by an event; the timer
    only gives up.
  - `backoff`: it spaces retries of a call that failed for an outside reason, such as a refused
    connection.
  - `sample`: it reads on a schedule something that sends no event, such as the event loop's lag,
    a process table, or the clock itself for a retention sweep.
  - `debounce`: it joins a burst of events into one action.
  - `poll`: it re-checks a state that code in orch itself changes, so that code could announce the
    change instead. Name in `reason` the function that makes the change, as `file:line`.
  - `pause`: it waits a fixed time for no stated event. Name in `reason` what the code assumes
    happened during the pause.
- `reason` is one sentence a reader would accept as the reason the timer stays, for `deadline`,
  `backoff`, `sample` and `debounce`: name what it waits for and why no event can stand in for it.


## TM1
Sheet: `go-port/audit/TM1-timers.tsv`
- `packages/orch/extensions/claude/daemon.ts`: sleep x1
- `packages/orch/extensions/claude/mod-api.ts`: sleep x1
- `packages/orch/extensions/claude/mod.ts`: sleep x4
- `packages/orch/extensions/pi/monitor/watch.ts`: setTimeout x2
- `packages/orch/extensions/pi/seat/ui/takeover.ts`: setTimeout x1
- `packages/orch/extensions/pi/ui/live-render.ts`: setInterval x1
- `packages/orch/src/adapters/model-catalogue.ts`: retrying x1
- `packages/orch/src/adapters/opencode-server.ts`: setTimeout x3, sleep x1
- `packages/orch/src/adapters/opencode-session.ts`: sleep x1
- `packages/orch/src/agent/daemon-client.ts`: setTimeout x1
- `packages/orch/src/agent/model-control.ts`: retrying x1
- `packages/orch/src/agent/tools.ts`: setInterval x1
- `packages/orch/src/backends/tmux/index.ts`: sleep x1

## TM2
Sheet: `go-port/audit/TM2-timers.tsv`
- `packages/orch/src/commands/daemon.ts`: retrying x1
- `packages/orch/src/commands/lock.ts`: sleep x1
- `packages/orch/src/commands/spawn/models.ts`: retrying x1
- `packages/orch/src/commands/spawn/report.ts`: sleep x1
- `packages/orch/src/control/dispatch.ts`: sleep x1
- `packages/orch/src/control/outcome.ts`: setTimeout x1
- `packages/orch/src/daemon/client/process.ts`: retrying x1
- `packages/orch/src/daemon/client/reach.ts`: sleep x1
- `packages/orch/src/daemon/client/rpc.ts`: setTimeout x3
- `packages/orch/src/daemon/client/socket.ts`: setTimeout x1, sleep x1
- `packages/orch/src/daemon/server/acp-probe.ts`: setTimeout x1
- `packages/orch/src/daemon/server/handlers/lifecycle.ts`: retrying x1
- `packages/orch/src/daemon/server/handlers/wait.ts`: retrying x1
- `packages/orch/src/daemon/server/held-ending.ts`: setTimeout x1
- `packages/orch/src/daemon/server/loop-watchdog.ts`: setInterval x1
- `packages/orch/src/daemon/server/orchd.ts`: setInterval x1
- `packages/orch/src/daemon/server/question-waiters.ts`: setTimeout x1

## TM3
Sheet: `go-port/audit/TM3-timers.tsv`
- `packages/orch/src/daemon/server/rpc.ts`: setTimeout x1
- `packages/orch/src/daemon/server/session-agents.ts`: sleep x1
- `packages/orch/src/daemon/server/status-report.ts`: setInterval x1
- `packages/orch/src/daemon/server/terminal-relaunch.ts`: retrying x1, sleep x1
- `packages/orch/src/daemon/server/update.ts`: AbortSignal.timeout x1
- `packages/orch/src/daemon/server/wake.ts`: setTimeout x1
- `packages/orch/src/hosts/link.ts`: setInterval x1, setTimeout x4
- `packages/orch/src/notify/sinks.ts`: AbortSignal.timeout x1
- `packages/orch/src/retry.ts`: sleep x2
- `packages/orch/src/settings/storage.ts`: sleep x1
- `packages/orch/src/setup/smoke.ts`: setTimeout x1, sleep x1

## TM4
Sheet: `go-port/audit/TM4-timers.tsv`
- `packages/orch/src/util.ts`: setTimeout x1, sleep x2
- `packages/orch-go/internal/adapters/claude-version.go`: context.WithTimeout x1
- `packages/orch-go/internal/adapters/claude.go`: context.WithTimeout x1
- `packages/orch-go/internal/adapters/model-catalogue.go`: context.WithTimeout x1, sleep x1, time.NewTimer x1
- `packages/orch-go/internal/adapters/opencode-server.go`: time.After x1, time.AfterFunc x1, time.NewTimer x1
- `packages/orch-go/internal/adapters/opencode-session.go`: time.NewTimer x1
- `packages/orch-go/internal/agent/daemon-client.go`: time.NewTimer x1
- `packages/orch-go/internal/agent/model-control.go`: sleep x1, time.Sleep x1
- `packages/orch-go/internal/agent/tools.go`: time.NewTicker x1
- `packages/orch-go/internal/backends/tmux/index.go`: time.NewTimer x1
- `packages/orch-go/internal/backends/tool-exec.go`: context.WithTimeout x1, sleep x1, time.Sleep x1

## TM5
Sheet: `go-port/audit/TM5-timers.tsv`
- `packages/orch-go/internal/commands/daemon.go`: retrying x1
- `packages/orch-go/internal/commands/lock.go`: time.After x1
- `packages/orch-go/internal/commands/spawn/index/report.go`: sleep x1
- `packages/orch-go/internal/commands/spawn/models.go`: retrying x1
- `packages/orch-go/internal/control/dispatch/dispatch.go`: context.WithTimeout x1, sleep x1
- `packages/orch-go/internal/control/links/close-attempt.go`: sleep x1, time.Sleep x1
- `packages/orch-go/internal/control/outcome.go`: time.NewTimer x1
- `packages/orch-go/internal/daemon/client/process.go`: sleep x1, time.Sleep x1
- `packages/orch-go/internal/daemon/client/reach.go`: sleep x1
- `packages/orch-go/internal/daemon/client/rpc.go`: context.WithTimeout x1, time.AfterFunc x2
- `packages/orch-go/internal/daemon/client/socket.go`: context.WithTimeout x1, sleep x1
- `packages/orch-go/internal/daemon/server/acp-probe.go`: context.WithTimeout x1
- `packages/orch-go/internal/daemon/server/handlers/lifecycle.go`: retrying x1
- `packages/orch-go/internal/daemon/server/handlers/wait.go`: retrying x1

## TM6
Sheet: `go-port/audit/TM6-timers.tsv`
- `packages/orch-go/internal/daemon/server/held-ending.go`: time.AfterFunc x1
- `packages/orch-go/internal/daemon/server/loop-watchdog.go`: time.NewTicker x1
- `packages/orch-go/internal/daemon/server/orchd/orchd.go`: time.NewTicker x1
- `packages/orch-go/internal/daemon/server/rpc.go`: time.AfterFunc x1
- `packages/orch-go/internal/daemon/server/session-agents.go`: time.After x1
- `packages/orch-go/internal/daemon/server/status-report.go`: time.NewTicker x1
- `packages/orch-go/internal/daemon/server/terminal-relaunch.go`: retrying x1, sleep x1
- `packages/orch-go/internal/daemon/server/wake.go`: time.NewTimer x1
- `packages/orch-go/internal/grants/garm/index.go`: context.WithTimeout x1
- `packages/orch-go/internal/hosts/link/link.go`: time.AfterFunc x2, time.NewTicker x1, time.NewTimer x2
- `packages/orch-go/internal/notify/webhook.go`: context.WithTimeout x1
- `packages/orch-go/internal/processidentity/process-identity.go`: context.WithTimeout x1
- `packages/orch-go/internal/retry/retry.go`: sleep x1, time.Sleep x1

## TM7
Sheet: `go-port/audit/TM7-timers.tsv`
- `packages/orch-go/internal/settings/storage.go`: sleep x1, time.Sleep x1
- `packages/orch-go/internal/setup/io.go`: time.NewTicker x1
- `packages/orch-go/internal/setup/smoke/smoke.go`: sleep x2
- `packages/orch-go/internal/shared/sleep.go`: sleep x1, time.NewTimer x1
- `packages/orch-go/internal/util/util.go`: sleep x2, time.Sleep x1
- `packages/orch-go/internal/worktrees/repository.go`: context.WithTimeout x1

# Group F: facts for a fix. Read-only. One markdown sheet each, written to `go-port/audit/<section>-facts.md`.

## TP1
Sheet: `go-port/audit/TP1-facts.md`.
The timer sheets `go-port/audit/TM1-timers.tsv` to `TM7-timers.tsv` hold one row per timer. Take every
row whose `verdict` is `poll` or `pause`. For each, one block:
- `timer`: file:line, and the Go or TypeScript twin's file:line when the twin has the same wait.
- `waits for`: the state or moment the code after the timer needs, in one sentence.
- `changed by`: every place in orch's own code that changes that state, as file:line with the function
  name. Say `outside orch` when another program changes it, and name the program.
- `event today`: an event, callback, waiter or RPC that already fires at that change, as file:line.
  `none` when there is none.
- `callers`: who calls the function that holds the timer, as file:line.
Do not propose a fix. Not checked: list any row you could not trace.

## LT1
Sheet: `go-port/audit/LT1-facts.md`.
Scope: `packages/orch/extensions/claude/`, `packages/orch/extensions/codex/`,
`packages/orch-go/internal/extensions/`, `packages/orch-go/cmd/`. Tests excluded.
List every literal that is a limit, a size, a count, a duration, a port, a file name or a directory
name written in the code: a number other than 0, 1 and -1 used that way, and a quoted path or file
name. One table row each: `file:line`, the literal, what it limits or names in a few words, the same
value's file:line on the other side (TypeScript for a Go row, Go for a TypeScript row, or `none`), and
the key in `packages/orch/src/settings/schema.ts` that already holds this value, or `none`.
Not checked: list any file you skipped.

## EF1
Sheet: `go-port/audit/EF1-facts.md`. Read `go-port/audit/W4-events.md` sections EV3 and EV5 first.
Answer each for TypeScript under `packages/orch/src/` and for the Go twin under
`packages/orch-go/internal/`, as file:line with the function name.
1. Command locks. Every function that releases a command lock: `unlockCommand` and any other. For
   each, the store function it calls and what that store function returns. Where a lock's pattern is
   stored and how a blocked request learns the pattern that blocks it.
2. The pass in orchd that notices a dead process: where it runs, how often, and whether it releases
   the command locks of a dead holder. If nothing releases them, say what does treat a dead holder
   as gone, with file:line.
3. Every caller of `command-lock` and `command-unlock` as an RPC: the CLI code and any other.
4. Every setting `orch lock` reads, with the file:line of its schema entry, default, help line and type.
5. The one server function that creates an agent's row, and each of its callers.
6. The handlers of `report-status`, `report-result`, `report-prompt`, `report-harness-event` and
   `question`: where each is registered, and the exact error each gives for an agent that does not exist.
7. `reportUntilAccepted`: its callers, the settings it reads, and how it tells a refused report from
   an unreachable orchd today.
Do not propose a fix. Not checked: list anything you could not trace.

## EF2
Sheet: `go-port/audit/EF2-facts.md`. Read `go-port/audit/W4-events.md` sections EV4, EV6 and EV7 first.
Answer each for TypeScript under `packages/orch/src/` and for the Go twin under
`packages/orch-go/internal/`, as file:line with the function name.
1. `awaitAgentsUp` and `startupSignal` in `commands/spawn/report`: every caller, every setting read,
   and each field of a status row the startup signals read.
2. How orchd builds the rows of a `status` reply: the function, and where `bridgeAttached` and
   `stateFallback` get their values. Every place that changes what `bridgeAttached` would be for an
   agent: a bridge attaching or detaching.
3. How a harness's traits are found for an agent id inside orchd.
4. `runSetupSmoke` in `setup/smoke`: the loop that waits, what it reads, and which agent state, if
   any, an agent reports when its result is stored. Name the function that stores a result and the
   status it writes with it.
5. `held-ending`: the restart delay, who calls the function that holds it, and how that caller's
   reply is written to the socket: the write call, and whether it takes a callback or returns
   something that tells when the bytes have left.
6. The text caps. `extensions/claude/hooks.ts:33`, `extensions/claude/mod.ts:26`,
   `extensions/claude/asks.ts:54` and `extensions/codex/index.ts:23` each cut text at 400. For each:
   what text is cut and where it is sent. Then how `event_chars` in `src/adapters/claude-plugin.ts:72`
   reaches a Claude mod at run time, and where orchd applies `daemon.harness_event_chars` and
   `monitor.summary_chars` to the same text.
7. The shell timeouts at `extensions/claude/tool-gate.ts:12-13` and `extensions/claude/mod-api.ts:6`:
   what reads each, and whether the number is Claude Code's own documented limit or orch's choice.
Do not propose a fix. Not checked: list anything you could not trace.

# Group G: is this todo item done? Read-only. One markdown sheet each, written to `go-port/audit/<section>-todo.md`.

`go-port/todo.md` lists the job. Many unchecked items have been done since they were written. For
each unchecked item, a line starting `- [ ]`, in the sections your heading names, read what the item
asks, open the files it cites and grep for what it names, and write one line:
`<section>.<item's first six words> | DONE | <file:line that shows it>`, or
`... | NOT DONE | <file:line that shows what is left>`, or
`... | PART | <what is done; what is left, with file:line>`, or
`... | BRYAN | <the command or decision it waits on>` when only Bryan can do it.
Judge by the code as it is now, not by the item's own file:line, which may have moved. Do not fix
anything. Not checked: list any item you could not judge.

## TA1
Sections `00`, `0`, `1`, `1a`, `2`.

## TA2
Sections `3` to `11`.

## TA3
Sections `12` and `13`.

## TA4
Sections `14` to `18`.

# Group H: facts for a package ruling. Read-only. One markdown sheet, `go-port/audit/<section>-facts.md`.

## PK1
Three Go packages under `packages/orch-go/internal/` decide where a process runs and whether it
lives: `processidentity`, `processplace`, `localprocess`. For each package: every exported name with
its one-line purpose; every package that imports it, as a count per importing package with one
file:line each; what it imports from `internal/`; and the TypeScript module each file ports, from
`packages/orch-go/parity.tsv`. Then: which of the three import each other, and whether any importer
is client code, meaning a package under `internal/commands`, `internal/cli` or `internal/daemon/client`.

## PK2
Backend role wrappers. In `packages/orch-go/internal/backends/herdr/index.go`,
`orca/index.go` and `tmux/index.go`, each backend wraps each role of the port in its own small type
with methods that forward to the backend. For each backend, list every such wrapper type as
`<type> <role interface it satisfies> <methods> <file:line>`, and show one wrapper's full code. Then
show how `packages/orch/src/backends/tmux/index.ts` declares the same roles, with file:line, and what
`packages/orch-go/internal/backends/registry/erased.go` does with a role. Then the nullable pointer
idiom: `backends/orca/index.go:176-190`, `backends/herdr/index.go:190-201` and
`adapters/claude.go:70-90` each unpack a pointer, copy to a local and take its address again. Show
each, and grep `internal/` for an existing helper that does this.

## ID1
Sheet `go-port/audit/ID1-facts.md`. Code that picks by a plexer or harness id where it should ask for
a capability. For each place below, on both sides: the code as it is, with file:line; what it needs
from the backend or harness it picks; and the capability, role or trait in
`packages/orch/src/types/backend.ts` or the harness traits that already says so, with file:line, or
`none` when no capability names it.
1. `packages/orch/src/setup/notifiers.ts` near line 356 and `packages/orch-go/internal/setup/notifiers.go` near 72.
2. `packages/orch/src/setup/smoke.ts:16` and `packages/orch-go/internal/setup/smoke/smoke.go:46`: `headless` by name.
3. `packages/orch/src/daemon/server/setup.ts` near line 317: the `headless` backend by id. Say whether the Go twin has the line.
4. Every other comparison of a backend id or harness id against a string literal or an id constant in
   `packages/orch/src/` outside `src/backends/<that backend>/`, `src/adapters/<that harness>` and the
   registries: grep for `=== "tmux"`, `=== "herdr"`, `=== "orca"`, `=== "headless"`, `=== "held"`,
   `=== "pi"`, `=== "claude"`, `=== "codex"`, `=== "opencode"` and the `!==` forms.

## HN1
Sheet `go-port/audit/HN1-facts.md`. How the TypeScript tests reach an orchd, as facts for a harness
that runs the same tests against the Go orchd.
1. Every helper under `packages/orch/test/helpers/` that starts, fakes or connects to an orchd: its
   name, what it starts, in process or as a child process, and how a test tells the CLI code where
   that orchd is, such as an orch directory, a socket path or an environment variable.
2. How many test files use each helper, with three example files each.
3. For the helper most tests use: what a test passes it, and what it would take to start a different
   orchd binary in its place, such as a path to an executable: which lines assume the orchd is the
   TypeScript one in the same process.
4. `packages/orch-go/internal/parity/parity.go`: what it runs and how it finds the script.
5. How a request for a method the server does not know is answered today on both sides: the error
   code and text, with file:line.

# Group I: hand tables in Go that restate generated data. Read-only. One sheet, `go-port/audit/<section>-facts.md`.

The protocol export writes TypeScript's tables into generated Go: every `*.gen.go` under
`packages/orch-go/internal/orchd/`, `internal/types/`, `internal/protocol/wire/`, `internal/store/`,
`internal/settings/fileschema/` and `internal/assets/`. A hand-written Go table that states the same
values is a second copy. In the directories your section names, non-test and non-generated files
only, find every package-level `var` or `const` block, map, slice or `switch` that lists five or more
literal values: ids, names, keys, codes, flag names, help texts, defaults, paths. For each, grep the
generated files for the same values. Write one line per table:
`<go file:line> <name> | <n> values | GENERATED: <gen file:line> <generated name>` when a generated
value states the same thing, or `| TS ONLY: <packages/orch/src file:line>` when TypeScript declares it
and nothing generated carries it, or `| GO ONLY` when it has no TypeScript counterpart.
Do not fix anything. Not checked: list what you could not judge.

## RS1
`internal/commands`, `internal/cli`, `internal/settings`, `internal/setup`.

## RS2
`internal/daemon`, `internal/protocol`, `internal/policy`, `internal/control`, `internal/hosts`.

## RS3
`internal/adapters`, `internal/backends`, `internal/notify`, `internal/agent`, `internal/extensions`,
`internal/types` hand files, and every other directory under `internal/` not named in RS1 or RS2.

# Group J: which todo items are done now. Read-only. One sheet, `go-port/audit/<section>-done.md`.

`go-port/todo.md` lists the job's items as `- [ ]` and `- [x]`. Its boxes are out of date. For every
item under the headings your section names, decide from the code as it is now, not from any note or
audit file: open the files the item names, or grep for what it describes. Write one line per item,
in the file's order:
`<todo.md line number> | DONE | <file:line that shows it>` or
`<todo.md line number> | PART | <what is done, file:line> | <what is left, in one clause>` or
`<todo.md line number> | OPEN | <file:line that shows it is still as the item describes>` or
`<todo.md line number> | UNSURE | <what you could not check and why>`.
An item about a command only the user runs, such as a build, a test run or `bun run protocol`, is
`OPEN | user command`. End the sheet with one line: `TOTAL done <n> part <n> open <n> unsure <n>`.
Do not edit `go-port/todo.md`.

## TD1
The first eight `## ` headings of `go-port/todo.md`.

## TD2
The ninth to the sixteenth `## ` headings.

## TD3
Every `## ` heading after the sixteenth.

# Group K: the settings type stated twice. Read-only. One sheet, `go-port/audit/ST1-facts.md`.

## ST1
Go holds the resolved settings twice: the hand-written `types.OrchSettings` tree in
`packages/orch-go/internal/types/settings.go` from line 149, and the generated `orchd.TunedSettings`
in `packages/orch-go/internal/orchd/orchd.gen.go` near line 9608. Compare them section by section
and field by field. Write:
1. One line per section of the settings, such as timeouts or daemon:
   `<section> | hand <type name> <n> fields | generated <how it is declared: a named type or an inline struct> <n> fields`.
2. One line per field that differs: `<section>.<json name> | hand <Go name> <Go type> | generated <Go name> <Go type>`,
   or `only hand` or `only generated`. A field that differs only in the case of its Go name, such as
   `LockWaitMS` and `LockWaitMs`, counts: list it.
3. `USES: <n>` with the count of `types.OrchSettings` in non-generated Go files, and the ten Go field
   names read most often, each with its count: grep for `Settings.<Section>.<Field>` shapes.
4. What else the hand file declares that the generated type has no counterpart for: methods on the
   types, constructors, and types that are not settings sections, each as file:line.
Do not fix anything.

# Group L: differences the specs list. Read-only. One sheet, `go-port/audit/<section>-bugs.md`.

Each spec under `packages/orch/docs/protocol/` ends with a list, "Differences in the Go port". Each
entry claims the Go port does something the TypeScript does not. For every entry of the specs your
section names, open the TypeScript and the Go it talks about as they are now, and write one line:
`BUG | <spec file> entry <n> | ts <file:line> does <x> | go <file:line> does <y> | the exact change that makes Go equal`
or `GONE | <spec file> entry <n> | <go file:line> now does the same as <ts file:line>`
or `UNSURE | <spec file> entry <n> | <what you could not read>`.
TypeScript is the source of truth: the change is always to the Go. Do not fix anything.

## SB1
`packages/orch/docs/protocol/exit-codes.md` and `packages/orch/docs/protocol/presence-files.md`.

## SB2
`packages/orch/docs/protocol/event-lines.md`, and every other `.md` file under
`packages/orch/docs/protocol/` that has such a list.

# Group M: Go ports that landed with no test run. Read-only. One sheet, `go-port/audit/<section>-drift.md`.

Each pair below was ported from TypeScript to Go by reading, and no Go test has run. Read the
TypeScript function whole, then the Go function whole, statement by statement. TypeScript is the
source of truth. Write one line per difference in behavior:
`BUG | <go file:line> | ts <file:line> does <x> | go does <y> | the exact change that makes Go equal`.
A difference in behavior is a different result, error text, order of effects, request sent, wake,
timeout value or branch taken for some input. Naming and style are not differences. Also write
`COMPILE | <go file:line> | <what will not compile and why>` for anything that cannot compile by
your reading, such as an undefined name, a wrong argument count or a type that does not match.
End with `CHECKED: <function> ...` naming every function you compared. Do not fix anything.

## DR1
- `src/daemon/server/handlers/wait.ts` and `internal/daemon/server/handlers/wait.go`, every function.
- The `wait` case of `src/daemon/server/handlers/drive.ts` and of `internal/daemon/server/handlers/drive.go`.
- `acceptResultReport` in `src/daemon/server/status-report.ts` and `AcceptResultReport` in `internal/daemon/server/status-report.go`.
- `attachLink` and `detachLink` in `src/control/agent-links.ts` and their twins in `internal/control/links/agent-links.go`, with their callers in `rpc` and `session-agents` on both sides.

## DR2
- `reportUntilAccepted`, `requestOutcome`, `requestOnce` and `reportOnce` in `src/daemon/client/socket.ts` and their twins in `internal/daemon/client/socket.go`.
- `src/setup/smoke.ts` and `internal/setup/smoke/smoke.go`, every function.
- `awaitAgentsUp` in `src/commands/spawn/report.ts` and its twin in `internal/commands/spawn/index/report.go`.

## DR3
- `src/commands/lock.ts` and `internal/commands/lock.go`, every function.
- `src/daemon/server/handlers/command-lock.ts` and `internal/daemon/server/handlers/command-lock.go`, every function.
- `src/daemon/server/command-lock-holders.ts` and `internal/daemon/server/command-lock-holders.go`.
- `src/daemon/server/waiters.ts` and `internal/daemon/server/waiters.go`.
- The text cap uses in `extensions/claude/hooks.ts` and `internal/extensions/claude/hooks.go`, and in `extensions/codex/index.ts` and `internal/extensions/codex/index.go`.

# Group N: where the event is, for a timer that must go. Read-only. One sheet, `go-port/audit/<section>-event.md`.

Each section names a timer that polls something orch itself knows. Read the TypeScript first, then
the Go twin. Write, with file:line for every fact:
1. `TIMER:` the timer, what it reads on each tick, and what it does when the read changes.
2. `WRITES:` every place that changes what the timer reads: the function, who calls it, and whether
   orchd or another program makes the change.
3. `EVENT:` for each write orchd makes, the wake or publish that already runs there, or `none`.
4. `OUTSIDE:` what the timer reads that only another program changes, with no orch write at all.
5. `DESIGN:` the smallest change that removes the timer: which wait replaces it, on which key, woken
   from which write. If part of it must stay a timer, say which part and why.
Do not fix anything.

## TV1
orchd coming up. `packages/orch/src/commands/daemon.ts:48` retries status calls until orchd answers,
and `packages/orch/src/daemon/client/reach.ts` probes in a loop with a sleep. Cover every path that
starts orchd or waits for one another process is starting: who spawns it, with which stdio, and what
orchd does at the moment its socket listens.

## TV2
The liveness tick. `startLivenessTick` in `packages/orch/src/daemon/server/status-report.ts` and its
`setInterval`. Cover each thing the tick does, and for process exit say, per form of agent, whether
orchd holds the child's handle and so gets its exit as an event.

## TV3
The question reminder. `packages/orch/src/agent/tools.ts` and its `setInterval`, and whatever orchd
does about unanswered questions: grep `renag` in `packages/orch/src` and read
`packages/orch/test/daemon-renags-questions.test.ts`. Say whether two things remind about one question.

# Group O: places the types let a wrong program compile. Read-only. One sheet, `go-port/audit/<section>-types.md`.

Read the two sections "Types" and "Modules" of `go-port/audit/AGENT-RULES.md` first: they state the
rules. Search only the directories your section names. Skip generated files (`*.gen.go`, anything
under `protocol/` that a generator writes) and test files. One line per finding:
`<KIND> | <file:line> | <the code, shortened> | <the type that should hold it, by name>`
Kinds:
- `CAST`: TypeScript `as X` other than `as const`, `!` non-null assertion, `any`. Go: `any` or
  `interface{}` as a parameter, field or map value, a type assertion without the `, ok` form,
  `map[string]any`.
- `SWITCH`: a switch or if-chain over a closed set of kinds, states or ids with no exhaustive
  check: TypeScript without a `never` default, Go without a default that returns an error or panics.
- `PAIR`: two fields that must agree, such as a boolean beside an optional value, or two optionals
  where only some combinations are valid. Name the variants a sum type would have.
- `PRIM`: a bare `string` or number for an agent id, key, dispatch id, host id, path or a
  millisecond count in an exported signature, where a named type for it exists elsewhere in the tree.
  Name the existing type and where it is declared.
- `COPY`: a hand-written type, enum list or constant that restates a generated one or a protocol
  shape. Name the generated one.
- `SHALLOW`: an exported function whose body only calls one other function with the same arguments.
End with `COUNTS:` per kind. Do not fix anything. Do not list a finding you did not open and read.

## TY1
Go: `packages/orch-go/internal/daemon/server/` and every directory under it.

## TY2
Go: `packages/orch-go/internal/commands/`, `internal/control/`, `internal/agent/`, `internal/daemon/client/`.

## TY3
Go: every other directory under `packages/orch-go/internal/` except `orchd/`, `protocol/`, `apigen/`.

## TY4
TypeScript: `packages/orch/src/daemon/` and `packages/orch/src/commands/`.

## TY5
TypeScript: every other directory under `packages/orch/src/`, and `packages/orch/extensions/`.
