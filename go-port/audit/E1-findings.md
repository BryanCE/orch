# E1 findings

Neither enum currently exists as a named zod enum in `src/protocol/`.

- `SettingSource` is only the hand-written union in `src/types/settings.ts:125`. No protocol schema contains the values. The protocol directory has no `shapes/settings.ts`; one is needed to define a named `SETTING_SOURCE` enum with id `SettingSource`, with the exported type derived via `z.infer`. `src/types/settings.ts` should re-export that type, and protocol writers should use that schema wherever the source values are represented.
- `CouncilStopMode` is a hand-written union in `src/types/council.ts:45-46`, from `COUNCIL_STOPS`. `src/protocol/enums.ts:65` currently declares `COUNCIL_STOP_KIND` with id `CouncilStopKind`, but this is not the requested `CouncilStopMode`. The wire schema in `src/protocol/shapes/council.ts:45-54` is a `COUNCIL_STOP` discriminated union with inline literals `"rounds"` and `"score"`, not a zod enum. Add a named `COUNCIL_STOP_MODE` enum with id `CouncilStopMode` in `shapes/council.ts`, derive the TS type from that schema, and re-export it from `src/types/council.ts`; use the schema wherever protocol code writes the same values inline.
- Go hand-defines `types.SettingSource` and its four constants in `internal/types/settings.go`, and `types.CouncilStopMode` and its two constants in `internal/types/council.go`. Replace these with aliases and constants referencing the named generated `orchd` enum values, following the `MailDelivery` alias pattern.

Implementation was not applied because the worker may write only inside `go-port/audit/`; the required TypeScript and Go source files are outside that boundary. Regeneration is required after the source changes: `bun run protocol`.
