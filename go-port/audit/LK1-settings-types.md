# LK1 — settings type duplication

## Section comparison

`types.OrchSettings` is a normalized, complete settings value. `orchd.TunedSettings` is the generated normalized type for settings with defaults; it is not the generated file-input type. `types.SettingsFile` in `settings-file.gen.go` is the generated sparse file-input type, whose optional fields are pointers/slices/maps. Thus those generated file-input fields are intentionally not directly type-identical to `OrchSettings`. In the table, “Tuned match” means same complete section fields, JSON keys, and Go types. `partial` means it has a corresponding section but omits non-defaulted fields; “no” means it has no counterpart in the generated tuned settings.

| OrchSettings section | Fields | Tuned match | Difference |
|---|---:|---|---|
| runtime | 1 | no | `runtime` is not in `SETTINGS_DEFAULTS`, so `TunedSettings` has no runtime field |
| enabled | 2 | no | `enabled` is not in `SETTINGS_DEFAULTS`; ID slices use named types in hand type, strings in wire/file representation |
| defaults | 7 | partial | tuned omits `adapter`, `backend`, and `models`; those have no settings defaults |
| fleet | 8 | partial | tuned omits `max_agents_total` and `max_agents_per_space`; global-only overlay owns them |
| mail | 3 | yes | mail values use the named `MailDelivery` type |
| models | 2 | no | models are a top-level allow/preferred section; tuned `defaults.models` is a different setting |
| workers | 6 | partial | tuned omits `allow_tools` and `verify_commands`; `compact_at_tokens` is `int64` in generated schema versus `float64` in hand type |
| orchs | 1 | yes | — |
| agents | 2 | yes | — |
| queue | 2 | yes | — |
| retention | 9 | partial | `ended_agents_days` is `*float64` in hand type; generated tuned field is nullable `int64`; all present values are non-pointer values in tuned type |
| lock | 3 | yes | — |
| questions | 2 | yes | — |
| monitor | 2 | yes | `AgentState` named slice in hand type versus string slice in generated data shape |
| monitor_tool | 3 | yes | — |
| logging | 4 | yes | `LogLevel` named type in hand type versus string in generated data shape |
| timeouts | 24 | yes | — |
| servers | 4 | yes | — |
| notify | 1 | no | entries use the discriminated `NotifyEntry` union; no tuned default |
| notification | 2 | yes | `NotificationPosition` named type in hand type versus string in generated data shape |
| locked_commands | 2 | no | no tuned section; no defaults |
| gated_commands | 1 | yes | — |
| denied_commands | 2 | yes | generated counterpart is `TunedCommandRule`; `Role` is a named type in the hand type and generated enum in orchd |
| settings_file | 1 | yes | — |
| project | 1 | yes | — |
| hosts | 1 | no | host map; no tuned default |
| links | 16 | yes | — |
| spaces | 1 | no | no tuned default |
| daemon | 13 | yes | — |
| pty | 4 | yes | — |
| attach | 2 | yes | — |
| doctor | 1 | yes | — |
| grants | 4 | yes | — |
| update | 6 | yes | named `UpdateChannel` in hand type versus generated enum in orchd |
| tiling | 1 | yes | named `TileFirstSplit` in hand type versus generated enum in orchd |
| worktrees | 6 | yes | normalized hand type is `WorktreeConfig`; tuned section is generated inline |
| counts | 2 | yes | — |
| council | 8 | yes | named `CouncilStopMode` in hand type vs generated `CouncilStopKind` |
| skills | 3 | yes | — |

The generated `SettingsFile` schema additionally preserves the *sparse input* shape: optional primitive fields are pointers, nullable values use `Null[T]`, and keys omitted from the file remain absent. It is not a replacement for the normalized `OrchSettings` without a decode/defaulting layer.

## Go field-name differences

Go identifiers are not the JSON contract; the JSON tags are. The generator uses ordinary Go initialism casing while the hand types use inconsistent legacy initialism conventions. Examples: `RequestTimeoutMS` versus `RequestTimeoutMs`, `MinFreeMemoryMB` versus `MinFreeMemoryMb`, `ChallengeTTLMS` versus `ChallengeTtlMs`, `ReceiptTTLMS` versus `ReceiptTtlMs`, `InheritMCP` versus `InheritMcp`, and `TCPPort` versus `TcpPort`. Both sides’ tags preserve the same snake_case JSON key. In the generated file type, nullable/optional schema fields also add pointer/`Null` distinctions that the normalized hand type does not express.

## Global and project shapes

`types.GlobalSettings` is a selected view of `OrchSettings`: `runtime`, `enabled`, `fleet`, `mail`, `queue`, `retention`, `logging`, `timeouts`, `servers`, `notify`, `notification`, `agents`, `denied_commands`, `settings_file`, `project`, `hosts`, `links`, `spaces`, `daemon`, `pty`, `attach`, `doctor`, `grants`, `update`, `tiling`, `counts`, `monitor`, `monitor_tool`, `gated_commands`, `questions`, and `skills`. Its `fleet` member is the separate `GlobalSettingsFleet` subset (`max_agents_total`, `max_agents_per_space`, `min_free_memory_mb`, `cross_space`).

`types.ProjectSettings` is not a settings section type: it is a wrapper holding file/state/value metadata and a complete merged `OrchSettings`. TypeScript derives its project file shape from the same base schema, not from a second independently written section schema. `src/settings/schema.ts` says: “A project file: the global file's schema without its global-only keys, every key optional.” It defines `PROJECT_SETTINGS_FILE_SCHEMA = SETTINGS_FILE_SCHEMA.omit(GLOBAL_ONLY_SECTIONS).extend({ schemaVersion: z.literal(SETTINGS_SCHEMA).optional(), fleet: FLEET_SCHEMA.omit(GLOBAL_ONLY_FLEET).optional() });`, followed by `export type ProjectSettingsFile = z.infer<typeof PROJECT_SETTINGS_FILE_SCHEMA>;`. The normalized `GlobalSettings` type in `src/types/settings.ts` is `Pick<OrchSettings, GlobalOnlySection> & { fleet: Pick<OrchSettings["fleet"], GlobalOnlyFleetKey> }`.

## Use count and deletion impact

The requested search across `packages/orch-go/internal` returns more than 100 matching source/test lines, spread across many packages; the search output reaches the tool's 100-match limit before the full set of files can be counted. The referenced types occur in production APIs, settings readers/managers, server configuration, policy, adapters, tests, and parity inputs. Field accesses are substantially more numerous than type-name occurrences; they cannot be responsibly estimated from the truncated search output. This is therefore a broad internal migration, not an isolated type deletion.

## What apigen must emit

`internal/apigen/settings-types.go` currently emits `SettingsFile` and nested `SettingsFile<Name>` structs from the sparse global file schema. To remove the hand-written normalized `OrchSettings` family, generation must also emit normalized value structs derived from TypeScript’s `OrchSettings`/defaults contract, not merely rename the sparse `SettingsFile` structs. Emit named structs for each reusable normalized section, using the current public names (`OrchSettingsFleet`, `OrchSettingsTimeouts`, etc.) so current callers can migrate incrementally; also emit `OrchSettings`, `GlobalSettings`, and the fleet projection `GlobalSettingsFleet` or generate equivalent aliases/projections. Generated values must use normalized required fields, preserve domain named types where they exist, and encode nullable values with the intended Go representation. Anonymous nested structs would not replace the section types because callers refer to them directly (for example, link and timeout APIs). The generator must also derive the project/global views from the same schema constraints rather than hand-maintaining duplicate structs.
