# X3: parity scripts with no Go test runs, and Go-only rows

## Part 1 — scripts

`Go test names script path`: no for all 15 rows; grep of each script path under `packages/orch-go` found no match. Package test files below are every `_test.go` in that package (paths relative to `packages/orch-go`).

| Script | Imported TypeScript module (`file:line`) | Paired Go package | Package `_test.go` files |
|---|---|---|---|
| `scripts/parity/daemon/server/event-bus.ts` | `packages/orch/scripts/parity/daemon/server/event-bus.ts:2` | `internal/daemon/server` | `internal/daemon/server/acp-driver_test.go`, `acp-probe_test.go`, `agent-policy_test.go`, `capacity_test.go`, `command-names_test.go`, `control-outcomes_test.go`, `doctor-context_test.go`, `event-bus_test.go`, `events_test.go`, `fleet-rows_test.go`, `fleet-status-state_test.go`, `fleet-status_test.go`, `governance_test.go`, `guard_test.go`, `doctor/*_test.go`, `handlers/*_test.go`, `held-ending_test.go`, `home_test.go`, `host-events_test.go`, `http-envelope-reader_test.go`, `http-envelope_test.go`, `loop-watchdog_test.go`, `mail_test.go`, `notifier-options_test.go`, `notifier-probe_test.go`, `outbox_test.go`, `ownership_test.go`, `pane-painter_test.go`, `peer-orchs_test.go`, `peer-view_test.go`, `phase-clock_test.go`, `project-settings_test.go`, `question-waiters_test.go`, `replay_test.go`, `result-delivery_test.go`, `retention_test.go`, `rpc_test.go`, `screens_test.go`, `session-agents_test.go`, `session-registry_test.go`, `spawn/*_test.go`, `state-functions_test.go`, `status-events_test.go`, `status-report_test.go`, `store-recovery_test.go`, `terminal-relaunch_test.go`, `update_test.go`, `wake_test.go`, `work-loop_test.go`, `worker-header_test.go`, `doctor-context_test.go` |
| `scripts/parity/daemon/server/loop-watchdog.ts` | `packages/orch/scripts/parity/daemon/server/loop-watchdog.ts:2` | `internal/daemon/server` | Same `internal/daemon/server` test-file set as above |
| `scripts/parity/daemon/server/question-waiters.ts` | `packages/orch/scripts/parity/daemon/server/question-waiters.ts:2` | `internal/daemon/server` | Same `internal/daemon/server` test-file set as above |
| `scripts/parity/daemon/server/status-events.ts` | `packages/orch/scripts/parity/daemon/server/status-events.ts:3` | `internal/daemon/server` | Same `internal/daemon/server` test-file set as above |
| `scripts/parity/daemon/server/wake.ts` | `packages/orch/scripts/parity/daemon/server/wake.ts:2` | `internal/daemon/server` | Same `internal/daemon/server` test-file set as above |
| `scripts/parity/pty/node-pty.ts` | `packages/orch/scripts/parity/pty/node-pty.ts:2` | `internal/pty` | `internal/pty/held-screen_test.go`, `internal/pty/node-pipes_test.go`, `internal/pty/node-pty_test.go` |
| `scripts/parity/setup/doctor-wizard.ts` | `packages/orch/scripts/parity/setup/doctor-wizard.ts:2` | `internal/setup` | `internal/setup/io_test.go`, `internal/setup/setup_test.go`, `internal/setup/skills_test.go`, `internal/setup/wizard_test.go` |
| `scripts/parity/shared/host-authorize.ts` | `packages/orch/scripts/parity/shared/host-authorize.ts:1` | `internal/shared` | `internal/shared/agent-id_test.go`, `drive-state_test.go`, `harness_test.go`, `home_test.go`, `host-authorize_test.go`, `lookup_test.go`, `plexer-env_test.go`, `plexer_test.go`, `prerequisites_test.go`, `shell-prompt_test.go`, `space_test.go`, `tiling_test.go`, `transcript_test.go`, `versions_test.go` |
| `scripts/parity/shared/lookup.ts` | `packages/orch/scripts/parity/shared/lookup.ts:1` | `internal/shared` | Same `internal/shared` test-file set as above |
| `scripts/parity/shared/prerequisites.ts` | `packages/orch/scripts/parity/shared/prerequisites.ts:2` | `internal/shared` | Same `internal/shared` test-file set as above |
| `scripts/parity/shared/shell-prompt.ts` | `packages/orch/scripts/parity/shared/shell-prompt.ts:1` | `internal/shared` | Same `internal/shared` test-file set as above |
| `scripts/parity/shared/space.ts` | `packages/orch/scripts/parity/shared/space.ts:1` | `internal/shared` | Same `internal/shared` test-file set as above |
| `scripts/parity/shared/tiling.ts` | `packages/orch/scripts/parity/shared/tiling.ts:1` | `internal/shared` | Same `internal/shared` test-file set as above |
| `scripts/parity/shared/versions.ts` | `packages/orch/scripts/parity/shared/versions.ts:1` | `internal/shared` | Same `internal/shared` test-file set as above |
| `scripts/parity/store/fixture.ts` | `packages/orch/scripts/parity/store/fixture.ts:2` | `internal/store` | `internal/store/agent-rows_test.go`, `agent-view_test.go`, `catalogue-rows_test.go`, `command-lock-rows_test.go`, `connection_test.go`, `control-outcome-rows_test.go`, `council-rows_test.go`, `doctor-rows_test.go`, `event-rows_test.go`, `extension-rows_test.go`, `grant-rows_test.go`, `handle_test.go`, `helpers_test.go`, `home-rows_test.go`, `host-rows_test.go`, `interval-rows_test.go`, `lane-rows_test.go`, `lease-rows_test.go`, `open_test.go`, `orch-pair-rows_test.go`, `outbox-rows_test.go`, `question-rows_test.go`, `read-only-rows_test.go`, `registration/session-placement_test.go`, `registration/spawn-registration_test.go`, `row-values_test.go`, `run-rows_test.go`, `seed-parity-agents_test.go`, `space-rows_test.go`, `status-rows_test.go`, `store-identity_test.go`, `task-rows_test.go`, `worker-rows_test.go` |

