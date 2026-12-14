# W11: more open lines of todo.md, as exact tasks

Read `go-port/audit/AGENT-RULES.md` first. Run no build, test, vet or git command: the lead compiles and tests. TypeScript under `packages/orch/src` is the truth for behavior. No `any`, no unchecked type assertion, no reflection in Go; no `as`, no `any`, no `!` in TypeScript. Do only your section. If something does not fit, report it in one line and stop.

Report: one line, `done: <files>`, `pending: <files>` or `blocked: <exact reason>`, then the usual block.

## L1 The Go port type-checks for Windows

`GOOS=windows go vet ./...` fails in two places.

1. `packages/orch-go/internal/policy/memory.go:26` calls `freeMemoryMb`, which only a unix file declares (`grep -rn 'func freeMemoryMb' packages/orch-go/internal`). TypeScript reads `os.freemem()` (`grep -rn 'freemem' packages/orch/src`). Add `packages/orch-go/internal/policy/memory_windows.go` with `//go:build windows` and the same signature as the unix function, reading physical memory available through `GlobalMemoryStatusEx` in `kernel32.dll` with `syscall.NewLazyDLL` and a `MEMORYSTATUSEX` struct (`dwLength` set to the struct size, `ullAvailPhys` is the answer in bytes), converted to the unit the unix function returns. Read the unix function first and match its return type and its error behavior exactly. Check the unix file has a build tag that excludes Windows; add `//go:build !windows` when it has none.
2. `packages/orch-go/internal/pty/node-pty_windows.go`: `*windowsPtyProcess` does not implement `types.PtyProcess` because it has no `Pid() int64` (`packages/orch-go/internal/types/pty.go:25`). Read the struct and how the process is started in that file: add `Pid()` returning the child process id the start already holds (the `ProcessInformation.ProcessId` from `CreateProcess`, or the `os.Process.Pid`); store it on the struct at start when it is not stored today.

Then read `packages/orch-go/internal/tui/terminal_windows.go`: `SetRawMode`, `TerminalSize` and `OnResize` return `ErrWindowsTerminal`. Implement `TerminalSize` with `GetConsoleScreenBufferInfo` from `kernel32.dll` (columns `Window.Right - Window.Left + 1`, rows `Window.Bottom - Window.Top + 1`) and `SetRawMode` with `GetConsoleMode` / `SetConsoleMode` (clear `ENABLE_ECHO_INPUT`, `ENABLE_LINE_INPUT`, `ENABLE_PROCESSED_INPUT`; set `ENABLE_VIRTUAL_TERMINAL_INPUT`; the returned func restores the saved mode once). `OnResize` stays unimplemented: say so in its comment in one sentence with the reason (Windows sends no resize signal; a reader would poll, and orch polls nothing).

You cannot compile for Windows: re-read each syscall struct layout against the Microsoft documentation names above before you finish.

## L2 The loop watchdog goes, with its settings

orch is event-driven: nothing needs a timer that watches the event loop. Remove the loop watchdog on both sides.

