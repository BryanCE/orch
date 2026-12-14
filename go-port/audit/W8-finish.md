# W8 Finish: type fixes and the last failing Go tests

Rules for every section: read `go-port/audit/AGENT-RULES.md` first. Run no test, build, vet or lint: the lead runs them and sends failures back. No `any`, no unchecked type assertion, no reflection in Go; no `as`, no `any`, no `!` in TypeScript. Never edit a `*.gen.go` file. Go paths are under `packages/orch-go/`, TypeScript under `packages/orch/`. TypeScript is the truth: where Go differs, fix Go.

## R5 Three failing Go tests in the CLI

1. `internal/commands/spawn/index/report_test.go` `TestPinModelsWaitsForTheAgentThenSetsItOnce` and `TestPinModelsWithoutStartupSignalSetsAtOnce` fail with: `could not pin agent-up (agent-up) to m:off: orchd holds no lock and nothing answered; its endpoint is stale, not busy` and `requests = [daemon-status], want one set-model and no wait`. The code under test now asks the fake `daemon-status` first and the fake's answer is not a valid daemon status, so the client decides orchd is stale. Read `internal/commands/daemon.go` `FetchDaemonStatus` and what calls it on the pin path, and the fake in `internal/daemon/client/clienttest/fake-orchd.go`. Read the TypeScript `src/commands/spawn/models.ts` and `test/spawn-models-pin.test.ts`: if TypeScript's pin path sends no `daemon-status`, Go must not either: find why Go sends it and remove that. If TypeScript does send it, make the Go test's fake answer it with a valid status as the TypeScript test does.
2. `internal/daemon/client/socket_test.go:181` `TestSocketParity`, call `reportUntilAccepted`: Go's recorded result is an object `{"sent":[...],"value":{"error":"agent-wait: orchd answered a result that is not its schema..."}}` and TypeScript's is `{"error":"agent-wait: orchd answered a result that is not its schema..."}`. Read `scripts/parity/daemon/client/socket.ts` for how it records this call when it throws, and make the Go test record the same shape for an error.
3. `internal/commands/verbs/results_parity_test.go:15` `TestHumanResultParity`, call `humanResult([null])`: Go gives `""`, TypeScript gives `"null"`. Read `src/commands/verbs/results.ts` `humanResult` and `src/commands/target.ts` `resultText`, then Go `HumanResult` and `commands.ResultText` (now taking `json.RawMessage`). Make Go return what TypeScript returns for JSON `null`, and check the other non-object inputs the script sends.

Report: one line per test, `fixed: <test>: <cause>`, then the usual block.

## R6 Status report parity reads late, and the repair pair's paths

1. `internal/daemon/server/status-report_parity_test.go:108` `TestStatusReportParity`: for the first call `writeAgentState(["worker-a",{"state":"waiting","blockedMessage":"lock"},100])` Go's recorded `read` shows `finishedAt 130, lastText "finished", state "done", task "launch task", updatedAt 130`, which is the row after the later calls `openLaunchRun`, `acceptPromptReport`, `acceptStatusReport`. TypeScript records the row right after each call: `startedAt 35, state "working", task "do it", updatedAt 36`. Two things to check and fix: the Go test must read the row right after each call, on a store that starts from the same seeded rows as TypeScript (`scripts/parity/daemon/server/status-report.ts`: does it use `scratchState()`, and does the Go test seed the same directory before the Go calls run?). If the TypeScript script writes into the store the Go test then reads, switch the script to `scratchState()` as `scripts/parity/daemon/server/retention.ts` does. Note `StatusPatch` fields are now `orchd.Patch[T]`: left out keeps, null resets, a value sets; decode the script's patch argument with `parity.Arg[orchd.StatusPatch]`.
2. `internal/settings/auto-repair_parity_test.go:44` `TestAutomaticSettingsRepairParity`: the only difference is the directory in an error text: Go has `<tmp>/go/settings.json`, TypeScript `<tmp>/ts/settings.json`. Replace each side's working directory with the literal `<dir>` in recorded text, the way `scripts/parity/settings/storage.ts` and its Go test already do.

