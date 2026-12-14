# W22 lookups

Each section is one lookup. You edit no source file. You write one report file, the one your
section names, and nothing else. Every claim in it carries `file:line` from the file as it stands
now. Do only your section. If something does not fit, report it in one line and stop.
Report: one line. "done: <report file>" or "blocked: <exact error>".

## The flow sheet (K1 to K7)

A flow sheet describes one settings editor on both sides so that a test can drive it with a
script of keys. For every exported function of the TypeScript module, in file order, write:

```
## <function name>
TS <file:line>   Go <file:line>   (write "Go: none" when Go has no counterpart, and the same for TS)
Prompts, in the order a run meets them:
  1. TS <file:line> <the call: askChoice, askMulti, askValue, new Prompt, new TextPrompt, or a
     function of another module>; Go <file:line> <the call>. What it lists or asks. The keys it
     handles and what each does, with the line that handles it on each side.
Writes: each call that changes a settings file or sends a request, TS <file:line> and Go <file:line>.
Ends: what it returns and what it sets on the session (status text word for word, quit, queued).
Differences: one line for each place the two sides do a different thing: a prompt one side lacks,
  another order, another key, another status text, another write. Both `file:line`. "none" if none.
Terminal reach: every line that names process.stdin or process.stdout (TS), or os.Stdin,
  os.Stdout or Console (Go).
```

TypeScript modules are under `packages/orch/src/settings/shell/`, Go files under
`packages/orch-go/internal/settings/shell/`. Read `ask.ts` and `ask.go` first: they hold the
prompts every editor calls.

## K1 compaction
Flow sheet for `compaction.ts` and `compaction.go`. Report file: `go-port/audit/K1-compaction.md`.

## K2 edit
Flow sheet for `edit.ts` and `edit.go`. Report file: `go-port/audit/K2-edit.md`.

## K3 index and repair-screen
Flow sheet for `index.ts` with `index.go`, and `repair-screen.ts` with `repair-screen.go`.
Report file: `go-port/audit/K3-index-repair.md`.

## K4 lineup and models
Flow sheet for `lineup.ts` with `lineup.go`, and `models.ts` with `models.go`. Follow the calls
into `packages/orch/src/setup/composition.ts` (`resolveCouncilModels`, `resolveHarnessModels`),
`packages/orch/src/setup/wizard.ts` and `packages/orch/src/setup/io.ts`, and on the Go side into
`packages/orch-go/internal/setup/composition/`: name each picker each side calls and where the
question is asked. Report file: `go-port/audit/K4-lineup-models.md`.

## K5 prompt
Flow sheet for `prompt.ts` and `prompt.go`. Report file: `go-port/audit/K5-prompt.md`.

## K6 signer
Flow sheet for `signer.ts` and `signer.go`. Follow each call that starts garm or reads a line
from the terminal to where the process starts. Report file: `go-port/audit/K6-signer.md`.

## K7 sinks
Flow sheet for `sinks.ts` and `sinks.go`. Report file: `go-port/audit/K7-sinks.md`.

## K8 garm adapters
Question: how does each side start garm, and what can a test replace?
Read `packages/orch/src/grants/garm/index.ts`, `packages/orch/src/grants/garm/terminal.ts`, every
Go file under `packages/orch-go/internal/grants/garm/`, and each side's tests of them.
Answer shape, in `go-port/audit/K8-garm.md`:
- every exported function of the two TypeScript modules as `name TS file:line, Go file:line`;
- every line on each side that starts a process (`spawnSync`, `spawn`, `exec.Command`, any other),
  with the arguments it passes and what it reads back;
- on the Go side: how a test replaces that start today (a parameter, a field, a package variable),
  with `file:line` of the seam and of one test that uses it;
- on the TypeScript side: every caller of each function that starts garm, as `file:line`.

## K9 JSON round trips
Question: which of the round trips of todo line 235 still exist?
Read line 235 of `go-port/todo.md`. For each site it names, open the Go file and find the code
that marshals a value to JSON and unmarshals it into another type (or the reverse).
Answer shape, in `go-port/audit/K9-roundtrips.md`, one entry per site:
`<file:line now>: from <type A, where declared file:line> to <type B, where declared file:line>:
<still there | gone>`, then one line saying what differs between A and B field by field (names,
json tags, types), or "same fields" when nothing differs.

## K10 client code that acts on the machine
Question: what is left in the two layer baselines, and what does each line reach?
Read `packages/orch/layers-baseline.json`, `packages/orch/scripts/check-layers.ts`,
`docs/rules/layers.md`, and the Go checker `packages/orch-go/tools/layers/` with its baseline file.
Answer shape, in `go-port/audit/K10-layers.md`:
- each baseline line on each side, word for word;
- for each: the import chain from the client module to the server module it reaches, every hop as
  `file:line` of the import;
- for each: the function at the end of the chain that the client code calls, its signature, and
  every caller of it in client code and in server code, as `file:line`;
- todo line 226 names `internal/commands/lock.go:98`, `internal/daemon/client/process.go:303-326`
  and `internal/daemon/client/reach.go:213`: for each, what the code does there now and the
  TypeScript lines that do the same.