- TypeScript: delete `packages/orch/src/daemon/server/loop-watchdog.ts` and its test (`ls packages/orch/test | grep -i watchdog`). Remove its start and stop from `packages/orch/src/daemon/server/orchd.ts` and its field from `packages/orch/src/daemon/server/state.ts`. Remove its settings (`grep -n 'stall_ms\|stall_poll_ms' packages/orch/src -r`) from `src/settings/schema.ts`, `SETTINGS_DEFAULTS`, `src/settings/help.ts`, `src/types/settings.ts`, the settings registry, and every fixture and test that names them (`grep -rn 'stall_ms\|stall_poll_ms\|loop-watchdog\|loopWatchdog' packages/orch --include=*.ts --include=*.json -l | grep -v node_modules`). Remove its entry from `packages/orch/timers-allowed.json` (that list only shrinks) and its script under `packages/orch/scripts/parity/` if one exists.
- Go: delete `packages/orch-go/internal/daemon/server/loop-watchdog.go`, `loop-watchdog_test.go`, `loop-watchdog_parity_test.go`. Remove its start and stop from `packages/orch-go/internal/daemon/server/orchd/orchd.go` and its field from `state.go`, and the two settings from `packages/orch-go/internal/types/settings.go`, `packages/orch-go/internal/settings/help.go`, the Go settings registry and defaults, and every Go test that names them (`grep -rn 'StallMs\|StallPollMs\|stall_ms\|stall_poll_ms\|LoopWatchdog\|loopWatchdog' packages/orch-go --include=*.go -l | grep -v '\.gen\.'`). Never edit a `*.gen.go` or `*.gen.json` file: the lead regenerates.
- `packages/orch-go/parity.tsv`: delete the row of `src/daemon/server/loop-watchdog.ts`.
- If the watchdog's log event is named in the laws (`grep -rn 'watchdog\|stall' packages/orch/laws | head`), report the lines and leave the laws alone.

Report `NEEDS: bun run protocol` and every file you deleted.

## L3 A worktree clean answer says which outcome it is

`WorktreesCleaned` is an untagged union: `{ refused: string }` or `{ found, cleaned }` (`grep -rn 'WorktreesCleaned' packages/orch/src/protocol`). A reader tells them apart by which keys exist.

- Give it a tag: `{ outcome: "refused", refused: string }` and `{ outcome: "cleaned", found, cleaned }`, as a `z.discriminatedUnion("outcome", [...])`, each variant named with `.meta({ id })` (`WorktreesRefused`, `WorktreesCleanedDone`) in the style of the tagged unions beside it.
- Fix every TypeScript writer and reader: `grep -rn 'WorktreesCleaned\|WORKTREES_CLEANED\|\.refused\b' packages/orch/src packages/orch/test packages/orch/scripts --include=*.ts | grep -iv 'council\|grant'`. A reader switches on `outcome`.
- Go: fix every writer and reader of the type (`grep -rn 'WorktreesCleaned' packages/orch-go/internal --include=*.go | grep -v '\.gen\.'`) against the shape the generator will give: a union `orchd.WorktreesCleaned` with `Kind()` returning the `outcome` value, accessors `AsWorktreesRefused()` and `AsWorktreesCleanedDone()`, and constructors `orchd.NewWorktreesCleanedWorktreesRefused(...)` and `orchd.NewWorktreesCleanedWorktreesCleanedDone(...)`. Read how a neighbouring generated union is used in the same Go files and follow it; the exact generated names may differ, the lead fixes names after regenerating.
- `SigningView` in the same file already carries `kind`: make it a `z.discriminatedUnion("kind", ...)` if it is a plain `z.union` today, with no shape change.

Report `NEEDS: bun run protocol`.

## L4 The presence files on disk are in the protocol document

A port must read and write the same presence files. Their shapes are code only: `packages/orch/src/presence/schema.ts` (the schema stamp and file names), `packages/orch/src/presence/store.ts`, `packages/orch/src/presence/history.ts`.

- Read those three files and `packages/orch/src/types/presence.ts` (or where `PresenceRecord` is declared: `grep -rn 'PresenceRecord\b' packages/orch/src/types | head -3`).
- If the record and the history lines are already zod schemas: export them. In `packages/orch/scripts/protocol/export.ts` `protocolRoot()`, add `presence: z.object({ record: <record schema>, stamp: <stamp schema>, history: <history line schema> })`, giving each a `.meta({ id })` name if it has none (`PresenceRecord`, `PresenceStamp`, `PresenceHistoryLine`). Add the file names and the schema number to `x-orch-constants` as strings under a `presenceFiles` key, from the constants `src/presence/schema.ts` already declares.
- If they are TypeScript interfaces with no zod schema: declare the zod schema in `packages/orch/src/protocol/shapes/presence.ts` with the same fields, derive the TypeScript type from it with `z.infer` and make the old interface an alias of that type, then export as above.
- Add the new section to `docs/protocol-extensions.md` only if you added an `x-orch-` key.
- Do not edit generated files or anything under `packages/orch-go/`.