Report: one line per test, then the usual block.

## R7 Loose types in orchd (TF1b)

1. `internal/daemon/server/doctor/bins.go`: line 19 `BindingProbe.Probe(ctx, any, int64)`, line 39 `BindingDefinition.Value any`, line 67 `pipesBindingProbe.Probe(..., binding any, ...)` which asserts `binding.(types.AcpRole)`: all three take or hold `types.AcpRole`. Line 44 `ServerProbe.Probe(ctx, any)`, line 48 `type SessionOpenContext any`, line 179 `CheckServerAnswers(..., session any)`: take the concrete session type the callers pass. Find implementers and callers: `grep -rn 'BindingProbe\|ServerProbe\|CheckServerAnswers\|BindingDefinition\|SessionOpenContext' internal --include=*.go`. Change them in the same pass, tests included.
2. `internal/daemon/server/handlers/role-cover.go:12` `CoversAgent`: the agent id parameter becomes `types.AgentId` if that type exists; change every caller. More than 15 call sites: report `LARGE: <count>` and leave it.
3. The lines in `go-port/audit/TY3-types.md`: `internal/backends/registry/registry.go:138`, `internal/adapters/registry.go:70` and `:79`, `internal/presence/store.go:82`, `internal/shared/transcript.go:75`, `internal/util/util.go:247`. Apply the fix the sheet names for each, callers included.
4. `internal/daemon/server/session-registry.go:48` and `:55` assert the result of `PlaceProcess` after switching on `Kind()`. If the place can be a small sum with typed accessors so the assertion goes away with 10 or fewer call sites changed, do it; else report `TYPE:` and leave it.

Do not edit: `internal/daemon/client/socket.go`, `internal/protocol/wire/*`, `internal/agent/tools.go`, `internal/agent/daemon-client.go`, anything under `internal/commands/`.

Report: one line per item `fixed:`, `pending:` or `LARGE:`, then the usual block.

## R8 One typed socket line (WL1)

A line of the daemon socket protocol decodes to `any` in Go. Make it a sum type.

Find the code: `grep -rn 'func DecodeLine\|func ParseRpcLine\|func decodeScan\|func ReadRpcLines\|line any' internal --include=*.go`, and the TypeScript line types with `grep -rln 'decodeLine\|parseRpcLine' ../orch/src`. List the variants TypeScript has: request, response, stream event, and any other.

1. In a hand-written file in `internal/protocol/wire`, declare `type Line interface{ isLine() }` and give each concrete line type an unexported `isLine()` method.
2. `DecodeLine`, `ParseRpcLine`, `decodeScan`, `ReadRpcLines` and every callback that carries a line return or take `wire.Line`.
3. Every consumer switches on the concrete type, with a `default` that returns or logs an error naming the unexpected type. Consumers: `internal/daemon/client/socket.go` near lines 112, 157, 203, 272, 279, 299, 330, 351; `internal/commands/attach.go` near 273 (`onLine := func(line any)`); `internal/agent/daemon-client.go`; `internal/agent/tools.go` near 405 `decodeAs`: if it takes `any` and round-trips JSON, make its parameter `json.RawMessage`.
4. Tests in these packages follow the new types.

In `internal/commands/attach.go` change only the line callback. Do not edit `internal/commands/daemon.go` or `internal/daemon/server/**`.

Report: the variants of `wire.Line`, one line per changed function, then the usual block.

## NF1 Five exports with no Go function, and five modules with no pair

`packages/orch-go/parity-baseline.json` lists what the parity check (`packages/orch/scripts/check-parity.ts`) still tolerates. Read in that script how it decides `no Go func <Name>` and `no parity test`.

