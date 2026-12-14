# W10: open lines of todo.md, as exact tasks

Read `go-port/audit/AGENT-RULES.md` first. Run no build, test, vet or git command: the lead compiles and tests. TypeScript under `packages/orch/src` is the truth for behavior. No `any`, no unchecked type assertion, no reflection in Go; no `as`, no `any`, no `!` in TypeScript. Do only your section. If something does not fit, report it in one line and stop.

Report: one line, `done: <files>`, `pending: <files>` or `blocked: <exact reason>`, then the usual block.

## F1 The events verb reads the typed event

`packages/orch-go/internal/commands/verbs/events.go`: `eventObject` (near line 89) reshapes an `orchd.NotifyEvent` into `map[string]any`, and `eventOptional` and `eventText` read fields out of that map; `renderEventJSON` (near line 470) marshals and reads the event back.

- Read the TypeScript twin `packages/orch/src/commands/events.ts`: which fields of the event each place reads.
- Replace the map reads with reads of the typed event: `orchd.NotifyEvent` is a generated union (`internal/orchd/unions.gen.go`: its `Kind()` and `As<Variant>()` accessors, and any field accessor the generator gives). Where every variant carries the field, read it through a small unexported function that switches on `Kind()` and returns the field, with a `default` that returns the zero value.
- `renderEventJSON` writes the event with one `json.Marshal` of the typed value: no marshal, unmarshal, marshal chain.
- Delete `eventObject`, `eventOptional`, `eventText` when nothing calls them.
- Printed text stays byte for byte the same.

## F3 A store opened for reading is tracked for replacement

`packages/orch-go/internal/store/connection.go` `Open` (near line 197) records the store file's identity so `StoreReplaced` can tell the file was replaced. `packages/orch-go/internal/store/open.go` `OpenReadOnly` (lines 41 to 50) does not.

- Read `packages/orch/src/store/connection.ts`: how `storeReplaced` and the read-only open relate there.
- Make `OpenReadOnly` record the identity the same way `Open` does, through the same unexported function: if `Open` records it inline, move that into one function both call.
- Add a test beside the existing `StoreReplaced` test in `internal/store/*_test.go`: open read-only, replace the file, expect `StoreReplaced` to report it.

## F4 One rule for which multiselect options start checked

Two Go copies disagree: `packages/orch-go/internal/settings/shell/models.go` `checkedOptions` (lines 68 to 76) treats an option with `Checked` unset as unchecked; `packages/orch-go/internal/setup/io.go` (lines 137 to 142) treats it as checked.

- Read TypeScript: `packages/orch/src/setup/io.ts` lines 93 to 104 (`promptMultiselect`) and the settings shell's use of it (`grep -rn 'promptMultiselect\|checked' packages/orch/src/settings/shell/*.ts`). State in your report what TypeScript does for an option with no `checked`, in each of the two places.
- Make each Go place do what its TypeScript twin does. If TypeScript has one rule, Go has one function that both places call; put it where both already import from.
- Update the Go tests of the function you change.

## F8 The session helper does not load policy

`packages/orch-go/internal/shared/session/tuning.go:7` imports `internal/policy` for `policy.AgentTuning`, `policy.Tuning`, `policy.TuningRequest`, `policy.TuningSettingsContainer` and `policy.ResolveTuning`.

- Read the TypeScript twin (`grep -n 'shared/session' packages/orch-go/parity.tsv` names it) and its imports: where do `resolveTuning` and its types live in TypeScript (`packages/orch/src/policy/thinking.ts` or `tuning.ts`), and is that file shared code in `packages/orch/scripts/check-layers.ts` (read its client, server and shared lists).
- If TypeScript's file is shared code: the Go code is right to import it, and the fix is the layer lists of `packages/orch-go/tools/layers/main.go`: report `blocked: tools/layers lists <entry> as server, TypeScript lists <file> as shared` with both lines quoted, and change nothing.
- If TypeScript's session helper does not import policy: move the tuning types and `ResolveTuning` the session needs into the package TypeScript keeps them in, and fix every importer (`grep -rn 'policy\.\(AgentTuning\|Tuning\b\|TuningRequest\|TuningSettingsContainer\|ResolveTuning\)' packages/orch-go/internal --include=*.go`).

