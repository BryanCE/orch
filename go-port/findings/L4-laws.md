# L4 — Laws and checks

## Fact extractors

| Topic / facts file | Script path:line | Inputs and extraction method |
|---|---|---|
| Shared source facts → `laws/Facts.bend` | `packages/orch/scripts/laws/facts.ts:1-18,42-49`; implementation `packages/orch/scripts/laws/source.ts:1-4,40-75,218-267` | Scans every `.ts` under `src/` and `extensions/`; reads source text with `node:fs`, blanks comments, applies regexes for imports/schema patterns/Bun APIs/grant calls and computes runtime import cycles from regex-parsed value imports. It does **not** use the TypeScript compiler API. Also imports settings/presence schema constants. Writes `Facts.bend`. |
| `AgentStatesFacts.bend` | `packages/orch/scripts/laws/topics/agent-states.ts:1-4,29-39` | Calls `agentStateFrom`, `isRunEndState`, `isTurnState` on each declared state and junk input; no source parsing. |
| `CallersFacts.bend` | `packages/orch/scripts/laws/topics/callers.ts:1-17,104-128` | Builds temporary stores with real row writers, calls `callerKindOf` over credential/process combinations and exercises session registration; removes each temp store. |
| `CloseFacts.bend` | `packages/orch/scripts/laws/topics/close.ts:1-9,55-77` | Seeds a temporary store with agent tree and lease fixtures using real writers; calls `refuseClose` and `sweeps` over caller/target pairs; removes store. |
| `GuardSettingsFacts.bend` | `packages/orch/scripts/laws/topics/guard-settings.ts:1-8,31-35` | Iterates `SETTINGS_REGISTRY`; calls policy and project-settings functions using defaults-derived test values. |
| `LayersFacts.bend` | `packages/orch/scripts/laws/topics/layers.ts:1-4,69-78` | Creates temporary orch dirs for grant-layer variants, calls the grant registry/guard and records approvals/spends/expiry; removes dirs. Calls `useDevGarm()`. |
| `OperatorFacts.bend` | `packages/orch/scripts/laws/topics/operator.ts:1-4,82-93` | Calls actual grant/signer/update handlers with non-operator contexts in temp dirs; records whether served. Calls `useDevGarm()`. |
| `OrphansFacts.bend` | `packages/orch/scripts/laws/topics/orphans.ts:1-3,42-55` | Seeds temporary store rows/leases with real writers and calls `isOrphan` across root/holder cases; removes store. |
| `TasksFacts.bend` | `packages/orch/scripts/laws/topics/tasks.ts:1-5,91-104` | Builds a temporary store for every task input with real writers, calls `taskState`, then removes store. |
| `ThinkingFacts.bend` | `packages/orch/scripts/laws/topics/thinking.ts:1-4,47-59` | Calls `resolveThinking` over generated flag/suffix/override combinations; no source parsing. |

The dispatcher imports the topic `facts()` functions and writes each topic's returned definitions to `<Topic>Facts.bend`; selected topics can be run by name (`packages/orch/scripts/laws/facts.ts:20-40,56-67`). `bend.ts` serializes the facts as Bend literals (`packages/orch/scripts/laws/bend.ts:1-25,37-48`). The `LAWS.bend` header describes the `.bend` model / `Laws.bend` / `Proof.bend` split and says `bun check` fails on a false proof (`packages/orch/laws/LAWS.bend:1-8`).

## Laws grouped by facts file