1. Five `no Go func` entries: `src/backends/herdr/wire.ts` `HerdrReply`, `src/protocol/routes.ts` `ParamsObject`, `src/store/connection.ts` `Orm`, `OrmForRead`, `StoreExists`. For each, read the TypeScript export and the Go twin file from `packages/orch-go/parity.tsv`. Then one of:
   - Go has the same thing under another name: rename the Go one to the name the check expects, and fix its callers.
   - Go lacks it and Go code needs it: port it.
   - It is a TypeScript-only thing (a type-level helper, an ORM handle Go has no use for): do what the check script offers for that case; if it offers nothing, report `NEEDS-CHECK: <name>: <why it cannot exist in Go>` and change nothing.
2. Parity pairs, each a script under `packages/orch/scripts/parity/<module path>` and a Go test beside the Go twin, shaped like `scripts/parity/daemon/client/socket.ts` with `internal/daemon/client/socket_test.go` (it uses the shared fake orchd `scripts/parity/daemon/client/fake-orchd.ts` and Go `internal/daemon/client/clienttest`): `src/control/close-attempt.ts`, `src/control/dispatch.ts`, and the three `src/daemon/client/*` modules the baseline lists. Take each module's exported functions that can run against the fake orchd or with fixed inputs; one call per branch. A function that starts a process, a plexer or a terminal is not called. A module with nothing else gets one line `SKIP: <module>: <reason>` and no file.

Scripts are typed: no cast, no `any`, no `!`. Nothing per machine or per run in a recorded value. Do not edit `parity.tsv` or `parity-baseline.json`. Do not edit `internal/daemon/client/socket.go`, `internal/protocol/wire/*`: another agent is changing them; report what you need there.

Report: one line per export and per module, then the usual block.

## R9 The TY3 lines

`go-port/audit/TY3-types.md` lists loose types in Go. Fix each line the sheet lists, in the file it names, the way its last column says: `internal/backends/registry/registry.go:138`, `internal/adapters/registry.go:70` and `:79`, `internal/presence/store.go:82`, `internal/shared/transcript.go:75`, `internal/util/util.go:247`, and any other line on the sheet. Change every caller in the same pass, tests included: find them with grep on the function name. A fix that changes more than 15 call sites: report `LARGE: <file:line> <count>` and leave it. Do not edit anything under `internal/commands/` or `internal/daemon/client/`: other agents are changing them; report a caller there as `pending:`.

Report: one line per sheet line, `fixed:`, `pending:` or `LARGE:`, then the usual block.

## SS1 Pairs for the settings shell

Eleven modules under `packages/orch/src/settings/shell/` have no parity pair: `ask.ts`, `compaction.ts`, `edit.ts`, `index.ts`, `lineup.ts`, `models.ts`, `prompt.ts`, `repair-screen.ts`, `save.ts`, `signer.ts`, `sinks.ts`. Their exports drive interactive prompts. The Go twins are under `packages/orch-go/internal/settings/shell/` (see `packages/orch-go/parity.tsv`).

1. Read `ask.ts` and its Go twin: how does an editor ask a question, and can a test or script give the answers? Look for an injected asker, a session object, or a module-level seam, on both sides, and at how `packages/orch/test/` tests these modules today (`grep -rln 'settings/shell' packages/orch/test`).
2. If both sides can take scripted answers: write for each module one script under `packages/orch/scripts/parity/settings/shell/<name>.ts` that runs the module's exported function over fixed in-memory settings with a fixed list of answers and records the settings after and the lines shown, and a Go test beside the twin that does the same and compares. Shape them like `scripts/parity/settings/write.ts` and `internal/settings/write_parity_test.go`. One scenario per branch a human can reach in two or three answers.
3. If one side cannot take scripted answers: change nothing. Report the smallest seam that would allow it: `SEAM: <file:line> <what to inject>` for each side.
4. `save.ts` (`commitAndFlush`, `commitPick`) acts on a session over in-memory layers: write its pair whatever the answer to 1 is.

Scripts are typed: no cast, no `any`, no `!`. Nothing per machine or per run in a recorded value. Do not edit `parity.tsv` or `parity-baseline.json`.

