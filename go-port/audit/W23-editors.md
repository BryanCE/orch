# W23 parity cases for the settings editors

Each section writes two files for one settings editor: a TypeScript case script and the Go test
that runs the same cases. The lead runs them. You run nothing.

## How a case is driven

Both sides can now run an editor with a script of keys.

- TypeScript: `packages/orch/scripts/parity/settings/shell/driven.ts`. `layersOver(text, more?)`
  builds layers over one in-memory global settings file. `driven(layers, focus, keys, run)` opens a
  session on a scripted terminal, focuses the row `focus` names, runs `run(session)` while `keys` are
  typed, and returns `{ returned, error, settings, focused, filter, searching, status, quit, keysLeft }`.
- Go: `packages/orch-go/internal/settings/shell/driven_test.go`. `layersOver(text)` and
  `driven(t, layers, focus, keys, run)` return the same value as a map.
- A key is a name (`up`, `down`, `left`, `right`, `return`, `escape`, `space`, `backspace`, `tab`,
  `ctrl+c`, `ctrl+d`, `ctrl+u`) or one character.
- Read the finished pair first and copy its shape: `packages/orch/scripts/parity/settings/shell/edit.ts`
  and `packages/orch-go/internal/settings/shell/edit_parity_test.go`.

Rules for every section:
- Every editor is reached through the public entry: `editFocused(session, offers)` in TypeScript and
  `EditFocused(ctx, session, offers)` in Go, with `focus` on a row of the editor's kind. Do not export
  anything to reach an editor another way.
- A script must leave every prompt it opens: its last key answers or cancels the last prompt. With
  no key left the TypeScript prompt waits for ever and the Go prompt cancels, so the sides differ.
- Each case's arguments are JSON values only: the settings text when it varies, the focus, the keys.
- The Go test reads every argument with `parity.Arg`, builds the same layers, and ends in
  `parity.Same(t, call, <the driven map>)`. A value the TypeScript result adds beside `driven`'s
  fields (a list of recorded calls) is added to the Go map under the same key.
- Cover, for your editor, every prompt on its flow sheet: answered, cancelled with `escape`, and each
  key the sheet lists for it. At least eight cases, at most twenty.
- No `as`, no `any`, no `@ts-ignore`. Lines of the script start `#!/usr/bin/env bun`, then a `/** */`
  comment saying what the cases record, as `edit.ts` does.
- If the two sides cannot give the same result for a case because the code differs, keep the case
  and say so in your report with both `file:line`. Do not change source files.

Do only your section. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>", or "blocked: <exact error>". Add `DIFF: <file:line> vs
<file:line>: <what differs>` lines for differences you found while reading.

## E1 edit: the plain kinds
Flow sheet: `go-port/audit/K2-edit.md`.
Edit `packages/orch/scripts/parity/settings/shell/edit.ts`: keep the eight cases, add cases through
the existing `browse` and `edit` helpers:
- `browse`: `ctrl+d` on a row (reset), `a` on a row (agent-writable toggle), `/` then `up` and `down`
  while searching then `return`, `escape` with a filter set (clears it) then `escape` (quits).
- `edit`: a `choice` row answered and cancelled; a `multi` row with a toggle and `return`, and
  cancelled; a `number` row typed valid, typed invalid then corrected, and cancelled; a `text` row;
  a `list` row. Find one row of each kind in `packages/orch/src/settings/registry.ts`.
The Go test `packages/orch-go/internal/settings/shell/edit_parity_test.go` needs no change unless a
case needs another settings text: then pass the text as an argument on both sides.

## E2 compaction
Flow sheet: `go-port/audit/K1-compaction.md`. The row is `workers.compact_at_tokens`.
Write `packages/orch/scripts/parity/settings/shell/compaction.ts` and
`packages/orch-go/internal/settings/shell/compaction_parity_test.go`. `offers` answers with the
harness offers the editor reads: a fixed list built in the script, and the same list built in the
Go test. Cover a settings text with recorded per-model values and one without.

## E3 prompt
Flow sheet: `go-port/audit/K5-prompt.md`. The row's key is `APPEND_SYSTEM_KEY`
(`packages/orch/src/settings/append-system.ts`).
Write `packages/orch/scripts/parity/settings/shell/prompt.ts` and
`packages/orch-go/internal/settings/shell/prompt_parity_test.go`. `layers.prompts` is a fake that
records every change it is given and answers with a fixed list of entries; the recorded changes go
in the result under `changes`. In Go set `layers.Prompts` to the same fake. A `set` change carries
`base`, the process's working directory: record it as `"<cwd>"` on both sides.

## E4 signer
Flow sheet: `go-port/audit/K6-signer.md`. The row's key is `GRANT_SIGNER_KEY`
(`packages/orch/src/settings/shell/signer-row.ts`).
Write `packages/orch/scripts/parity/settings/shell/signer.ts` and
`packages/orch-go/internal/settings/shell/signer_parity_test.go`. `layers.signer` is a fake row:
`shown` from the case's arguments, and `set` records the choice it is given and answers with a
fixed text, or fails with a fixed message when the case says so; the recorded choices go in the
result under `set`. Cover: no signer row (`null`), the shown choice picked again, a new choice set,
a set that fails, and a cancel. After a set the editor waits for `return`: the script ends with it.
Nothing in either file starts garm or any process.

## E5 sinks
Flow sheet: `go-port/audit/K7-sinks.md`. Find the rows of kind `sinks` in
`packages/orch/src/settings/registry.ts:35`.
Write `packages/orch/scripts/parity/settings/shell/sinks.ts` and
`packages/orch-go/internal/settings/shell/sinks_parity_test.go`. Cover: toggle and save, `e` to edit
a sink's value (typed, and cancelled), `w` to edit when it fires, moving past both ends of the
list, and cancel.

## G1 garm: a runner both adapters accept, and their cases
Lookup: `go-port/audit/K8-garm.md`. Go already takes its runner as a parameter (`run.Runner`,
`GarmOf` at `packages/orch-go/internal/grants/garm/index.go:58`, the terminal runner at
`packages/orch-go/internal/grants/garm/terminal/terminal.go:20`). TypeScript starts garm with
`spawnSync` in place. Make TypeScript accept the run the same way, then write the cases.

Edit `packages/orch/src/grants/garm/binary.ts`: add the port, types only, no import of
`node:child_process`:
```ts
/** One start of garm: the program, its arguments, what goes on its stdin, and its environment. */
export interface GarmCommand {
  readonly binary: string;
  readonly args: readonly string[];
  readonly input: string;
  readonly env: NodeJS.ProcessEnv;
}