Report `NEEDS: bun run protocol`.

## L5 Each method's params are one named schema

`x-orch-methods` in `packages/orch/protocol/openapi.json` writes most methods' params inline, and the `<Method>Body` component restates their properties. 18 methods already point at a named component with `$ref`; 112 do not.

- Read `packages/orch/scripts/protocol/export.ts` `lineSchemas` and `packages/orch/scripts/protocol/openapi.ts` where it writes `Body` components and reads `bodyProperties`.
- Make every method's params a named component: when a method's params schema is not already a `$ref`, register it in `components.schemas` as `<MethodPascal>Request` (the same Pascal-casing the file uses for `<Method>Body`) and write `{ "$ref": ... }` in `x-orch-methods`. One function does the naming, used for every method.
- The REST request body of a method whose route takes every param in the body refers to that same `<Method>Request` component and writes no `<Method>Body`. A route that takes some params in the path or query keeps a `<Method>Body` holding the rest: that subset is a different shape.
- Update `packages/orch/test/protocol-openapi.test.ts` for the new names.
- Do not edit `openapi.json`, generated files, or anything under `packages/orch-go/`.

Report `NEEDS: bun run protocol`, and say how many `<Method>Body` components remain and why.

## M1 String constants both sides declare come from the protocol document

`go-port/audit/K2-constants.md` lists Go constants whose value TypeScript also declares. The Go generator turns `x-orch-constants` (`packages/orch/scripts/protocol/export.ts`, one line that builds the object) into Go string constants: each key of each group becomes `orchd.<Group><Key>` in `packages/orch-go/internal/orchd/constants.gen.go` (read that file for the naming: `daemonFiles.lock` gives `DaemonFilesLock`).

1. `internal/grants/refusal.go:7` `GuardRefusalCodes`: replace the hand list with the generated `orchd.GuardRefusalCodeValues` (read its type in `enums.gen.go`; convert at the use sites if the element type differs, with a plain conversion).
2. For every row of K2 marked `EXPORT` whose value is a string (env var names, settings keys, file names, event names): add it to `x-orch-constants` in a fitting group, one new group per topic: `env` for environment variable names orch itself defines (`ORCH_WORKER`, `ORCH_HELD_LOCKS`, `ORCH_READ_ONLY`, `ORCH_OUT_DIR`), `settingsKeys` for settings key paths (`agents.writable_settings`, `orchs.append_system_prompt`, `grants.signer`). The value comes from the TypeScript constant K2 names, imported into `export.ts`: no literal is typed in the exporter.
3. A constant that names another program's variable or file (a harness's or a plexer's: `CLAUDE_CODE_AUTO_COMPACT_WINDOW`, `ENABLE_CLAUDEAI_MCP_SERVERS`, `OPENCODE_PASSWORD`, `ORCA_PANE_KEY`, `orch@orch`, `hooks/register.js`, `herdr:blocked`, the codex event names) stays out: `scripts/check-bridge.ts` forbids harness and plexer names in shared code. List them in your report as `KEPT: per-adapter`.
4. Go: replace each exported constant's hand value with the generated name it will get (`orchd.EnvWorker`, `orchd.SettingsKeysWritableSettings`, and so on: derive each from the group and key you chose), keeping the Go constant's own name as an alias so callers do not change: `const WorkerEnv = orchd.EnvWorker`.
5. Numeric rows stay as they are: list them as `KEPT: numeric`.

Do not edit generated files. Report `NEEDS: bun run protocol` and the list of generated names you used, so the lead can match them after regenerating.

## N1 The host link's handshake and states are in the protocol document

A port must speak the host link. Its greeting shape is exported; the rest is code only: `packages/orch/src/hosts/link.ts` (the handshake order, the SSH command it runs, the link states `HostLinkState` near line 76) and `packages/orch/src/protocol/shapes/host.ts`.