Report: `pair:`, `SKIP:` or `SEAM:` per module, then the usual block.

## LK1 Is the settings type stated twice in Go

A lookup. Change nothing but the report. Go has a hand-written `types.OrchSettings` with named section structs in `packages/orch-go/internal/types/settings.go` (lines 149-523), and generated settings types: `orchd.TunedSettings` in `internal/orchd/orchd.gen.go` and `internal/types/settings-file.gen.go`. The TypeScript truth is `packages/orch/src/settings/schema.ts` and `src/types/settings.ts`.

Answer:
1. For each section of `types.OrchSettings` (`OrchSettingsFleet`, `OrchSettingsTimeouts`, and the rest), a table row: section, number of fields, whether the generated `TunedSettings` has the same fields with the same JSON keys and Go types, and each difference (a field missing on one side, `int64` against `float64`, a named type against a string, pointer against value).
2. Go field names: the hand type writes `RequestTimeoutMS`, the generator writes `RequestTimeoutMs`. List every naming rule that differs, with one example each.
3. `types.GlobalSettings` and `types.ProjectSettings`: how each relates to `OrchSettings` (which sections each has), and whether TypeScript derives them from one schema (`src/settings/schema.ts`: quote the lines).
4. How many Go files use `types.OrchSettings`, `types.GlobalSettings` and the section struct names: `grep -rlE 'types\.(OrchSettings|GlobalSettings|ProjectSettings)' packages/orch-go/internal | wc -l`, and the count of field accesses through them if you can estimate it.
5. What the generator (`packages/orch-go/internal/apigen/`, find the file that writes `settings-file.gen.go`) would have to emit so the hand types can be deleted: named section structs or anonymous ones, which names.

Write `go-port/audit/LK1-settings-types.md`. Report: `done: go-port/audit/LK1-settings-types.md`.

## LK2 Every verb and flag, TypeScript against Go

A lookup. Change nothing but the report. The CLI's verbs are registered in `packages/orch/src/commands/registry.ts`; the Go twin is in `packages/orch-go/internal/commands/` (find it in `packages/orch-go/parity.tsv`).

Answer as a table, one row per verb in the TypeScript registry: verb, aliases, each flag with its type and default, the help line; then the same from Go; then `same` or the exact difference. Then list any verb Go registers that TypeScript does not. Then, for five verbs of your choice that take flags, open both implementations and check the flag parsing code agrees with the registry on both sides.

Write `go-port/audit/LK2-verbs.md`, differences first. Report: `done: go-port/audit/LK2-verbs.md`.

## LK3 Stubs and unfinished code in Go

A lookup. Change nothing but the report. In `packages/orch-go` (not `*.gen.go`, not `*_test.go`):

1. `grep -rnE 'not implemented|unimplemented|TODO|FIXME|XXX|not yet|not ported|unsupported on' internal cmd tools --include=*.go`: for each hit, file:line, the text, and whether the TypeScript twin (from `parity.tsv`) implements the thing.
2. `grep -rnE 'panic\(' internal cmd --include=*.go | grep -v _test`: for each, is it a real invariant or a stub.
3. Functions whose body only returns a zero value or nil with a comment that it does nothing: `grep -rnE '^\s*return nil // |// no-op|// noop|does nothing' internal --include=*.go`.
4. Every `runtime.GOOS` branch: file:line and which systems it handles; flag one that handles only Linux where TypeScript handles Windows or macOS too.
5. Every TypeScript file under `packages/orch/src` and `packages/orch/extensions` that has no row in `packages/orch-go/parity.tsv` at all.

Write `go-port/audit/LK3-stubs.md`, the findings that mean missing behavior first. Report: `done: go-port/audit/LK3-stubs.md`.

## HN1 herdr's notifier is registered in Go