/** How one run of garm ended: it never started, or it exited with what it printed. */
export type GarmExit =
  | { readonly kind: "unstarted"; readonly message: string }
  | { readonly kind: "exited"; readonly status: number | null; readonly stdout: string; readonly stderr: string };

/** Starts garm and waits for it. */
export type GarmRunner = (command: GarmCommand) => GarmExit;
```
Edit `packages/orch/src/grants/garm/index.ts`:
- `call` takes the runner as its first parameter and builds the `GarmCommand` (`args: ["call"]`,
  `input: JSON.stringify(body)`, `env: garmEnv(orchDir)`); it reads a `GarmExit` where it read
  `run.error`, `run.status`, `run.stdout`, `run.stderr`, with the same two error messages.
- Add, not exported, `function startCall(timeoutMs: number): GarmRunner` that returns the runner
  doing today's `spawnSync(binary, args, { input, encoding: "utf8", env, timeout: timeoutMs })` and
  mapping `run.error` to `{ kind: "unstarted", message: run.error.message }`.
- `garmOf(orchDir, settings, run: GarmRunner = startCall(settings.call_timeout_ms))`: every `call`
  inside passes `run`.
Edit `packages/orch/src/grants/garm/terminal.ts`:
- Add, not exported, `const startOnTerminal: GarmRunner` doing today's `spawnSync` with
  `stdio: ["pipe", "pipe", "inherit"]`; `stderr` of its `GarmExit` is `""`.
- `runGuard(orchDir, verb, signer, input = "", run: GarmRunner = startOnTerminal)` builds the
  `GarmCommand` and reads the `GarmExit`, with the same three error messages.
No caller changes: `packages/orch/src/grants/registry.ts:18` and
`packages/orch/src/commands/signer.ts:25,35,55` keep their calls.

Write `packages/orch/scripts/parity/grants/garm/index.ts` and
`packages/orch-go/internal/grants/garm/index_parity_test.go`: a fake runner that records each
command (`args` and the parsed `input`, never `env` or `binary`) and answers from a fixed table
keyed by the request's kind. Cover every method of the `Garm` value `garmOf` returns: answered,
refused (`{ "refused": { code, message } }`), a nonzero exit, garm not starting, and an answer of
the wrong shape. The result of each case is the method's result or its error text, and the
commands recorded. Read `packages/orch-go/internal/grants/garm/index_test.go:38` (`guardFor`) for
how Go injects its runner.
Write `packages/orch/scripts/parity/grants/garm/terminal.ts` and
`packages/orch-go/internal/grants/garm/terminal/terminal_parity_test.go`: `runGuard` for each verb
with a fake runner: printed output trimmed, exit 3 (not signed), another nonzero exit, garm not
starting. Record `args` and `input`.
Neither script nor test starts a process, reads `ORCH_GARM_BINARY`, or touches a file.

## R1 three JSON round trips replaced by the generated accessors
Each site marshals a generated union to JSON and reads it back into a hand-written struct or map.
The generated union already has a typed accessor or constructor. Go only, three files.

Edit `packages/orch-go/internal/commands/logs.go`, the block that starts
`encoded, err := json.Marshal(answer.Reading)` (about L100-108): replace the marshal, the local
`reading` struct and the unmarshal by
```go
	reading, err := answer.Reading.AsLog()
	if err != nil {
		return nil, nil, err
	}
	return answer.Host, reading.Records, nil
```
(`AsLog` is in `packages/orch-go/internal/orchd/unions.gen.go:186`.) Delete the `encoding/json`
import if nothing else in the file uses it.

Edit `packages/orch-go/internal/hosts/link/link.go`: delete `chunkKind` (L732-744). Its one caller,
L705 `if chunkKind(chunk) == "end" {`, becomes
```go
	if kind, err := chunk.Kind(); err == nil && kind == orchd.ScreenChunkKindEnd {
```
Check the constant's exact name in `packages/orch-go/internal/orchd/unions.gen.go` near L1690 and
use it. Delete the `encoding/json` import if nothing else in the file uses it.

Edit `packages/orch-go/internal/daemon/server/handlers/lifecycle.go`, the block that starts
`event, err := json.Marshal(map[string]any{` with `"type": "closed"` (about L449-466): build the
event with the generated constructor instead: `orchd.NewNotifyEventClosed(orchd.NotifyEventClosed{...})`
(`packages/orch-go/internal/orchd/unions.gen.go:990`, the struct at
`packages/orch-go/internal/orchd/orchd.gen.go:8062`). Fill each field of the struct from the value
the map gave the same key: `key`, `host`, `space`, `agent`, `name`, `tab` nil, `model` nil,
`oldState`, `newState` closed, `ts`. Use the generated constants for the state values where the
field's type is an enum. Keep the `server.PublishFromOrchd(state, notification)` call and the
error returns. If a map key has no field in the struct, or a field's type cannot hold the value,
stop and report that one line.
Verify: the three files.
