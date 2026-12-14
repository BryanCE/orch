| Verb | Code | Condition | TypeScript `file:line` | Go `file:line` |
|---|---:|---|---|---|
| any command | 1 | command handler fails or refuses | `packages/orch/src/commands/index.ts:132` | `packages/orch-go/internal/commands/index/index.go:153` |
| unknown command | 1 | no handler matches the command | `packages/orch/src/commands/index.ts:237` | `packages/orch-go/internal/commands/index.go:358` |
| lock | child code; 127 if child cannot start; 128+signal or 1 fallback | shell command exits or cannot start | `packages/orch/src/commands/lock.ts:64` (plus `:49`) | `packages/orch-go/internal/commands/index/index.go:191`; `packages/orch-go/internal/commands/lock.go:112-130` |
| daemon | foreground child code | runs orchd in foreground | `packages/orch/src/commands/daemon.ts:147` | `packages/orch-go/internal/commands/daemon.go:263` |
| daemon status | 1 | daemon is down or unreachable | `packages/orch/src/commands/daemon.ts:205` | `packages/orch-go/internal/commands/daemon.go:385` |
| result | 1 | multiple results include a missing result | `packages/orch/src/commands/results.ts:103` | `packages/orch-go/internal/commands/verbs/results.go:174` |
| update | 1 | doctor still reports failures after update | `packages/orch/src/commands/update.ts:46` | `packages/orch-go/internal/commands/update.go:84` |
| live status | 0 | live view completes normally | `packages/orch/src/commands/status/live.ts:145` | `packages/orch-go/internal/commands/status/live.go:272` |
| close / kill | 1 | at least one requested target did not close | `packages/orch/src/commands/lifecycle/close.ts:94` | `packages/orch-go/internal/commands/lifecycle/close/close.go:149` |
| reset / new | 1 | model re-pin warns after session clear | `packages/orch/src/commands/lifecycle/reset.ts:57` | `packages/orch-go/internal/commands/lifecycle/reset.go:172` |
| doctor | 1 | any check has fail status | `packages/orch/src/commands/doctor.ts:16` | `packages/orch-go/internal/commands/doctor.go:32` |
| notify test | 1 | no sinks are configured | `packages/orch/src/commands/events.ts:131` | `packages/orch-go/internal/commands/verbs/events.go:231` |
| notify test | 1 | any notification test fails | `packages/orch/src/commands/events.ts:138` | `packages/orch-go/internal/commands/verbs/events.go:252` |
| message | 1 | every target was refused | `packages/orch/src/commands/control.ts:180` | `packages/orch-go/internal/commands/control/control.go:327` |
| dispatch | 1 | model pinning produces warnings | `packages/orch/src/commands/control.ts:295` | `packages/orch-go/internal/commands/control/control.go:578` |
| reload | 1 | not all requested agents reload | `packages/orch/src/commands/lifecycle/reload.ts:56` | `packages/orch-go/internal/commands/lifecycle/reload.go:118` |
| restart | 1 | not all requested agents restart | `packages/orch/src/commands/lifecycle/reload.ts:109` | `packages/orch-go/internal/commands/lifecycle/reload.go:211` |
| setup | 1 | setup integration has gaps | `packages/orch/src/commands/setup.ts:182` | `packages/orch-go/internal/commands/index/setup.go:362` |
| original command after setup | 1 | setup wizard left composition unrecorded | `packages/orch/src/commands/setup.ts:269` | `packages/orch-go/internal/commands/index/setup.go:539` |
| spawn | 1 | one or more spawned agents never come up | `packages/orch/src/commands/spawn/report.ts:73` | `packages/orch-go/internal/commands/spawn/index/report.go:118` |
| spawn | 1 | fewer agents placed than requested | `packages/orch/src/commands/spawn/report.ts:83` | `packages/orch-go/internal/commands/spawn/index/report.go:135` |
| spawn | 1 | daemon control plane is unreachable | `packages/orch/src/commands/spawn/report.ts:134` | `packages/orch-go/internal/commands/spawn/index/report.go:221` |
| startup | 1 | CLI startup fails before command dispatch | no match in `packages/orch/bin` | `packages/orch-go/cmd/orch/main.go:45` — Go-only |

Not checked: exit-code behavior outside the requested TypeScript and Go directories; Go `main.go:40` only forwards the already-selected code.