`packages/orch-go/internal/backends/herdr/index.go:633` says: "Registering its notifier with the sink registry is not ported yet." TypeScript `packages/orch/src/backends/herdr/index.ts` creates the notifier and calls `registerNotifier(herdrBackend.notifier)` at module scope.

Read the TypeScript: what the notifier is, what `registerNotifier` does (`packages/orch/src/notify/`), and where other notifiers register. Read Go: the sink registry in `internal/notify/sinks/` (how `sinkNotifier` and the other notifiers register) and the herdr backend's construction path (`RegisterDefaultBackends` in `internal/backends/registry/`). Port the registration: the Go herdr notifier is built and registered where the Go registry registers its other notifiers, with the same availability, dormancy and delivery behavior as TypeScript. Go has no module scope: register from the function that builds the default backends or the default sinks, whichever already owns the registry, and do not add an `init()`. Delete the comment at line 633. Add one Go test beside the registry that the herdr notifier is listed after the defaults are registered.

Report: `done: <files>` or `blocked: <exact reason>`, then the usual block.

## ST1 The settings value types are generated, not written by hand

Go states the settings twice: `packages/orch-go/internal/types/settings.go` lines 149-523 hand-write `OrchSettings`, its section structs (`OrchSettingsFleet`, `OrchSettingsTimeouts`, ...), `GlobalSettings` and `GlobalSettingsFleet`; and `internal/apigen/settings-types.go` generates `SettingsFile` with nested `SettingsFile<Name>` structs into `internal/types/settings-file.gen.go` from the same schema. Read `go-port/audit/LK1-settings-types.md` first: it compares them section by section.

End state: the generator also writes the value family, and the hand family is deleted.

1. In `internal/apigen/settings-types.go`, add a second emission from the same schema walk: the settings as orch reads them, every default filled. Read how TypeScript derives `OrchSettings` and `GlobalSettings` from the schema (`packages/orch/src/settings/schema.ts`, `packages/orch/src/types/settings.ts`) and follow the same derivation: a key with a default is a plain value, not a pointer; a key that may be absent after defaults stays a pointer or `omitempty` exactly as the hand type has it today. Output file: `internal/types/settings.gen.go`, written by the same generator entry that writes `settings-file.gen.go` (find where `cmd/apigen` lists its output files and its `-check` list, and add the new file to both).
2. Type and field names: the generated names are exactly the hand names in use today, so no caller changes: `OrchSettings`, `OrchSettings<Section>`, `GlobalSettings`, `GlobalSettingsFleet`, field `RequestTimeoutMS` for key `request_timeout_ms`. Derive them by rule from the schema key (snake case to Pascal case, with the same treatment of `ms`, `id`, `url` and other initialisms the hand names use: read the hand file and write the rule that reproduces every name). List every hand field name the rule cannot reproduce as `NAME: <section>.<key> hand <X> rule <Y>`; for those, keep the rule's name and report them: the lead renames the callers.
3. Field types: same as the hand type for each field (`int64`, `float64`, `string`, `[]string`, `map[string]string`, the named types such as `orchd.OrchRuntime`, `[]NotifyEntry`, `NotificationSettings`). Where the schema gives no way to know the hand type (a named Go type for a string enum, a hand struct for an object), read how `settings-file.gen.go` already resolves that same key and reuse it; where the two differ, report `TYPE: <section>.<key> hand <X> schema <Y>` and emit the hand type.
4. Delete from `internal/types/settings.go` every type the generator now writes. Keep hand-written anything the schema does not describe (`ProjectSettings` wrapper, methods on the types): methods on a generated type stay in the hand file.
5. The generator's own tests (`internal/apigen/*_test.go`): add one that the value family for a two-section fixture schema has a plain field for a defaulted key and the expected names.

Do not run the generator, a build or a test: write the generator change and the deletion, and report. The lead runs `bun run protocol` and compiles. Do not edit any file outside `internal/apigen/`, `internal/types/settings.go` and `cmd/apigen/`.

Report: the naming rule in two sentences, every `NAME:` and `TYPE:` line, then the usual block with `NEEDS: bun run protocol`.

