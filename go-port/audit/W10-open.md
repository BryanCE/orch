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
