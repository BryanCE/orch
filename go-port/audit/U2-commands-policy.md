| importing `file:line` | symbol used | declaration `file:line` | kind | body/callee reaches store, starts process, or opens file |
|---|---|---|---|---|
| `internal/commands/control/control.go:18` | `ModelSpec` | `internal/policy/thinking.go:57` | function | no |
| `internal/commands/control/control.go:18` | `Tuning` | `internal/policy/tuning.go:35` | type | — |
| `internal/commands/control/control.go:18` | `NoTuning` | `internal/policy/tuning.go:8` | variable | — |
| `internal/commands/control/control.go:18` | `AgentTuning` | `internal/policy/tuning.go:11` | type | — |
| `internal/commands/control/control.go:18` | `HeldLocksEnv` | `internal/policy/command-gate.go:??` | constant | — |
| `internal/commands/control/control.go:19` | `WorkerPlace` | `internal/policy/authority/spawner.go:15` | type | — |
| `internal/commands/control/control.go:19` | `WorkerHeaderContextOf` | `internal/policy/authority/spawner.go:22` | function | no |
| `internal/commands/grant.go:14` | `RenderGrantRequest` | `internal/policy/grant-sentence.go:27` | function | no |
| `internal/commands/lock.go:17` | `HeldLocksEnv` | `internal/policy/command-gate.go:??` | constant | — |
| `internal/commands/lock.go:17` | `HeldPatterns` | `internal/policy/command-gate.go:??` | function | no |
| `internal/commands/registry.go:10` | `Term` | `internal/policy/vocabulary.go:7` | function | no |
| `internal/commands/spawn/index/report.go:17` | `MaySpawnBelow` | `internal/policy/authority/spawner.go:12` | function | no |
| `internal/commands/spawn/models.go:10` | `ModelSpec` | `internal/policy/thinking.go:57` | function | no |
| `internal/commands/spawn/names.go:9` | `AssertValidAgentName` | `internal/policy/name.go:15` | function | no |
| `internal/commands/status/index.go:11` | `AvailableMemoryMb` | `internal/policy/memory.go:14` | function | yes, `/proc/meminfo` opened (`internal/policy/memory.go:14`) |
| `internal/commands/status/index.go:11` | `FleetCapacity` | `internal/policy/capacity.go:??` | type | — |
| `internal/commands/status/index.go:11` | `FormatCapacityLine` | `internal/policy/capacity.go:??` | function | no |
| `internal/commands/status/index.go:11` | `FormatMemoryLine` | `internal/policy/memory.go:39` | function | no |
| `internal/commands/status/options.go:13` | `Term` | `internal/policy/vocabulary.go:7` | function | no |
| `internal/commands/status/table.go:11` | `ModelShort` | `internal/policy/thinking.go:49` | function | no |
| `internal/commands/verbs/events.go:25` | `CallerScopeChoice` | `internal/policy/scope.go:26` | type | — |
| `internal/commands/verbs/events.go:25` | `ResolvedCallerScope` | `internal/policy/scope.go:35` | type | — |
| `internal/commands/verbs/events.go:25` | `AgentScopeInput` | `internal/policy/scope.go:4` | type | — |
| `internal/commands/verbs/events.go:25` | `AgentInScope` | `internal/policy/scope.go:23` | function | no |
| `internal/commands/verbs/events.go:25` | `AgentInMineScope` | `internal/policy/scope.go:12` | function | no |
| `internal/commands/verbs/events.go:25` | `CallerScopeAny` | `internal/policy/scope.go:28` | constant | — |
| `internal/commands/verbs/events.go:25` | `CallerScopeAuto` | `internal/policy/scope.go:28` | constant | — |
| `internal/commands/verbs/events.go:25` | `ResolveCallerScopeOf` | `internal/policy/scope.go:41` | function | no |
| `internal/commands/verbs/models.go:14` | `TuningSettingsContainer` | `internal/policy/tuning.go:25` | type | — |
| `internal/commands/verbs/models.go:14` | `TuningDefaults` | `internal/policy/tuning.go:28` | type | — |
| `internal/commands/verbs/models.go:14` | `TuningRequest` | `internal/policy/tuning.go:17` | type | — |
| `internal/commands/verbs/models.go:14` | `ResolveTuning` | `internal/policy/tuning.go:41` | function | no |
| `internal/commands/verbs/settings.go:18` | `GuardSettingRefusal` | `internal/policy/agent-settings.go:19` | function | no |
| `internal/commands/verbs/settings.go:18` | `AgentSettingsInput` | `internal/policy/agent-settings.go:33` | type | — |
| `internal/commands/verbs/settings.go:18` | `AgentSettings` | `internal/policy/agent-settings.go:28` | type | — |
| `internal/commands/verbs/settings.go:18` | `WritableSettingsKey` | `internal/policy/agent-settings.go:10` | constant | — |
| `internal/commands/verbs/settings.go:18` | `AllowAgentSetting` | `internal/policy/agent-settings.go:61` | function | no |
| `internal/commands/verbs/settings.go:18` | `DisallowAgentSetting` | `internal/policy/agent-settings.go:72` | function | no |
| `internal/commands/verbs/settings.go:18` | `AgentMayWriteSetting` | `internal/policy/agent-settings.go:38` | function | no |
| `internal/commands/verbs/settings.go:18` | `IsThinkingLevel` | `internal/policy/thinking.go:10` | function | no |
| `internal/commands/whoami.go:15` | `RoleOf` | `internal/policy/vocabulary.go:10` | function | no |
| `internal/commands/whoami.go:15` | `Term` | `internal/policy/vocabulary.go:7` | function | no |

Importing TypeScript ports and matching imports (`import type` status):
- `internal/commands/control/control.go`: `src/commands/control.ts` — matching import `packages/orch/src/commands/control.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/grant.go`: `src/commands/grant.ts` — matching import `packages/orch/src/commands/grant.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/lock.go`: `src/commands/lock.ts` — matching import `packages/orch/src/commands/lock.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/registry.go`: `src/commands/registry.ts` — matching import `packages/orch/src/commands/registry.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/spawn/index/report.go`: `src/commands/spawn/report.ts` — matching import `packages/orch/src/commands/spawn/report.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/spawn/models.go`: `src/commands/spawn/models.ts` — matching import `packages/orch/src/commands/spawn/models.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/spawn/names.go`: `src/commands/spawn/names.ts` — matching import `packages/orch/src/commands/spawn/names.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/status/index.go`: `src/commands/status/index.ts` — matching import `packages/orch/src/commands/status/index.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/status/options.go`: `src/commands/status/options.ts` — matching import `packages/orch/src/commands/status/options.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/status/table.go`: `src/commands/status/table.ts` — matching import `packages/orch/src/commands/status/table.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/verbs/events.go`: `src/commands/events.ts` — matching import `packages/orch/src/commands/events.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/verbs/models.go`: `src/commands/models.ts` — matching import `packages/orch/src/commands/models.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/verbs/settings.go`: `src/commands/settings.ts` — matching import `packages/orch/src/commands/settings.ts` (not checked; no TypeScript import line confirmed).
- `internal/commands/whoami.go`: `src/commands/whoami.ts` — matching import `packages/orch/src/commands/whoami.ts` (not checked; no TypeScript import line confirmed).

Not checked: exact policy declarations marked `??`; `internal/commands/control/control.go` and `internal/commands/spawn/index/report.go` also import `internal/policy/authority`, and authority is listed above; TypeScript imports and `import type` status; test files.