## CP2 Pairs for CLI commands against the per-method fake orchd

`packages/orch/scripts/parity/daemon/client/fake-orchd.ts` now answers per method, and the pairs `scripts/parity/commands/clean.ts`, `queue.ts` and `spawn/up.ts` with their Go tests show the shape. Write the same kind of pair for each module in your list: a script that runs the module's exported command function, or its exported helpers, against the fake with fixed answers and records what it sent and what it printed, and a Go test beside the Go twin (from `packages/orch-go/parity.tsv`) that does the same against `internal/daemon/client/clienttest`. One scenario per branch the fake can drive: an answer with rows, an empty answer, a refusal.

A function that prompts a human, starts a process or a terminal, or installs something is not called; a module with nothing else gets `SKIP: <module>: <reason>` and no file. Scripts are typed: no cast, no `any`, no `!`. Nothing per machine or per run in a recorded value: replace the temp directory with `<dir>` as the existing pairs do. Go requests are built with the generated calls `wire.<Method>Call(...)`; read `go-port/audit/DP1-typed-calls.md` for their shape. Do not edit `parity.tsv` or `parity-baseline.json`. Run no test and no build.

Report: `pair: <script> <Go test> <N calls>` or `SKIP:` per module, then the usual block.

## RV1 Review the typed-call conversion against TypeScript

A lookup. Change nothing but the report. Every CLI request in Go was converted today from `map[string]any` params to generated typed params (`wire.<Method>Call(wire.<Method>Params{...})`, see `go-port/audit/DP1-typed-calls.md`). The agents compiled nothing and compared nothing. Check each converted site in your files against the TypeScript twin (the `ts` column of `packages/orch-go/parity.tsv` for the Go file).

For each call site (`grep -nE 'wire\.[A-Za-z]+Call\(' <file>`): the method, the params keys TypeScript sends (read the TypeScript call), the fields Go sets, and one of:
- `same`
- `MISSING <key>`: TypeScript sends a key Go leaves unset (a zero value that the JSON tag omits counts as unset; a zero value that is sent as `""`, `0`, `false` or `null` where TypeScript omits the key is `EXTRA-ZERO <key>`)
- `WRONG <key>`: a different value or type
- `CALLER`: a read (`ReadRpc`, `AskDaemon`, `client.RpcCall`) where TypeScript sends `caller` and Go does not set `Caller`, or the reverse
- `ENTRY`: Go uses a read entry point where TypeScript uses a write one, or the reverse
- `RESULT`: Go reads a field of the result differently from TypeScript

Use `git diff HEAD -- <file>` to see what the old map sent. Write the report as a table, problems first, one line per site with file:line. Report: `done: <report path>`.

## SV1 Pairs for orchd modules that drive a backend, through the fakes the tests already have

These `packages/orch/src/daemon/server/` modules have no parity pair because their exports drive a plexer, a process or a terminal: `handlers/machine.ts`, `handlers/relaunch.ts`, `handlers/restart-form.ts`, `tabs.ts`, `terminal-relaunch.ts`, `pane-painter.ts`, `result-delivery.ts`, `session-registry.ts`, `held-ending.ts`, `notifier-probe.ts`. `packages/orch-go/parity-baseline.json` has the full list of what is still tolerated under `src/daemon/server`.