- Read both files. Declare in `packages/orch/src/protocol/shapes/host.ts`: `HOST_LINK_STATE`, a `z.enum` of the link states with `.meta({ id: "HostLinkState", description })`, and make `src/hosts/link.ts` derive its `HostLinkState` type from it with `z.infer` (the hand union goes).
- Declare `HOST_LINK` in the same shapes file: a constant object stating what a port needs and the code already fixes: the remote command the link runs over SSH (the argv after the host, as the code builds it), and the handshake order as a list of steps, each `{ from: "dialer" | "server", sends: <the name of the line schema> }`. `src/hosts/link.ts` builds its command from `HOST_LINK` where it writes those literals today, so nothing is stated twice.
- Export: `protocolRoot()` in `packages/orch/scripts/protocol/export.ts` gains `hosts: z.object({ greeting: <the greeting schema, already there if exported elsewhere: then leave it>, linkState: HOST_LINK_STATE })`, and the document root gains `x-orch-host-link: HOST_LINK`. Add `x-orch-host-link` to `docs/protocol-extensions.md` in the form of its other sections.
- Do not edit generated files or anything under `packages/orch-go/`.

Report `NEEDS: bun run protocol`.

## N2 The monitor line has a stated grammar

`MONITOR_ENTRY.line` in `packages/orch/src/protocol/lines.ts` (near line 39) is a bare string described as "The monitor line rendered for the watcher." A port must print the same text.

- Find what renders it: `grep -rn 'monitorLine\|renderMonitor\|renderEventLine' packages/orch/src --include=*.ts | head`. Read the renderer in full.
- Write the grammar the renderer implements into `docs/monitor-lines.md`: one section per line kind (the leading word: `DONE`, `ASKING`, `ERROR`, `EXITED`, `MESSAGE`, and every other the renderer writes), each with its template in the form `DONE <name>: <text>  <old>→<new>`, the source field of each slot (which field of the notify event), the truncation rule with its length and marker, and the order optional parts appear in. State only what the code does.
- Change the schema description of `MONITOR_ENTRY.line` to one sentence that names the grammar document: "The monitor line, rendered by the grammar in docs/monitor-lines.md."
- Any length or marker the renderer uses as a bare literal becomes a named constant beside the renderer, and the document quotes the constant's value.

Report `NEEDS: bun run protocol`.

## N3 The Go validator answers as zod does

`packages/orch-go/internal/schema` validates a request against the generated schemas; zod validates the same request in TypeScript. No test compares their answers.

- Read `packages/orch-go/internal/schema/validate.go` (its exported entry points) and one finished parity pair for the form: script `packages/orch/scripts/parity/retry.ts`, test `packages/orch-go/internal/retry/retry_test.go`, and `go-port/audit/JS-RULES.md`.
- Script `packages/orch/scripts/parity/schema/validate.ts`: for 10 methods chosen to cover the schema features (a required string, an optional nullable field, an enum, a tagged union param, a nested object, an integer bound, a pattern, a `non-blank` check, an array, a strict object if any), call the method's zod params schema (`RPC_METHODS[method].params.safeParse(value)`, read `packages/orch/src/protocol/methods.ts` for the table's real name and shape) with 4 values each: one valid, one missing a required field, one with a wrong type, one breaking the feature. Record each as a call named `validate` with args `[method, value]` and result `{ ok: true }` or `{ ok: false }`. Messages are not compared: only acceptance.
- Test `packages/orch-go/internal/schema/validate_parity_test.go`: runs the script and, for each call, validates the same value for the same method with the package's exported function and compares acceptance. A disagreement is a failing case, not something to adjust: report each as `DIFFERS: <method> <value> zod=<ok> go=<ok>`.
- Add a Go-only note is not needed: add the script path to the note column of the `internal/schema` row in `packages/orch-go/parity.tsv` if that row has a note column in use; else leave the row.
