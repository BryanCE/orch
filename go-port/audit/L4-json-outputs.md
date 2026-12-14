| verb | TypeScript value (`file:line`) | Type | protocol schema or local | Go JSON printer (`file:line`) | Go construction |
|---|---|---|---|---|---|
| orchs | `packages/orch/src/commands/orchs.ts:48` | inline object | local | `packages/orch-go/internal/commands/orchs.go:94` | struct |
| result | `packages/orch/src/commands/results.ts:86-89` | `ResultEntry` mapped to inline object | local | `packages/orch-go/internal/commands/verbs/results.go:160-164` | struct |
| questions | `packages/orch/src/commands/results.ts:134-145` | inline object rows | local | `packages/orch-go/internal/commands/verbs/results.go:248-271` | struct |
| tail | `packages/orch/src/commands/results.ts:196-203` | inline object | local | `packages/orch-go/internal/commands/verbs/results.go:402-425` | struct |
| session | `packages/orch/src/commands/results.ts:229-235` | inline object | local | `packages/orch-go/internal/commands/verbs/results.go:503-525` | struct |
| pane list | `packages/orch/src/commands/panes.ts:65-68` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:92` | generated `orchd.` type (rows) |
| keys | `packages/orch/src/commands/panes.ts:106` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:347` | struct |
| peek | `packages/orch/src/commands/panes.ts:123` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:65` | struct |
| tab list | `packages/orch/src/commands/panes.ts:31-38` | `ResultOf<"tab">` tabs | protocol schema `TabResult` | `packages/orch-go/internal/commands/verbs/panes.go:188` | generated `orchd.` type (rows) |
| tab new | `packages/orch/src/commands/panes.ts:164` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:460` | struct |
| tab rename | `packages/orch/src/commands/panes.ts:175` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:499` | struct |
| tab close | `packages/orch/src/commands/panes.ts:179` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:509` | struct |
| tab focus | `packages/orch/src/commands/panes.ts:183` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:518` | struct |
| focus | `packages/orch/src/commands/panes.ts:220` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:676` | struct |
| zoom | `packages/orch/src/commands/panes.ts:240` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:676` | struct |
| move | `packages/orch/src/commands/panes.ts:273` | inline object | local | `packages/orch-go/internal/commands/verbs/panes.go:676` | struct |
| settings | `packages/orch/src/commands/settings.ts:551` | `Record<string, unknown>` | local | `packages/orch-go/internal/commands/verbs/settings.go:705` | `map[string]any` |
| settings notify list | `packages/orch/src/commands/settings.ts:337` | `NotifyEntry[]` | local | `packages/orch-go/internal/commands/verbs/settings.go:705` | generated `orchd.` type |
| space list/create/rename/delete/focus | `packages/orch/src/commands/space.ts:25-66` | inline objects / `SpaceView[]` | protocol schema `SpaceResult` | `packages/orch-go/internal/commands/verbs/space.go:35,56` | struct |
| daemon start | `packages/orch/src/commands/daemon.ts:135,155` | inline object | local | `packages/orch-go/internal/commands/daemon.go:228,276` | struct |
| daemon stop | `packages/orch/src/commands/daemon.ts:187,197` | inline object | local | `packages/orch-go/internal/commands/daemon.go:341,363` | struct |
| daemon status | `packages/orch/src/commands/daemon.ts:204,211` | inline object / `DaemonStatus` | local | `packages/orch-go/internal/commands/daemon.go:378,405` | struct / generated `orchd.` type |
| daemon reload | `packages/orch/src/commands/daemon.ts:226` | inline object | local | `packages/orch-go/internal/commands/daemon.go:434` | struct |
| doctor | `packages/orch/src/commands/doctor.ts:68` | inline object | local | `packages/orch-go/internal/commands/doctor.go:138` | struct |
| queue list/show | `packages/orch/src/commands/queue.ts:37,42` | `Task[]` / `Task` | protocol schema `QueueTask` | `packages/orch-go/internal/commands/queue.go:60,68` | generated `orchd.` type |
| queue reap | `packages/orch/src/commands/queue.ts:177` | inline object | local | `packages/orch-go/internal/commands/queue.go:308` | struct |
| queue intakes | `packages/orch/src/commands/queue.ts:198` | intake records | protocol schema `SpaceIntake` | `packages/orch-go/internal/commands/queue.go:355` | generated `orchd.` type |
| events | `packages/orch/src/commands/events.ts:136` | `EventResult[]` | protocol schema `EventsResult` | `packages/orch-go/internal/commands/verbs/events.go:240` | generated `orchd.` type |
| models | `packages/orch/src/commands/models.ts:151` | inline object | local | `packages/orch-go/internal/commands/verbs/models.go:281` | struct |
| hosts list/check/forget | `packages/orch/src/commands/host.ts:87,94,110` | `HostView[]` / `HostView` / result | protocol schema `HostView` | `packages/orch-go/internal/commands/verbs/host.go` | generated `orchd.` type / struct |
| logs | `packages/orch/src/commands/logs.ts:56` | `LogRecord[]` entries | protocol schema `LogRecord` | `packages/orch-go/internal/commands/logs.go:130` | generated `orchd.` type |
| whoami | `packages/orch/src/commands/whoami.ts:87` | inline object | local | `packages/orch-go/internal/commands/whoami.go:155` | struct |
| clean | `packages/orch/src/commands/clean.ts:86` | inline object | local | `packages/orch-go/internal/commands/clean.go:202` | struct |
| spawn | `packages/orch/src/commands/spawn/index.ts:20,60` | inline object / spawn answer | local | `packages/orch-go/internal/commands/spawn/index/index.go:36,152` | generated `orchd.` type / struct |
| lease detach/list/adopt/reap | `packages/orch/src/commands/lease.ts:26,32,50,91,105` | inline objects | local | `packages/orch-go/internal/commands/lease.go:50,74,137,255,283` | struct / generated `orchd.` type |
| lifecycle close | `packages/orch/src/commands/lifecycle/close.ts:90,129,132` | inline objects / delivery result | local | `packages/orch-go/internal/commands/lifecycle/close/close.go:138,243` | struct |
| lifecycle reset | `packages/orch/src/commands/lifecycle/reset.ts:59` | result array | local | `packages/orch-go/internal/commands/lifecycle/index.go:79` | generated `orchd.` type |
| lifecycle status | `packages/orch/src/commands/lifecycle/index.ts:32` | inline object | local | `packages/orch-go/internal/commands/lifecycle/index.go:79` | struct |
| lifecycle rename | `packages/orch/src/commands/lifecycle/rename.ts:55` | inline object | local | `packages/orch-go/internal/commands/lifecycle/rename.go:68` | struct |
| lifecycle reload | `packages/orch/src/commands/lifecycle/reload.ts:46,106` | inline object | local | `packages/orch-go/internal/commands/lifecycle/reload.go:97,199` | struct |
| control message/dispatch | `packages/orch/src/commands/delivery.ts:29-38` | `Delivery` | local | `packages/orch-go/internal/commands/` (message/dispatch handlers) | struct |
| council message/score/close | `packages/orch/src/commands/council.ts:40,149,157` | `CouncilDelivery[]` / result / inline object | local | `packages/orch-go/internal/commands/` (council handlers) | struct / generated `orchd.` type |
| review list/approve/reject | `packages/orch/src/commands/review.ts:33,62,75` | `ReviewItem[]` / inline objects | local | `packages/orch-go/internal/commands/` (review handlers) | struct |
| runs | `packages/orch/src/commands/runs.ts:63` | `Run[]` | local | `packages/orch-go/internal/commands/` (runs handler) | generated `orchd.` type |
| orchs | `packages/orch/src/commands/orchs.ts:48` | inline object | local | `packages/orch-go/internal/commands/orchs.go:94` | struct |

Not checked: exact Go source locations and constructions for control, council, review, runs, host, and any JSON-emitting verbs outside the rows above; complete enumeration of all command subverbs and branches.