Pairing is from `packages/orch-go/parity.tsv`; package test file paths are the Go `_test.go` files. `internal/setup/smoke` is not the paired package for `src/setup/doctor-wizard.ts`.

## Part 2 — Go-only rows

`Go file | first doc comment line (file:line) | TypeScript module exporting the corresponding code (file:line), or none`

| Go file | First doc comment line | TypeScript module |
|---|---|---|
| `cmd/apigen/main.go` | `cmd/apigen/main.go:1` — “Command apigen writes package orchd (internal/orchd) and package wire's method types from the OpenAPI document...” | `packages/orch/src/protocol/openapi.ts: none found` |
| `cmd/orch-status/main.go` | File absent (listed in parity.tsv; no such Go file in checkout) | none |
| `internal/apigen/apigen.go` | `internal/apigen/apigen.go:1` — “Package apigen writes package orchd, the Go side of orchd's protocol, from packages/orch/protocol/openapi.json...” | `none` |
| `internal/apigen/method-types.go` | `internal/apigen/method-types.go:9` — “WireFiles returns the generated file of package wire...” | `packages/orch/src/protocol/methods.ts:1` |
| `internal/apigen/migrations.go` | `internal/apigen/migrations.go: none` (no Go doc comment at file start; first declaration is private `migrationRecord`) | `none` |
| `internal/apigen/names.go` | `internal/apigen/names.go:7` — “pascal turns a JSON name or value into an exported Go identifier...” | `none` |
| `internal/apigen/routes.go` | `internal/apigen/routes.go:9` — “route is one RPC method and the REST route that reaches it, read from one operation of paths.” | `packages/orch/src/protocol/routes.ts:1` |
| `internal/apigen/schemas.go` | `internal/apigen/schemas.go:9` — “schemasJSON is the part of the document a validator reads...” | `packages/orch/src/protocol/methods.ts:1` |
| `internal/apigen/settings-types.go` | `internal/apigen/settings-types.go:9` — “settingsFileType is the Go name of settings.json as it is written.” | `packages/orch/src/settings/schema.ts:1` |
| `internal/apigen/settings.go` | `internal/apigen/settings.go:9` — “SettingsFiles returns each generated file of package fileschema...” | `packages/orch/src/settings/schema.ts:1` |
| `internal/apigen/shapes.go` | `internal/apigen/shapes.go:9` — “shapeRules is what differs between the Go types of two sets of JSON Schemas.” | `packages/orch/src/protocol/shapes/:1` |
| `internal/apigen/store.go` | `internal/apigen/store.go: none` (no file-level Go doc comment) | `packages/orch/src/db/schema.ts:1` |
| `internal/apigen/unions.go` | `internal/apigen/unions.go: none` (no file-level Go doc comment) | `packages/orch/src/protocol/shapes/:1` |
| `internal/backends/registry/erased.go` | `internal/backends/registry/erased.go:10` — “A registered backend is generic over its own handle type...” | `none` |
| `internal/daemon/dial.go` | `internal/daemon/dial.go:1` — “Package daemon dials the orchd that holds an orch dir...” | `none` |
| `internal/daemon/server/chained.go` | `internal/daemon/server/chained.go:1` — “Package server contains daemon server helpers.” | `none` |
| `internal/daemon/server/command-names.go` | `internal/daemon/server/command-names.go:1` — “CommandNames is the name of every command orch registers...” | `packages/orch/src/commands/registry.ts:1` |
| `internal/daemon/server/doctor-context.go` | `internal/daemon/server/doctor-context.go: none` (empty file) | `none` |
| `internal/daemon/server/doctor/context.go` | `internal/daemon/server/doctor/context.go:1` — “ContextOf is what orchd runs doctor with...” | `none` |
| `internal/daemon/server/guard.go` | `internal/daemon/server/guard.go:1` — “GuardOf is this orchd's grant guard...” | `packages/orch/src/grants/registry.ts:1` |
| `internal/daemon/server/notifier-options.go` | `internal/daemon/server/notifier-options.go:1` — “NotifierOptions is what this orchd reads of its own machine to deliver a notification...” | `packages/orch/src/notify/router.ts:34` |
| `internal/daemon/server/orchd/adapters.go` | `internal/daemon/server/orchd/adapters.go:1` — “reshape turns one value into another through the JSON both carry.” | `none` |
| `internal/daemon/server/state-functions.go` | `internal/daemon/server/state-functions.go:1` — “Boot holds values computed once when orchd starts.” | `none` |
| `internal/grants/grants.go` | `internal/grants/grants.go:1` — “Package grants composes the store's grant rows into grant guards.” | `packages/orch/src/grants/registry.ts:1` |
| `internal/parity/parity.go` | `internal/parity/parity.go:1` — “Package parity is the Go half of every parity test.” | `none` |
| `internal/protocol/lines/lines.go` | `internal/protocol/lines/lines.go:1` — “Package lines provides helpers for RPC stream methods.” | `packages/orch/src/protocol/lines.ts:1` |
| `internal/protocol/wire/schemas.go` | `internal/protocol/wire/schemas.go:1` — “Schemas checks a method's params and its result as the TypeScript side's zod schemas check them.” | `packages/orch/src/protocol/methods.ts:1` |
| `internal/pty/held-screen.go` | `internal/pty/held-screen.go:1` — “noScrollback is how a snapshot capture is told to carry no scrollback row...” | `none` |
| `internal/run/run.go` | `internal/run/run.go:1` — “Package run starts a process and returns what it printed.” | `none` |
| `internal/schema/issue.go` | `internal/schema/issue.go:1` — “Issue is one problem zod reports, with its keys in zod's order.” | `packages/orch/src/protocol/shapes/json.ts:1` |
| `internal/schema/validate.go` | `internal/schema/validate.go:1` — “Package schema rejects what the TypeScript side's zod schemas reject, with the same error text.” | `packages/orch/src/protocol/methods.ts:1` |
| `internal/schema/value.go` | `internal/schema/value.go:1` — “Kind is the JSON type of a Value.” | `none` |
| `internal/settings/fileschema/fileschema.go` | `internal/settings/fileschema/fileschema.go:1` — generated/schema package comment | `packages/orch/src/settings/schema.ts:1` |
| `internal/settings/read_options.go` | `internal/settings/read_options.go:1` — “DeclaredRuntime returns the declared JS runtime for this install.” | `packages/orch/src/settings/read.ts:1` |
| `internal/store/doctor-rows.go` | `internal/store/doctor-rows.go:1` — “LeaseRow is one open lease...” | `packages/orch/src/store/lease-rows.ts:9` |
| `internal/store/presence-rows.go` | `internal/store/presence-rows.go:1` — “DeleteAgentRow deletes one agent's hub row.” | `packages/orch/src/store/agent-rows.ts:1` |
| `internal/store/write-queue.go` | `internal/store/write-queue.go:1` — “RowWrite is one queued row write.” | `packages/orch/src/store/connection.ts:52` |
| `internal/tui/prompt.go` | `internal/tui/prompt.go:1` — “the prompts TypeScript takes from @clack/prompts.” | `none` |
| `internal/commands/subcommands.go` | `internal/commands/subcommands.go:1` — “the subcommand table CmdCouncil and CmdReview run through...” | `packages/orch/src/commands/index.ts:1` |
| `internal/apigen/document.go` | `internal/apigen/document.go:1` — apigen document-generation helper | `packages/orch/src/protocol/openapi.ts:1` |
| `internal/shared/sleep.go` | `internal/shared/sleep.go:1` — context-aware sleep helper | `none` |
| `internal/shared/code-hash.go` | `internal/shared/code-hash.go:1` — code hash shared by the harness bridge and daemon client | `none` |
| `internal/daemon/server/doctor/verdict.go` | `internal/daemon/server/doctor/verdict.go:1` — skip/ok/warn/fail doctor results | `none` |
| `internal/util/copy.go` | `internal/util/copy.go:1` — tree-copy helper | `none` |

Not checked: none.