## C1 Setup picks notifiers by capability, not by plexer id

Rule 9 of the repo: branch on capabilities, never on an adapter or backend id. `packages/orch/src/setup/notifiers.ts` (near lines 77 and 356) picks by `PLEXER_IDS`, `packages/orch-go/internal/setup/notifiers.go:72` handles `herdr`, `tmux`, `orca` by id, and `packages/orch-go/internal/settings/schema.go:38` hard-codes `NOTIFY_IDS` with the same three.

- Read `packages/orch/docs/rules/harness-plexer.md` if it exists (else `docs/rules/harness-plexer.md` at the repo root), then how a backend declares what it can do: the capabilities type in `packages/orch/src/types/backend.ts` and how `src/backends/registry.ts` exposes each backend's notifier (`grep -rn 'notifier\|Notifier' packages/orch/src/backends/registry.ts packages/orch/src/types/backend.ts packages/orch/src/notify/*.ts | head -40`).
- If the registry already tells which backends bring a notifier (a capability flag, or a notifier factory on the backend): make `setup/notifiers.ts` ask it for the list and drop the id comparison, do the same in Go `internal/setup/notifiers.go`, and make Go `internal/settings/schema.go` read the ids from the generated registry or from the same Go registry call. Same change both sides, same printed text.
- If nothing states that capability: change nothing, and report `SEAM: <the capability name you propose, the type it goes on, each backend's value>`.

## C2 The smoke test and the setup check pick the backend by capability

`packages/orch/src/setup/smoke.ts:16` and `packages/orch-go/internal/setup/smoke/smoke.go:42` name the backend `headless`; `packages/orch/src/daemon/server/setup.ts:317-320` checks `resolveBackend({ configured: "headless" }).isAvailable()` and Go has no matching line.

- Read the capabilities type in `packages/orch/src/types/backend.ts` and `packages/orch/src/backends/registry.ts`: is there a capability that says a backend runs an agent with no terminal attached, and a registry call that returns the backend with a given capability.
- If there is: the smoke test and the setup check ask for the backend with that capability on both sides, and the Go setup check gains the line TypeScript has (`packages/orch-go/internal/daemon/server/setup.go`, find the twin of `setup.ts:300-330` by its messages).
- If there is not: change nothing, and report `SEAM: <the capability you propose, where it goes, each backend's value>`.

## N1 One helper for an optional value copied to a new pointer

The same three-line idiom, unpack a pointer, copy to a local, take its address, repeats in `packages/orch-go/internal/backends/orca/index.go` (near 173 to 190), `backends/herdr/index.go` (near 61 and 190 to 201) and `internal/adapters/claude.go` (near 70 to 90).

- `grep -rn 'func Ptr\|func PtrTo\|func Optional\|func CopyPtr\|func Deref' packages/orch-go/internal/js packages/orch-go/internal/util packages/orch-go/internal/shared` first: if a generic helper for this exists, use it at those sites.
- If none exists, add to `packages/orch-go/internal/js` (read its other files for the style) `func Copy[T any](value *T) *T` that returns nil for nil and a pointer to a copy otherwise, and `func Convert[T, U any](value *T, convert func(T) U) *U` for the sites that change the type, with a small test. Use them at the sites above and at any other site in those three files with the same shape.
- No behavior change.

## E1 SettingSource and CouncilStopMode come from the protocol schema

