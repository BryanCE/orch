| importing `file:line` | symbol used | declared `file:line` | kind | function reaches store, starts process, or opens file |
|---|---|---|---|---|
| `packages/orch-go/internal/setup/wizard.go:6` | `SplitThinkingSuffix` | `packages/orch-go/internal/policy/thinking.go:30` | function | no |
| `packages/orch-go/internal/setup/composition/composition.go:10` | `SplitThinkingSuffix` | `packages/orch-go/internal/policy/thinking.go:30` | function | no |
| `packages/orch-go/internal/setup/composition/composition.go:10` | `ResolveThinking` | `packages/orch-go/internal/policy/thinking.go:65` | function | no |
| `packages/orch-go/internal/setup/composition/composition.go:10` | `ThinkingResolutionInput` | `packages/orch-go/internal/policy/thinking.go:78` | type | — |
| `packages/orch-go/internal/setup/composition/composition.go:10` | `ThinkingSettings` | `packages/orch-go/internal/policy/thinking.go:85` | type | — |
| `packages/orch-go/internal/setup/composition/composition.go:10` | `ThinkingDefaults` | `packages/orch-go/internal/policy/thinking.go:89` | type | — |
| `packages/orch-go/internal/setup/composition/composition.go:10` | `ModelSpec` | `packages/orch-go/internal/policy/thinking.go:57` | function | no |
| `packages/orch-go/internal/setup/composition/composition.go:11` | `IsAllowedModel` | `packages/orch-go/internal/policy/authority/model.go:23` | function | no |
| `packages/orch-go/internal/setup/composition/composition.go:11` | `ModelNames` | `packages/orch-go/internal/policy/authority/model.go:15` | function | no |
| `packages/orch-go/internal/setup/composition/composition.go:11` | `AssertModelListed` | `packages/orch-go/internal/policy/authority/model.go:131` | function | no |
| `packages/orch-go/internal/setup/smoke/smoke.go:15` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/shared/session/tuning.go:7` | `AgentTuning` | `packages/orch-go/internal/policy/tuning.go:11` | type | — |
| `packages/orch-go/internal/shared/session/tuning.go:7` | `Tuning` | `packages/orch-go/internal/policy/tuning.go:35` | type | — |
| `packages/orch-go/internal/shared/session/tuning.go:7` | `TuningRequest` | `packages/orch-go/internal/policy/tuning.go:17` | type | — |
| `packages/orch-go/internal/shared/session/tuning.go:7` | `TuningSettingsContainer` | `packages/orch-go/internal/policy/tuning.go:25` | type | — |
| `packages/orch-go/internal/shared/session/tuning.go:7` | `TuningDefaults` | `packages/orch-go/internal/policy/tuning.go:28` | type | — |
| `packages/orch-go/internal/shared/session/tuning.go:7` | `ResolveTuning` | `packages/orch-go/internal/policy/tuning.go:41` | function | no |

`packages/orch-go/internal/setup/wizard.go`: TypeScript `packages/orch/src/setup/wizard.ts`; matching import `packages/orch/src/setup/wizard.ts:3` (`import type`: no).
`packages/orch-go/internal/setup/composition/composition.go`: TypeScript `packages/orch/src/setup/composition.ts`; matching imports `packages/orch/src/setup/composition.ts:4-5` (`import type`: no).
`packages/orch-go/internal/setup/smoke/smoke.go`: TypeScript `packages/orch/src/setup/smoke.ts`; matching import `packages/orch/src/setup/smoke.ts:6` (`import type`: no).
`packages/orch-go/internal/shared/session/tuning.go`: TypeScript `packages/orch/src/shared/tuning.ts`; matching import `packages/orch/src/shared/tuning.ts:2` (`import type`: no; `Tuning` is marked `type` in the mixed import).

Not checked: test files; setup/session files with no imports across the named edges.
