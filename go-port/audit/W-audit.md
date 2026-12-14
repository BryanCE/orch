# Audit wave: where the Go port stands

Every section is a lookup. You change no source file. You write exactly one report file, the
one your section names, under `go-port/audit/`. Paths are relative to the repo root
`/home/bryan/orch`. TypeScript orch is `packages/orch/`. The Go port is `packages/orch-go/`.

Rules for every report:
- Every claim carries a `file:line`. A claim you could not confirm in the code is left out.
- Findings only. No praise, no summary of what works, no plan, no fix.
- Order findings worst first. Give each a one-line title, the evidence, and one line on what it costs.
- Stop at 25 findings. End the report with a line `Not checked:` listing what you skipped.

Metric files already computed, read them instead of counting:
- `go-port/audit/go-packages.tsv`: every Go package with files, loc, exported symbols, how many packages import it.
- `go-port/audit/go-imports.tsv`: every orch-go package to orch-go package import edge.
- `go-port/audit/ts-go-loc.tsv`: each TypeScript file, its Go file from `parity.tsv`, lines in each, ratio. Sorted by Go excess.
- `go-port/audit/ts-go-loc-by-dir.tsv`: the same per TypeScript directory.
- `go-port/audit/ts-dirs.tsv`, `go-port/audit/ts-files.tsv`: TypeScript lines and export counts.

## T1 Every contract between processes, and where it is specified
Report: `go-port/audit/T1-contracts.md`
Question: which contracts between two orch processes are in a machine-readable spec that a
port can generate from, and which exist only as TypeScript code?
Read `packages/orch/scripts/protocol/export.ts`, `openapi.ts`, `emit.ts`, `settings-schema.ts`,
`store-schema.ts`, then the sources they import under `packages/orch/src/protocol/`.
Then find each contract that does not pass through those files. Check at least: the socket
framing and line protocol, event streams (`orch monitor`, `orch events`), the bridge and
extension channel between a harness and orchd (`packages/orch/src/agent/`,
`packages/orch/extensions/`), presence (`packages/orch/src/presence/`), ACP
(`packages/orch/src/acp/`), the host link (`packages/orch/src/hosts/`), the control
dispatcher (`packages/orch/src/control/`), the store schema and migrations, the settings file,
CLI `--json` output shapes, exit codes, help text files (`packages/orch/help/`), and garm's
protocol (`packages/orch/src/grants/garm/`).
Answer shape: one table row per contract: name, the two ends, where its shape is declared
`file:line`, in `protocol/openapi.json` or another spec file or TypeScript only, and how Go
gets it (generated, hand-copied, or reads the TypeScript file). Then the findings list: each
contract a new port would have to copy by hand.

## T2 Generated Go against hand-written Go for the same shapes
Report: `go-port/audit/T2-apigen.md`
Question: how much of the protocol does Go declare twice, once generated and once by hand?
Read `packages/orch-go/cmd/apigen/`, `packages/orch-go/internal/apigen/*.go`, the generated
files in `packages/orch-go/internal/orchd/` (read the head and grep, they are large),
`packages/orch-go/internal/protocol/wire/methods.gen.go`, and `packages/orch-go/internal/types/*.go`.
Answer shape:
1. A table of what apigen emits: output file, what it holds, which input it reads.
2. Every hand-written Go type in `internal/types/` or elsewhere that declares a shape also
   present in a generated file: hand type `file:line`, generated type `file:line`.
3. Every place Go converts between a hand type and a generated type, or goes through
   `map[string]any` or a JSON marshal and unmarshal round trip to do so: `file:line`.
4. Every way apigen depends on something that is not standard OpenAPI 3.1: a custom `x-`
   field, a naming convention, a second input file. State for each whether a stock generator
   such as oapi-codegen would handle it.
5. Hand-written constants in Go whose value also exists in TypeScript and is not generated.
   Start with `packages/orch-go/internal/types/settings.go:431`, where
   `SettingSourceGlobal` is `"install"` and TypeScript's `SettingSource` in
   `packages/orch/src/types/settings.ts:125` says `"global"`. Find the others like it.

## T3 What ties the Go port to TypeScript, and what a third port could reuse
Report: `go-port/audit/T3-parity.md`
Question: is parity checked through language-neutral cases, or by pairing Go files to
TypeScript files?
Read `packages/orch/scripts/check-parity.ts`, the header and 40 rows of
`packages/orch-go/parity.tsv`, `packages/orch-go/parity-baseline.json`,
`packages/orch-go/internal/parity/parity.go`, six scripts under
`packages/orch/scripts/parity/` from different directories, and the Go tests that call them
(grep `Parity` in `packages/orch-go/internal/**/*_test.go`).
Answer shape:
1. How one parity scenario runs end to end: who starts what, what is compared, in which format.
2. What `parity.tsv` and its hashes enforce, and what breaks when a TypeScript file is split or renamed.
3. A table: each parity mechanism, whether a port in a third language could reuse it as is,
   reuse it with an adapter, or must rewrite it.
4. Findings: each place the mechanism assumes exactly two implementations, names Go or
   TypeScript, or needs a Go file to exist per TypeScript file.