Go hand-writes two enums TypeScript also declares: `SettingSource` (`packages/orch-go/internal/types/settings.go` near line 442; TypeScript `packages/orch/src/types/settings.ts:125`, `"flag" | "project" | "global" | "default"`) and `CouncilStopMode` (`packages/orch-go/internal/types/council.go:70`; find TypeScript's with `grep -rn 'CouncilStopMode\|"rounds"' packages/orch/src --include=*.ts | head`).

For each of the two:
- Find where the protocol schema states the same values (`grep -rn '"flag", "project"\|"rounds", "score"\|z.enum' packages/orch/src/protocol --include=*.ts | head -20`). If a zod enum with those values exists there, give it a name with `.meta({ id: "SettingSource" })` (or `"CouncilStopMode"`), following how neighbouring named enums in `packages/orch/src/protocol/shapes/` do it, and use that one schema at every place in `src/protocol/` that writes the same values inline.
- If no zod enum exists in `src/protocol/`, add one in the `shapes/` file that owns the topic (`shapes/settings.ts` or the council shapes file), named as above, and derive the TypeScript type from it: `export type SettingSource = z.infer<typeof SETTING_SOURCE>` in the protocol file, with `src/types/settings.ts` re-exporting that type in place of the hand union. No cast.
- Go: replace the hand type and its constants with an alias of the generated enum, exactly as `MailDelivery` is aliased in `packages/orch-go/internal/types/settings.go` near line 101 (read it and copy the pattern: the alias and the constants). The generated names will be `orchd.SettingSource` with constants `orchd.SettingSourceFlag`, `orchd.SettingSourceProject`, `orchd.SettingSourceGlobal`, `orchd.SettingSourceDefault`, and `orchd.CouncilStopMode` with `orchd.CouncilStopModeRounds`, `orchd.CouncilStopModeScore`. They do not exist until the lead regenerates: write the alias anyway.

Report `NEEDS: bun run protocol`.

## D1 Tagged unions say which property tags them

`packages/orch/scripts/protocol/openapi.ts` writes each zod discriminated union as a bare `oneOf`. `packages/orch/protocol/openapi.json` has 43 `oneOf` and no `discriminator`.

- In the exporter, where a schema's `oneOf` variants are all objects (or `$ref`s to object components) that share one required property whose schema in each variant is a `const` (or a one-value `enum`) with a different value per variant: add `discriminator: { propertyName: <that property>, mapping: { <value>: <the variant's $ref> } }` beside the `oneOf`. `mapping` is written only when every variant is a `$ref`; with an inline variant write `propertyName` alone.
- Do this as one pass over the finished document (every `oneOf` in `components.schemas`, in `paths`, and the `itemSchema` unions `streamAnswer` writes near line 95), not at each call site. Put the pass in its own function in `openapi.ts` with a comment that states the rule, and call it once before the document is returned.
- A union with no such shared property is left as it is: `JsonValue` and other untagged unions.
- Add a test beside the exporter's tests (`grep -rln 'protocol/openapi\|scripts/protocol' packages/orch/test | head`) with a two-variant fixture: tagged gets the discriminator with the mapping, untagged gets none.
- Do not edit `openapi.json` or any generated file, and nothing under `packages/orch-go/`.

Report `NEEDS: bun run protocol`.

## D2 The export fails on a snake_case property outside settings

Wire properties are camelCase. The snake_case ones are settings keys (`TunedSettings`, `TunedCommandRule`, the `Host` settings key) and `EnrolledKey` as `garm enroll` prints it.

- In `packages/orch/scripts/protocol/export.ts` (read how its other checks fail the export: `grep -n 'throw new Error' packages/orch/scripts/protocol/export.ts packages/orch/scripts/protocol/openapi.ts | head -20`), add one check over `components.schemas`: every property name containing `_` must belong to a component in an explicit allowed set. Build the set by running the rule on the current `packages/orch/protocol/openapi.json` in your head with grep: `grep -n '"[a-z0-9]*_[a-z0-9_]*": {' packages/orch/protocol/openapi.json | head -150` and the component each sits in. The allowed set is a named constant with one comment line saying why each component is in it. A snake_case property anywhere else throws an error that names the component and the property and says wire properties are camelCase.
- Add a test with a fixture document: allowed component passes, another component with `some_key` fails with that message.
- Do not edit `openapi.json` or any generated file.

## G1 The Go CLI carries its help text, skills and toast script

The Go binaries read `help/<name>.md`, `skills/` and `scripts/wsl-toast.ps1` from the TypeScript package tree. They carry them instead.

New package `packages/orch-go/internal/assets`:

```go
// Package assets is the text orch ships: help/<name>.md, skills/<skill>/..., scripts/wsl-toast.ps1.
package assets

//go:embed all:files
var embedded embed.FS