1. For each module, find the TypeScript test that exercises it: `grep -rln '<module file name without .ts>' packages/orch/test | head`. Read how the test fakes the backend or the process: a fake backend from `packages/orch/test/helpers/`, an injected executor, a registered test adapter. Never open or run a test named `backend-tmux`, `backend-herdr` or `held-lifecycle`: read their helpers only.
2. Find the Go twin of that fake: `grep -rln 'fake\|Fake' packages/orch-go/internal/daemon/server/servertest packages/orch-go/internal/backends --include=*.go | head`, and how Go tests of the twin module fake the same thing.
3. Where both sides have a fake that records what was asked of the backend: write the pair. The script (under `packages/orch/scripts/parity/daemon/server/<module path>`) seeds state with `seededState()` or `scratchState()` from `scripts/parity/daemon/server/parity-state.ts`, registers the fake, calls the module's exported function, and records the result and the list of calls the fake received. The Go test does the same with `servertest.IdleState` and the Go fake, and compares. Shape: `scripts/parity/daemon/server/held.ts` and its Go test. A script may import a fake from `packages/orch/test/helpers/` only if that file imports nothing from `bun:test`; otherwise write a small fake in the script.
4. Where one side has no such fake: change nothing, report `SEAM: <module>: <what each side would need>`.

Scripts are typed: no cast, no `any`, no `!`. Nothing per machine or per run in a recorded value. Do not edit `parity.tsv` or `parity-baseline.json`. Run no test and no build.

Report: `pair:`, `SKIP:` or `SEAM:` per module, then the usual block.

## PH1 One harness for the command parity scripts

The scripts under `packages/orch/scripts/parity/commands/` that run a command against the fake orchd each repeat the same steps: make a temp dir, build `testServices`, start `serveAnswers`, replace `process.stdout.write` to collect the output, run the command, catch its error, restore stdout, read `fake.sent()`, close the fake, remove the dir. Read `whoami.ts`, `fleet.ts`, `space.ts`, `lease.ts`, `update.ts`, `grant.ts`, `clean.ts`, `queue.ts` and `lifecycle/index.ts` there.

1. Write `packages/orch/scripts/parity/commands/against-fake.ts` exporting one function that holds those steps. Shape: `againstFake<T>(answers: Record<string, unknown>, run: (services: Services, dir: string) => Promise<T>): Promise<{ output: string; error: string | null; sent: string[]; value: T | null }>`. It makes and removes its own temp dir, and always restores stdout and closes the fake in a `finally`. Adjust the shape if a script needs something it lacks, but keep it one function with one result type.
2. Make each of the nine scripts call it. What each script records with `printCalls` stays exactly the same value, key for key, as it records today: the Go tests compare against it and must keep passing unchanged. Do not edit any Go file.
3. No cast, no `any`, no `!`, no `as`. A script still ends with `printCalls`.

Run nothing. Report: one line per script `uses againstFake` or `left: <reason>`, then the usual block.

## TD1 Settle each open line of go-port/todo.md against the code

A lookup. Change nothing but your report. `go-port/todo.md` lists what was left of the Go port. Many of its `- [ ]` lines were done since and never ticked. For each `- [ ]` line in your line range, read the code it names today and decide.

Per line, one row: the todo.md line number, a verdict, the evidence.
- `DONE`: the code today does what the line asks. Evidence is a file:line you read, or a check's own statement (for example `packages/orch/timers-allowed.json`, `packages/orch-go/parity-baseline.json`, `packages/orch-go/layers-baseline.json`, `packages/orch-go/dupes-baseline.json`, a test file that asserts it).
- `OPEN`: it is not done. Give the exact remaining change: the file, the place, the end state. One or two sentences.
- `PARTIAL`: some of it is done. Say which part is left, as for OPEN.
- `BRYAN`: only the user can do it (a build, an install, a run of the real binary, a ruling the line itself calls undecided). Say what he runs or decides.
- `GONE`: the thing the line names no longer exists, so the line has nothing to act on. Say what replaced it.

Rules: verify in the code, not from the wording of the line or of other notes. A line that names a file: open that file. A line that names a count: recount it. Read-only shell only (`grep`, `ls`, `sed -n`, `cat`, `wc`); no build, test, check or git command. Paths: TypeScript under `packages/orch/`, Go under `packages/orch-go/`.

Write the report file named in your task: a table, OPEN and PARTIAL rows first. Then the usual block. Report: `done: <report path>, <n> DONE, <n> OPEN, <n> PARTIAL, <n> BRYAN, <n> GONE`.