| Facts file | Laws (law name — what it holds) |
|---|---|
| `Facts.bend` (source facts) | `runtime_portable` — runtime source has no Bun APIs/modules (`LAWS.bend:20-21`); `garm_knows_no_client` — garm names neither orch nor orch action kinds (`:24-27`); `orch_reaches_garm_through_its_protocol` — only the allowed GARM_DIR reference is present (`:29-33`); `garm_is_one_adapter` — only registry and signer flow import the garm adapter (`:35-39`); `grant_writers_are_owned` — grant writers stay at the enumerated owned call sites (`:41-55`); `enums_declared_once` — named-list Zod enums are built only in `src/protocol/enums.ts` (`:57-61`); `schema_types_derived` — no hand-written type is paired with a schema by `satisfies z.ZodType` (`:63-66`); `wire_guards_are_schemas` — no duplicate handwritten guards for schema-defined types (`:68-71`); `schema_types_beside_schemas` — schema-derived types live beside their schemas (`:73-76`); `no_import_cycles` — runtime import graph has no cycles (`:78-80`); `settings_schema_frozen` and `presence_schema_frozen` — their versions equal 1 (`:82-88`). |
| `AgentStatesFacts.bend` | `agent_states_cover_domain`, `agent_states_match_model` — tested values cover the model and TS answers agree; `agent_run_end_never_turn`; `agent_state_from_named`; `agent_junk_is_unknown`; unknown/idle/asking are neither run-end nor turn states (`AgentStatesLaws.bend:6-36`). |
| `CallersFacts.bend` | `callers_cover_domain`, `callers_match_model` — credential cases cover and agree with model; `operator_is_proven`, `operator_never_by_default`; launch requires a claimed id and matching session token; registrations cover/model-match all priors and never fail (`CallersLaws.bend:6-49`). |
| `CloseFacts.bend` | `closes_cover_domain`, `closes_match_model`, `sweeps_cover_domain`, `sweeps_match_model`; human close is never refused, agents can close themselves, and `--all` never closes its caller (`CloseLaws.bend:6-39`). |
| `GuardSettingsFacts.bend` | `guard_settings_are_the_humans` — no registry key can be agent-written/allowed/project-set when it is a guard setting; `guard_sections_are_in_the_registry` — guard sections' keys are registered (`GuardSettingsLaws.bend:6-12`). |
| `LayersFacts.bend` | Unchosen, signer-held garm, and lost-signer layers do not accept plain approval; `layers_cover_domain`; `layers_match_model` — approval passes only under model rules, once, for its action, and before expiry (`LayersLaws.bend:6-27`). |
| `OperatorFacts.bend` | `operator_handlers_cover_domain`; `only_the_operator_is_served` — non-operator callers are refused by grant, signer and update handlers (`OperatorLaws.bend:6-12`). |
| `OrphansFacts.bend` | `orphans_cover_domain`, `orphans_match_model`; roots and agents with live lease holders are not orphans; spawned agent without lease is orphan (`OrphansLaws.bend:5-22`). |
| `TasksFacts.bend` | `task_states_cover_domain`, `task_states_match_model`; cancellation wins, a live scope follows its latest attempt, and done remains final after scope disappears (`TasksLaws.bend:6-30`). |
| `ThinkingFacts.bend` | `thinking_covers_domain`, `thinking_matches_model`; flag wins, suffix decides absent/junk flag, another harness override is ignored, fallback is last (`ThinkingLaws.bend:5-51`). |

## Relevance to a Go orchd

| Concern | Existing check / coverage |
|---|---|
| Layer boundary | TS-only import graph classifies client/server/shared modules, follows runtime imports, and ratchets against `layers-baseline.json` (`packages/orch/scripts/check-layers.ts:1-17,79-91,113-155,188-213`). `bun check` runs it through `check:layers` (`packages/orch/package.json:12-16`). It does not inspect Go packages. |
| One control dispatcher | `check-bridge.ts` allows adapter control strategy calls only in `src/control/dispatch.ts` or adapter definitions (`packages/orch/scripts/check-bridge.ts:169-173,463-475`); scan is invoked over `src` (`:1001`). Go dispatcher coverage: not found. |
| Wire formats in one adapter | The bridge check bans listed adapter wire literals in core (`packages/orch/scripts/check-bridge.ts:184-205,724-750`) and scans core (`:1011-1015`). ACP protocol literals/SDK imports are scoped to `src/acp/` (`:22-39`, invoked at `:1013-1014`). These scans are TypeScript source checks, not Go checks. |
| garm only through its protocol | Laws enforce garm independence, the allowed internal reference, and adapter import ownership (`packages/orch/laws/LAWS.bend:24-39`), using regex/source facts (`packages/orch/scripts/laws/source.ts:82-130,168-183,247-266`). Go-side equivalent check: not found. |
| No hardcoded settings | A dedicated check forbidding hardcoded settings in Go or TS: not found. The protocol exporter derives `TunedSettings` from `SETTINGS_FILE_SCHEMA`, `SETTINGS_DEFAULTS`, and `SETTINGS_REGISTRY` (`packages/orch/scripts/protocol/export.ts:14-17,47-72`), but that is export behavior, not a hardcoding check. |

## `bun check` for `packages/orch-go`

The root `check` runs package checks in parallel (`package.json:9-15`); `check:go` filters to `orch-go` (`:12-15`). The Go package script is `go vet ./... && go run ./cmd/apigen -check && go test ./...` (`packages/orch-go/package.json:5-8`): first vet all Go packages; then run apigen's check mode to verify generated protocol output; then run all Go tests. The root workspace check also runs orch, web, and garm checks (`package.json:9-15`).