// Files is every packaged text asset, rooted so "help/spawn.md" and "skills/orch/SKILL.md" resolve.
func Files() fs.FS  // fs.Sub(embedded, "files"); a failure is a build defect: panic with the error
```

New tool `packages/orch-go/tools/assets/main.go` (read `packages/orch-go/tools/seams/main.go` for the style of a tool in this directory):
- With no flag it makes `internal/assets/files/` equal to the sources: every file under `../orch/help` to `files/help`, every file under `../orch/skills` to `files/skills` (same relative paths), and `../orch/scripts/wsl-toast.ps1` to `files/scripts/wsl-toast.ps1`. It removes a file under `files/` that has no source. The source list is one table in the tool: source path, destination path.
- With `-check` it writes nothing and exits 1 listing each file that is missing, extra or different, ending with the line `run: go -C packages/orch-go run ./tools/assets`. Exit 0 prints `check:assets ok: <n> files`.
- Paths resolve from the module root the same way `tools/seams` finds it.
- Add a test `main_test.go` for the compare function over two temp directories: equal, missing, extra, different.

Do not run the tool: the lead runs it. Write one placeholder file `internal/assets/files/.keep` (empty) so the embed compiles before the first run.

Callers:
- `packages/orch-go/cmd/orch/main.go`: `Files: assets.Files()` in place of `os.DirFS(root)`. If `root` then has no other use in `main`, delete the `util.PackageRoot` call and its error path.
- `packages/orch-go/package.json` `check`: add `go run ./tools/assets -check` after `go run ./tools/seams`.
- `packages/orch-go/parity.tsv`: add Go-only rows for `internal/assets/assets.go` and `tools/assets/main.go`, in the form of the existing row for `tools/seams/main.go` (copy its columns).

## G2 Skills install from the carried files

Builds on G1: `assets.Files()` is an `fs.FS` holding `skills/<skill>/...`. Write against that signature; the package may land a moment after your edit.

`packages/orch-go/internal/setup/skills.go`:
- `PackagedSkillNames(pkgRoot string)` becomes `PackagedSkillNames(files fs.FS) []string`: the directory names under `skills`, read with `fs.ReadDir(files, "skills")`, directories only.
- `copySkill(source, destination string)` becomes `copySkill(files fs.FS, source, destination string) error`: walks `fs.WalkDir(files, source, ...)`, makes directories with `0o755`, writes files with `0o644`. Keep whatever the current code does for file modes if it sets one explicitly.
- `InstallSkills` and every other function in the file that takes `pkgRoot` only to reach `skills/` takes `files fs.FS` instead.
- Fix every caller: `grep -rn 'PackagedSkillNames\|InstallSkills\|SkillRoots' packages/orch-go --include=*.go`. A caller in orchd passes `assets.Files()`; a test passes `os.DirFS(<its temp dir>)` or `fstest.MapFS`.
- Keep the tests in step. If a parity test compares the skill names with TypeScript's and order differs, sort both sides in the test and say so in your report.

## G3 The toast script is carried, and written out when used

`packages/orch-go/internal/notify/sinks/sinks.go` `toastScript()` (near line 82) finds `scripts/wsl-toast.ps1` in the TypeScript package tree through `sourceFilePath()` and `util.PackageRoot`.

- `toastScript()` becomes `func toastScript() (path string, remove func(), err error)`: reads `scripts/wsl-toast.ps1` from `assets.Files()` (package `internal/assets`, `func Files() fs.FS`; it may land a moment after your edit), writes it to a file made with `os.CreateTemp("", "orch-toast-*.ps1")`, and returns the path and a function that removes the file.
- `windowsToast` calls `remove` with `defer` once it holds the path.
- Delete `sourceFilePath()` when nothing else in the package calls it, and the `util` import if unused.
- Keep the test in step (`grep -n 'toastScript\|wsl-toast' packages/orch-go/internal/notify/sinks/*_test.go`): the test expects a path ending `.ps1` that `wslpath -w` receives.

## H1 Parity pairs for the Claude hook command

Go has `packages/orch-go/cmd/orch-claude-hook` and `packages/orch-go/internal/extensions/claude/*.go`. TypeScript has `packages/orch/extensions/claude/hooks.ts`, `event-summary.ts`, `stop.ts`, `transcript-usage.ts`. No parity test compares them.

- Read `go-port/audit/JS-RULES.md` and one finished pair for the form: script `packages/orch/scripts/parity/retry.ts`, test `packages/orch-go/internal/retry/retry_test.go`.
- Pick the two TypeScript files of the four whose exported functions are pure (text or JSON in, value out: the event summary and the transcript usage are the likely ones; confirm by reading). For each write `packages/orch/scripts/parity/extensions/claude/<name>.ts` that calls every exported function with 3 to 5 inputs each, covering each branch, and prints the calls, and `packages/orch-go/internal/extensions/claude/<name>_parity_test.go` that runs the script and compares each call with the Go function of the same name.
- A Go function that does not exist under the TypeScript name: report it as `MISSING: <ts function> in <go file>`, and leave that call out.
- Add or fix the `parity.tsv` rows for the two pairs: `grep -n 'extensions/claude' packages/orch-go/parity.tsv` shows the current rows. Do not write hashes: leave the two hash columns as they are and report `PARITY ROWS:` with the TypeScript paths, the lead stamps.

## H2 Parity pair for the Codex notify command

The same as H1, for `packages/orch/extensions/codex/index.ts` and `packages/orch-go/internal/extensions/codex/index.go` (command `packages/orch-go/cmd/orch-codex-notify`): script `packages/orch/scripts/parity/extensions/codex/index.ts`, test `packages/orch-go/internal/extensions/codex/index_parity_test.go`. Cover every exported function that takes values and returns values; a function that reads stdin or dials orchd is left out and named in the report.

## H3 Go-only rows attach to the module they port

`packages/orch-go/parity.tsv` is tab-separated: `ts`, `go`, `ts_hash`, `go_hash`, `note`. A row whose `ts` column is `-` is Go-only. Several Go-only files port a TypeScript module and belong in that module's row, so an edit to either side is held.

For each of these Go files: `internal/store/write-queue.go`, `internal/store/presence-rows.go`, `internal/store/doctor-rows.go`, `internal/grants/grants.go`, `internal/daemon/server/guard.go`, `internal/daemon/server/notifier-options.go`, `internal/daemon/server/state-functions.go`:
- Read the Go file and find the TypeScript module whose functions it ports: grep the exported function names in lower camel case under `packages/orch/src` (`grep -rn 'export function <name>\b' packages/orch/src`).
- If one TypeScript module holds them: in `parity.tsv`, delete the Go-only row and add the Go path to that TypeScript module's row. The `go` column holds several files separated by a comma: copy the separator from an existing row with two Go files (`awk -F'\t' '$2 ~ /,/' packages/orch-go/parity.tsv | head -3`). Leave hashes alone.
- If the functions come from several TypeScript modules, or from none: leave the row, and report the file with what you found.

Then do the same for every other Go-only row whose note does not say why the file is Go-only (`awk -F'\t' '$1=="-"' packages/orch-go/parity.tsv`): attach, or report.

Report `PARITY ROWS:` with each TypeScript path whose row changed.

## H4 Settings JSON is written from ordered structs, not hand-built key lists

Two places write JSON key order by hand: `packages/orch-go/internal/settings/write.go` `writeOrderedObject` with its own `MarshalJSON` (near lines 243 to 291), and `packages/orch-go/internal/commands/verbs/settings.go` (near 1177 to 1186), a `keys` slice beside a `values` map with `keys = append` on first sight.

- Read how the status verb solved the same need: `packages/orch-go/internal/commands/status/ordered.go` and its test.
- If `ordered.go`'s type fits both places as it is: move it to the package both can import (`internal/json`, read its files first for a fitting name; no new package), make status import it from there, and use it in both settings places. Delete `writeOrderedObject` and the hand `keys`/`values` pair.
- If the settings places need something `ordered.go` does not do, report what in one line and change nothing.
- Output stays byte for byte the same: the existing tests of `settings/write.go` and `verbs/settings.go` are the measure, the lead runs them.

## H5 The protocol document states the socket framing, the exit codes and the help files

Three facts a port needs are code only. Add them to the exported document as data, written by `packages/orch/scripts/protocol/export.ts` from constants the runtime code also uses. No fact is typed twice.

1. Socket framing. `packages/orch/src/daemon/client/socket.ts` lines 149 to 175 frame the socket: newline-delimited UTF-8 JSON, one value per line. Add `x-orch-framing` at the document root: `{ "encoding": "utf-8", "delimiter": "\n", "unit": "one JSON value per line" }`, built from a constant `SOCKET_FRAMING` declared in `packages/orch/src/protocol/` (pick the file that holds the line schemas, `lines.ts`), and make `socket.ts` use `SOCKET_FRAMING.delimiter` and `SOCKET_FRAMING.encoding` where it writes the literal today.
2. Exit codes. Find every exit code a command sets: `grep -rn 'process.exitCode = \|process.exit(\|exitCode' packages/orch/src/commands packages/orch/src/cli packages/orch/bin --include=*.ts | grep -v test | head -60`. Declare one table `EXIT_CODES` in `packages/orch/src/protocol/cli.ts`: each code with its name and one sentence of meaning, and export it as `x-orch-cli.exitCodes`. Replace each numeric literal the grep found with the named constant from the table. If a code's meaning differs by verb, the table has one row per meaning with the verbs listed.
3. Help files. In the `x-orch-cli` export, each command of `COMMAND_SPEC` that has a file `packages/orch/help/<name>.md` gains `help: "help/<name>.md"`; the exporter computes it from the directory listing and fails when a top-level command has no help file and is not in a short named list of commands without one (build that list from what the directory shows today).

Add the three keys to `docs/protocol-extensions.md` in the form of its other sections. Do not edit `openapi.json` or anything under `packages/orch-go/`. Report `NEEDS: bun run protocol`.

## H6 Components that state one shape twice become one component

`packages/orch/protocol/openapi.json` holds groups of components with identical schemas. For each group below, read both components (`grep -n '"<Name>": {' -A30 packages/orch/protocol/openapi.json`) and the zod schemas they come from (`grep -rn '"<Name>"' packages/orch/src/protocol`).

Groups: `SessionClaim` and `RegisterSessionBody`; `RenameBody` and `SpaceRenameBody`; `OrchPairBody` and `OrchUnpairBody`; `ClearSessionBody`, `AbortBody`, `GrantChallengeBody`, `CatalogueRefreshBody` and `NotifierProbeBody`; `PeerQuestionsResult` and `QuestionsResult`; `PeerReadBody` and `AgentReadBody`.

- A `<Method>Body` component is written by the exporter from a method's params (`packages/orch/scripts/protocol/openapi.ts`, where it names `${...}Body`). When the body's schema equals an existing named component, the exporter refers to that component and writes no `<Method>Body`: implement this once, as a structural comparison in the exporter (same JSON after removing `description`), not as a list of names.
- Two named zod schemas that are identical and mean the same thing: use one schema for both in `src/protocol/` and delete the other. If they mean different things that happen to share a shape today, leave them and say which in your report.
- Add a test to `packages/orch/test/protocol-openapi.test.ts`: a fixture method whose body equals a named component gets a `$ref` to it and no `Body` component.

Do not edit `openapi.json` or anything under `packages/orch-go/`. Report `NEEDS: bun run protocol`, and list every component name that will disappear, because Go code names them.

## J1 A conversion between two Go types is written out, not sent through JSON

`orchjson.Reshape[T](value)` (package `internal/json`) marshals a value and decodes it as `T`. Each call hides a conversion the compiler cannot check: a field renamed on one side decodes to its zero value and nothing fails. Your prompt names the files that are yours.

For each `Reshape[` call in your files:
1. Read the source type and the target type `T`.
2. Both are structs with the same fields: write the conversion as a struct literal, field by field, in an unexported function named `<target>Of` beside the call (or use one that already exists: grep the target type name with `Of(` first). Nested structs get their own function. A field whose types differ by a named string type converts with a plain conversion `orchd.X(value)`; a pointer field uses `js.Copy` or `js.Convert` from `internal/js`.
3. The target is a generated union (`internal/orchd/unions.gen.go`): build it with its generated constructor (`orchd.<Union>From<Variant>(...)` or the `From...` method the file gives), switching on the source's own tag.
4. The source or target is `map[string]any` or `any` and the other side is a struct: keep the call only when the value is truly free-form JSON that a harness or a user file gave orch (a settings file, an ACP payload, a hook event). If the map was built a few lines earlier from typed values, build the struct directly and delete the map.
5. A call you keep: leave it and list it in your report with the one-line reason.

No behavior change: the JSON each handler answers stays the same. No reflection, no `any` added, no unchecked type assertion. Do not touch a `*.gen.go` file.

Report every call as `file:line converted` or `file:line kept: <reason>`.

## K1 Every `--json` verb writes its keys in TypeScript's order

Go's `encoding/json` writes a map's keys sorted; TypeScript writes an object's keys in the order the code built it. A Go verb that marshals a `map[string]any` for `--json` output therefore prints a different text than `orch`.

- Find them: `grep -rn 'map\[string\]any{' packages/orch-go/internal/commands --include=*.go | grep -v _test`, and keep the ones whose value reaches `Stdout` as JSON (follow each to its `json.Marshal`, `Stringify` or `WriteJSON` call).
- For each, read the TypeScript twin (the pair is in `packages/orch-go/parity.tsv`) and the order it builds the object in.
- Replace the map with the ordered object type in `packages/orch-go/internal/json` (read `json.go`: the ordered type the status verb and the settings writers use), keys in TypeScript's order. A fixed shape with a generated or hand struct of the same fields in the same order uses the struct instead.
- A map whose keys are data (agent names, setting keys) is sorted on both sides or ordered by the data: read the TypeScript and do what it does.
- Report each site as `file:line ordered`, `file:line struct` or `file:line kept: <reason>`.

## K2 Lookup: Go constants TypeScript also declares

Write `go-port/audit/K2-constants.md`. Edit nothing else.

Find hand-written Go constants and variables (not in a `*.gen.go` file) under `packages/orch-go/internal` whose value TypeScript also declares under `packages/orch/src`: string literals that are protocol or settings vocabulary, numeric limits, file names, env var names, lists of ids.

- Go side: `grep -rnE '^\s*(const|var) [A-Z][A-Za-z0-9_]* *(=|[A-Za-z\[\]]+ *=)' packages/orch-go/internal --include=*.go | grep -v '_test.go\|\.gen\.go'`, plus `const (` blocks in `internal/types`, `internal/settings`, `internal/units`, `internal/protocol`, `internal/presence`, `internal/shared`.
- For each, find the TypeScript declaration of the same value (grep the literal, then the name in SCREAMING_SNAKE or camelCase).
- Check whether a generated twin exists already: grep the value in `packages/orch-go/internal/orchd/constants.gen.go` and `enums.gen.go`.

Table columns: Go `file:line name = value` | TypeScript `file:line name` | generated twin if one exists (`orchd.<Name>`) | verdict: `USE GENERATED` (a twin exists, the hand copy should alias it), `EXPORT` (no twin; the value belongs in the protocol export), `LOCAL` (Go-only, no TypeScript twin). List `USE GENERATED` rows first. Cap the table at the 80 most important rows; say how many more exist.

## K3 Lookup: two shapes and seven behaviors

Write `go-port/audit/K3-findings.md`. Edit nothing else.

1. `SigningView` and `WorktreesCleaned` in `packages/orch/protocol/openapi.json` (`grep -n '"SigningView": {' -A40 ...`, same for the other) and their zod schemas under `packages/orch/src/protocol`. For each: is it a union, and if so what tells its variants apart; or is it one object. Quote the schema.
2. For each behavior below, find the code that decides it today and say whether the behavior still holds, with `file:line` evidence on the TypeScript side and the Go side:
   a. The command gate wraps a gated command in `orch lock` naming the TypeScript CLI whatever CLI the caller used (`src/policy/command-gate.ts`, `packages/orch-go/internal/policy/command-gate.go`).
   b. The gate matches gated text anywhere in a command string, so a script that merely contains the text is wrapped whole.
   c. A worker's verify step runs `workers.verify_commands` over the files it edited whatever their language (grep `verify_commands`).
   d. A verify step that waits on the command lock reports `blocked` though nothing failed.
   e. While orchd is down the Claude hook refuses every tool call, edits included (`extensions/claude/tool-gate.ts`, `packages/orch-go/internal/extensions/claude`).
   f. After `close` of a done agent the monitor prints `EXITED`, then `DONE`, then `EXITED` again (the monitor line rendering and the close path's events).
   g. An agent that edits Go has no compile step it may run.
   Verdict per item: `HOLDS` (still true, with the lines that make it so), `FIXED` (with the lines), or `UNKNOWN` (what you would need to run).
