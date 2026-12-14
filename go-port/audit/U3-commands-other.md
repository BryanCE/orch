| importing file:line | symbol used | declared file:line | kind | function reaches `internal/store`, starts a process, or opens a file? |
|---|---|---|---|---|
| `packages/orch-go/internal/commands/index/council.go:57` | `CouncilStopResult` | `packages/orch-go/internal/council/stop.go:9` | type | — |
| `packages/orch-go/internal/commands/index/council.go:85` | `StopRule` | `packages/orch-go/internal/council/stop.go:130` | function | no |
| `packages/orch-go/internal/commands/index/council.go:108` | `CouncilLineup` | `packages/orch-go/internal/council/lineup.go:29` | function | no |
| `packages/orch-go/internal/commands/index/council.go:255` | `ReviewScore` | `packages/orch-go/internal/council/stop.go:17` | type | — |
| `packages/orch-go/internal/commands/index/council.go:268` | `RoundMean` | `packages/orch-go/internal/council/stop.go:50` | function | no |
| `packages/orch-go/internal/commands/queue.go:23` | `TaskRec` | `packages/orch-go/internal/queue/queue.go:22` | type | — |
| `packages/orch-go/internal/commands/queue.go:137` | `TaskOptions` | `packages/orch-go/internal/queue/queue.go:25` | type | — |
| `packages/orch-go/internal/commands/verbs/events.go:66` | `InWatcherScope` | `packages/orch-go/internal/notify/monitor.go:31` | function | no |
| `packages/orch-go/internal/commands/verbs/events.go:153` | `OnMonitor` | `packages/orch-go/internal/notify/monitor.go:56` | function | no |
| `packages/orch-go/internal/commands/verbs/events.go:469` | `RenderEventLine` | `packages/orch-go/internal/notify/monitor.go:87` | function | no |
| `packages/orch-go/internal/commands/verbs/events.go:371` | `StringSet` | `packages/orch-go/internal/presence/store.go:155` | function | no |
| `packages/orch-go/internal/commands/signer.go:83` | `GarmBinary` | `packages/orch-go/internal/grants/garm/binary.go:20` | function | no |
| `packages/orch-go/internal/commands/signer.go:88` | `RunGuard` | `packages/orch-go/internal/grants/garm/terminal.go:19` | function | yes: `packages/orch-go/internal/grants/garm/terminal.go:20` |

`packages/orch-go/internal/commands/index/council.go` ports `packages/orch/src/commands/council.ts`; matching imports: `packages/orch/src/commands/council.ts:5` (`../council/stop.ts`, value import) and `packages/orch/src/commands/council.ts:6` (`../council/lineup.ts`, value import).

`packages/orch-go/internal/commands/queue.go` ports `packages/orch/src/commands/queue.ts`; matching import: `packages/orch/src/commands/queue.ts:1` (`../queue.ts`, `import type`).

`packages/orch-go/internal/commands/verbs/events.go` ports `packages/orch/src/commands/events.ts`; matching imports: `packages/orch/src/commands/events.ts:12` (`../notify/monitor.ts`, value import); no matching TypeScript import for `internal/presence` (`StringSet` is implemented inline with native set operations).

`packages/orch-go/internal/commands/signer.go` ports `packages/orch/src/commands/signer.ts`; matching import: `packages/orch/src/commands/signer.ts:7` (`../grants/garm/terminal.ts`, value import).

Not checked: tests; other imports and symbols outside the five named package edges.