## T4 Where Go still needs JavaScript at build, install or run time
Report: `go-port/audit/T4-js-needs.md`
Question: can `orch-go` and a Go orchd be built, installed and run on a machine with no
node and no bun? If not, list every reason.
Read `packages/orch/package.json` (the `build:go`, `build:dev`, `build:cli` scripts),
`packages/orch/scripts/build-bin.ts`, `packages/orch-go/cmd/orch/`, `packages/orch-go/cmd/orchd/`,
`packages/orch-go/internal/runtime/`, `internal/runtimes/`, `internal/bridge-bundles/`,
`internal/extensions/`, `internal/buildstamp/`, `internal/setup/`, `internal/daemon/client/`
(how the CLI finds and starts orchd), and grep `packages/orch-go/internal` for `node`, `bun`,
`.js"`, `.ts"`, `dist/`, `npm`, `help/`.
Facts already known: the installed package holds `dist/bin/orch-go`, `dist/bin/orch.js`,
`dist/daemon/orchd.js` and no Go orchd binary. The running daemon is `dist/daemon/orchd.js`
under node. The setting `runtime` is `"bun"`.
Answer shape:
1. Which orchd `orch-go` starts and talks to, with the code that decides: `file:line`.
2. Whether `cmd/orchd` is built or installed by any script: `file:line`, or "by none".
3. Every place Go reads a file from the TypeScript package at run time (help text, bundles,
   schemas, prompts): `file:line`, the file read, and whether it is embedded in the binary.
4. Every place Go runs node, bun, npm or a `.js` file: `file:line`.
5. Findings: each thing that stops a Go-only install.

## T5 Client, server and shared layers in Go
Report: `go-port/audit/T5-go-layers.md`
Question: does the Go port keep the CLI a client of orchd (repo `CLAUDE.md` Rule 21 and
`docs/rules/layers.md`)?
Read `docs/rules/layers.md`, `packages/orch/scripts/check-layers.ts` and
`packages/orch/layers-baseline.json` for the TypeScript directory lists. Map each directory
to its Go package with `go-port/audit/go-packages.tsv`. Then read `go-port/audit/go-imports.tsv`.
Answer shape:
1. A table: each Go package under `internal/`, its layer (client, server, shared).
2. Every import edge from a client package to a server package, and from a shared package to
   either: importer, imported, and one `file:line` of the import statement.
3. Whether any check in `packages/orch-go/package.json` `check` enforces the boundary in Go: yes with `file:line`, or no.
4. Every client package that opens the store, a log file, a plexer CLI or a process directly
   instead of calling orchd: `file:line`.
5. Import cycles avoided by a package that exists only to break one: name it and say what it holds.

## T6 Shallow Go packages
Report: `go-port/audit/T6-go-shallow.md`
Question: which Go packages are shallow: an interface nearly as big as what is behind it,
or a name that splits one concept across several packages?
Read `go-port/audit/go-packages.tsv` and `go-port/audit/go-imports.tsv` first. A package is a
candidate when it has under 150 lines, or more than one exported symbol per 12 lines, or is
imported by exactly one package. Open every candidate.
Also judge these name pairs, by opening both sides: `internal/host` and `internal/hosts`;
`internal/runtime` and `internal/runtimes`; `internal/session` and `internal/sessionview`;
`internal/processidentity`, `internal/processplace` and `internal/localprocess`;
`internal/table` and `internal/daemon/server/handlers/table`; `internal/orchd` and
`internal/daemon`; `internal/herdr` and `internal/backends/herdr`; `internal/settings` and
`internal/config`; `internal/json`, `internal/text`, `internal/format`, `internal/util`,
`internal/shared` and `internal/units`; `internal/commands`, `internal/commands/verbs`,
`internal/commands/index` and `internal/cli`.
Answer shape: one finding per package or pair: what it exports, who calls it, why it is
shallow or split, and which package it belongs inside. Then a list of functions in any package
whose whole body forwards to one other function with the same arguments: `file:line`.

## T7 Why Go is twice the size of TypeScript
Report: `go-port/audit/T7-go-bulk.md`
Question: the Go port is 104,321 lines without tests or generated code, and TypeScript `src/`
is 56,551. What are the extra lines?
Read `go-port/audit/ts-go-loc-by-dir.tsv`, then `go-port/audit/ts-go-loc.tsv`. Take the 15
pairs with the largest Go excess, skipping `src/protocol`. Open both files of each pair side by side.
Answer shape: for each of the 15 pairs, the lines of each side and the causes of the excess,
each cause with one `file:line` example on the Go side and a rough line count. Sort the causes
into these kinds and total each kind across the 15 pairs: types declared by hand that a
generated file also holds; `map[string]any` decoding and re-encoding; JSON key-order or
marshal code; error wrapping; code that exists twice inside Go; a helper Go's standard library
already has; code TypeScript gets from a dependency; real logic with no shorter form.
Then findings: every repeated idiom you saw in three or more of the files, with all the `file:line` you found.

## T8 Code that branches on a harness or plexer id
Report: `go-port/audit/T8-id-branches.md`
Question: where does code outside an adapter or backend branch on which harness or plexer it
is, instead of on a capability (repo `CLAUDE.md` Rule 9 and `docs/rules/harness-plexer.md`)?
Read `docs/rules/harness-plexer.md`. Then grep both `packages/orch/src` and
`packages/orch-go/internal` for the quoted ids `"pi"`, `"omp"`, `"claude"`, `"codex"`,
`"opencode"`, `"herdr"`, `"tmux"`, `"orca"`, `"headless"`, and for identifiers such as
`isClaude`, `isPi`, `isHerdr`, `IsTmux`. Skip test files, generated files, and the id's own
directory: `src/adapters/<id>*`, `src/backends/<id>*`, `extensions/<id>/`,
`internal/adapters/<id>*`, `internal/backends/<id>*`.
Answer shape: one row per hit: `file:line`, the id, and its kind: a registry or factory
entry, a settings default, a help or message string, or a branch that changes behavior. Then
the findings list holds only the behavior branches, TypeScript and Go in separate lists,
each with the capability it should have asked for. State which hits exist on one side only.
