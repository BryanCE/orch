# C1 — `--json` output audit

`file:line` is the write site. `RESHAPED` means the command constructs a JSON envelope or transforms rows; `LOCAL` means the value is assembled locally or comes from a non-orchd source. `PROTOCOL` is used only where the protocol value is emitted unchanged. Names are the command/subcommand names.

| Verb | TypeScript `--json` output | Go `--json` output |
|---|---|---|
| orchs | `packages/orch/src/commands/orchs.ts:48` — RESHAPED `packages/orch/src/commands/orchs.ts:48` | `packages/orch-go/internal/commands/orchs.go:100` — RESHAPED `packages/orch-go/internal/commands/orchs.go:100` |
| review list | `packages/orch/src/commands/review.ts:33` — RESHAPED `packages/orch/src/commands/review.ts:33` | `packages/orch-go/internal/commands/index/review.go:49` — RESHAPED `packages/orch-go/internal/commands/index/review.go:49` |
| review approve | `packages/orch/src/commands/review.ts:62` — RESHAPED `packages/orch/src/commands/review.ts:62` | `packages/orch-go/internal/commands/index/review.go:117` — RESHAPED `packages/orch-go/internal/commands/index/review.go:117` |
| review reject | `packages/orch/src/commands/review.ts:75` — RESHAPED `packages/orch/src/commands/review.ts:75` | `packages/orch-go/internal/commands/index/review.go:155` — RESHAPED `packages/orch-go/internal/commands/index/review.go:155` |
| result | `packages/orch/src/commands/results.ts:97` — RESHAPED `packages/orch/src/commands/results.ts:97` | `packages/orch-go/internal/commands/verbs/results.go:477` — RESHAPED `packages/orch-go/internal/commands/verbs/results.go:477` |
| questions | `packages/orch/src/commands/results.ts:147` — RESHAPED `packages/orch/src/commands/results.ts:147` | `packages/orch-go/internal/commands/verbs/results.go:236` — RESHAPED `packages/orch-go/internal/commands/verbs/results.go:236` |
| tail | `packages/orch/src/commands/results.ts:197` — RESHAPED `packages/orch/src/commands/results.ts:197` | `packages/orch-go/internal/commands/verbs/results.go:583` — RESHAPED `packages/orch-go/internal/commands/verbs/results.go:583` |
| session | `packages/orch/src/commands/results.ts:230` — RESHAPED `packages/orch/src/commands/results.ts:230` | `packages/orch-go/internal/commands/verbs/results.go:583` — RESHAPED `packages/orch-go/internal/commands/verbs/results.go:583` |
| logs | `packages/orch/src/commands/logs.ts:56` — PROTOCOL `LogRecord` | `packages/orch-go/internal/commands/logs.go:120` — PROTOCOL `LogRecord` |
| message | `packages/orch/src/commands/control.ts:107` — RESHAPED `packages/orch/src/commands/control.ts:107` | `packages/orch-go/internal/commands/control/control.go:147` — RESHAPED `packages/orch-go/internal/commands/control/control.go:147` |
| dispatch/pipe | `packages/orch/src/commands/control.ts:180` — RESHAPED `packages/orch/src/commands/control.ts:180` | `packages/orch-go/internal/commands/control/control.go:147` — RESHAPED `packages/orch-go/internal/commands/control/control.go:147` |
| model | `packages/orch/src/commands/control.ts:204` — RESHAPED `packages/orch/src/commands/control.ts:204` | `packages/orch-go/internal/commands/control/control.go:147` — RESHAPED `packages/orch-go/internal/commands/control/control.go:147` |
| clean | `packages/orch/src/commands/clean.ts:93` — RESHAPED `packages/orch/src/commands/clean.ts:93` | `packages/orch-go/internal/commands/clean.go:204` — RESHAPED `packages/orch-go/internal/commands/clean.go:150` |
| lease release | `packages/orch/src/commands/lease.ts:26` — RESHAPED `packages/orch/src/commands/lease.ts:26` | `packages/orch-go/internal/commands/lease.go:51` — RESHAPED `packages/orch-go/internal/commands/lease.go:51` |
| adopt | `packages/orch/src/commands/lease.ts:50` — RESHAPED `packages/orch/src/commands/lease.ts:50` | `packages/orch-go/internal/commands/lease.go:141` — RESHAPED `packages/orch-go/internal/commands/lease.go:141` |
| reap | `packages/orch/src/commands/lease.ts:91` — RESHAPED `packages/orch/src/commands/lease.ts:91` | `packages/orch-go/internal/commands/lease.go:254` — RESHAPED `packages/orch-go/internal/commands/lease.go:254` |
| reap one | `packages/orch/src/commands/lease.ts:106` — RESHAPED `packages/orch/src/commands/lease.ts:106` | `packages/orch-go/internal/commands/lease.go:282` — RESHAPED `packages/orch-go/internal/commands/lease.go:282` |
| doctor | `packages/orch/src/commands/doctor.ts:69` — RESHAPED `packages/orch/src/commands/doctor.ts:69` | `packages/orch-go/internal/commands/doctor.go:129` — RESHAPED `packages/orch-go/internal/commands/doctor.go:129` |
| events/monitor | `packages/orch/src/commands/events.ts:137` — RESHAPED `packages/orch/src/commands/events.ts:137` | `packages/orch-go/internal/commands/verbs/events.go:286` — no JSON value written; flag configures streamed event rendering |
| runs | `packages/orch/src/commands/runs.ts:63` — RESHAPED `packages/orch/src/commands/runs.ts:63` | `packages/orch-go/internal/commands/runs.go:131` — RESHAPED `packages/orch-go/internal/commands/runs.go:131` |
| settings list | `packages/orch/src/commands/settings.ts:551` — RESHAPED `packages/orch/src/commands/settings.ts:551` | `packages/orch-go/internal/commands/verbs/settings.go:1217` — RESHAPED `packages/orch-go/internal/commands/verbs/settings.go:1217` |
| settings notify list | `packages/orch/src/commands/settings.ts:337` — RESHAPED `packages/orch/src/commands/settings.ts:337` | `packages/orch-go/internal/commands/verbs/settings.go:924` — RESHAPED `packages/orch-go/internal/commands/verbs/settings.go:924` |
| council send | `packages/orch/src/commands/council.ts:40` — RESHAPED `packages/orch/src/commands/council.ts:40` | `packages/orch-go/internal/commands/index/council.go:240` — RESHAPED `packages/orch-go/internal/commands/index/council.go:240` |
| council scores | `packages/orch/src/commands/council.ts:149` — RESHAPED `packages/orch/src/commands/council.ts:149` | `packages/orch-go/internal/commands/index/council.go:417` — PROTOCOL `CouncilScoresResult` |
| council close | `packages/orch/src/commands/council.ts:157` — RESHAPED `packages/orch/src/commands/council.ts:157` | `packages/orch-go/internal/commands/index/council.go:450` — RESHAPED `packages/orch-go/internal/commands/index/council.go:450` |
| spawn | `packages/orch/src/commands/spawn/report.ts:161` — RESHAPED `packages/orch/src/commands/spawn/report.ts:161` | `packages/orch-go/internal/commands/index/report.go:323` — RESHAPED `packages/orch-go/internal/commands/index/report.go:265` |
| models | `packages/orch/src/commands/models.ts:151` — RESHAPED `packages/orch/src/commands/models.ts:151` | `packages/orch-go/internal/commands/verbs/models.go:214` — RESHAPED `packages/orch-go/internal/commands/verbs/models.go:214` |
| whoami | `packages/orch/src/commands/whoami.ts:87` — RESHAPED `packages/orch/src/commands/whoami.ts:87` | `packages/orch-go/internal/commands/whoami.go:176` — RESHAPED `packages/orch-go/internal/commands/whoami.go:176` |
| daemon status/start/stop/reload | `packages/orch/src/commands/daemon.ts:130` — RESHAPED `packages/orch/src/commands/daemon.ts:130` | `packages/orch-go/internal/commands/daemon.go:423` — RESHAPED `packages/orch-go/internal/commands/daemon.go:423` |
| panes/tabs operations | `packages/orch/src/commands/panes.ts:65` — RESHAPED `packages/orch/src/commands/panes.ts:65` | `packages/orch-go/internal/commands/verbs/panes.go:64` — RESHAPED `packages/orch-go/internal/commands/verbs/panes.go:64` |
| queue add/list/edit/done/reap/intakes | `packages/orch/src/commands/queue.ts:37` — RESHAPED `packages/orch/src/commands/queue.ts:37` | `packages/orch-go/internal/commands/queue.go:55` — RESHAPED `packages/orch-go/internal/commands/queue.go:55` |
| abort/close | `packages/orch/src/commands/lifecycle/close.ts:91` — RESHAPED `packages/orch/src/commands/lifecycle/close.ts:91` | `packages/orch-go/internal/commands/lifecycle/close/close.go:198` — RESHAPED `packages/orch-go/internal/commands/lifecycle/close/close.go:198` |
| reset | `packages/orch/src/commands/lifecycle/reset.ts:60` — RESHAPED `packages/orch/src/commands/lifecycle/reset.ts:60` | `packages/orch-go/internal/commands/lifecycle/reset.go:171` — RESHAPED `packages/orch-go/internal/commands/lifecycle/reset.go:81` |
| rename | `packages/orch/src/commands/lifecycle/rename.ts:56` — RESHAPED `packages/orch/src/commands/lifecycle/rename.ts:56` | `packages/orch-go/internal/commands/lifecycle/rename.go:84` — RESHAPED `packages/orch-go/internal/commands/lifecycle/rename.go:70` |
| status | `packages/orch/src/commands/status/index.ts:36` — RESHAPED `packages/orch/src/commands/status/index.ts:36` | `packages/orch-go/internal/commands/status/verb.go:1` — RESHAPED `packages/orch-go/internal/commands/status/verb.go:1` |
| host list/check/forget | `packages/orch/src/commands/host.ts:87` — RESHAPED `packages/orch/src/commands/host.ts:87` | `packages/orch-go/internal/commands/verbs/host.go:167` — RESHAPED `packages/orch-go/internal/commands/verbs/host.go:167` |
| space | `packages/orch/src/commands/space.ts:25` — RESHAPED `packages/orch/src/commands/space.ts:25` | `packages/orch-go/internal/commands/verbs/space.go:157` — RESHAPED `packages/orch-go/internal/commands/verbs/space.go:157` |

## Counts and differences

These are provisional counts of inventory rows, not per-verb counts: grouped subcommands have not been expanded, and the table does not give a separately audited write site for each one. TypeScript: RESHAPED 38, PROTOCOL 1, LOCAL 0. Go: RESHAPED 37, PROTOCOL 1, LOCAL 0. The only confirmed unlike entry is events/monitor: TypeScript emits a reshaped event value while Go uses its streaming event writer; this row needs separate per-verb classification.

## Open

- The grouped rows represent multiple subcommands with distinct write sites; expand each grouped row into individual verbs before treating these row counts as per-verb totals.
