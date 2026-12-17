# Waves W3–W7 named-site status

## W3-p32-go.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| T1 commands a–g | `packages/orch-go/internal/commands/agent-read.go:27` | done | — |
| T1 commands a–g | `packages/orch-go/internal/commands/attach.go:142` | done | — |
| T1 commands a–g | `packages/orch-go/internal/commands/clean.go:154` | done | — |
| T1 commands a–g | `packages/orch-go/internal/commands/daemon.go:409` | done | — |
| T1 commands a–g | `packages/orch-go/internal/commands/doctor.go:119` | done | — |
| T1 commands a–g | `packages/orch-go/internal/commands/fleet.go:18` | done | — |
| T1 commands a–g | `packages/orch-go/internal/commands/grant.go:250` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/lease.go:32` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/lock.go:185` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/logs.go:110` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/machine.go:36` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/orchs.go:94` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/plan-sections.go:1` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/prompt-file.go:33` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/queue.go:419` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/registry.go:1` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/resolve.go:45` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/runs.go:109` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/selection.go:16` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/self.go:48` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/settings-session.go:96` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/signals.go:1` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/signer.go:126` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/subcommands.go:16` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/target.go:11` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/update.go:16` | done | — |
| T2 commands l–w | `packages/orch-go/internal/commands/whoami.go:166` | done | — |
| V1 events | `packages/orch-go/internal/commands/verbs/events.go:174`; `verbs/export_test.go:1` | done | — |
| V2 host | `packages/orch-go/internal/commands/verbs/host.go:538`; `verbs/export_test.go:1` | done | — |
| V3 models | `packages/orch-go/internal/commands/verbs/models.go:208`; `verbs/export_test.go:1` | done | — |
| V4 panes | `packages/orch-go/internal/commands/verbs/panes.go:111`; `panes_test.go:1`; `verbs/export_test.go:1` | done | — |
| V5 results | `packages/orch-go/internal/commands/verbs/results.go:201`; `results_test.go:94`; `verbs/export_test.go:1` | done | — |
| V6 settings | `packages/orch-go/internal/commands/verbs/settings.go:1287`; `settings_test.go:1`; `verbs/export_test.go:1` | done | — |
| V7 space | `packages/orch-go/internal/commands/verbs/space.go:156`; `space_test.go:1`; `verbs/export_test.go:1` | done | — |

Named command and verb entry points take `out`; the targeted package has no remaining `commands.Stdout` / `commands.ExitCode` references. `daemon.go` retains the globals as required by this task. (The unrelated `internal/commands/index/index.go` has its own receiver `c.Stdout`.)

## W3-p32-verbs.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| V1 events | `packages/orch-go/internal/commands/verbs/events.go:174` | done | — |
| V2 host | `packages/orch-go/internal/commands/verbs/host.go:538` | done | — |
| V3 models | `packages/orch-go/internal/commands/verbs/models.go:208` | done | — |
| V4 panes | `packages/orch-go/internal/commands/verbs/panes.go:111` | done | — |
| V5 results | `packages/orch-go/internal/commands/verbs/results.go:201` | done | — |
| V6 settings | `packages/orch-go/internal/commands/verbs/settings.go:1287` | done | — |
| V7 space | `packages/orch-go/internal/commands/verbs/space.go:156` | done | — |

## W4-p32-env.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| E1 root facts | `packages/orch-go/cmd/orchd/main.go:23` | done | — |
| E1 root facts | `packages/orch-go/internal/daemon/server/orchd/orchd.go:253, 376` | done | — |
| E1 root facts | `packages/orch-go/internal/daemon/server/state.go:36–41` | done | — |
| E1 root facts | `packages/orch-go/internal/daemon/server/orchd/lifecycle_test.go:93` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/guard.go:14` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/rpc.go:1281` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/ownership.go:48` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/handlers/table/table.go:707` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/handlers/tool-gate.go:1` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/handlers/host-add.go:84, 93, 157` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/doctor/context.go:20, 41` | done | — |
| E2 daemon reads | `packages/orch-go/internal/daemon/server/doctor/runner.go:376` | done | — |
| E2 remaining doctor environment use | `packages/orch-go/internal/daemon/server/doctor/notify.go:38, 96, 181, 185` | not done | Replace each `os.Getenv` argument with the environment getter from the doctor context/services. |
| E3 backend env | `packages/orch-go/internal/backends/registry/registry.go:139, 154` | done | — |
| E3 backend env | `packages/orch-go/internal/backends/process.go:127, 130` | done | — |
| E3 backend env | `packages/orch-go/internal/backends/headless/index.go:268` | done | — |
| E3 backend env | `packages/orch-go/internal/backends/held/index.go:297` | done | — |
| E3 backend env | `packages/orch-go/internal/backends/herdr/hud.go:82` | done | — |

## W5-p32-ctx-env.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| C1 agent context calls | `packages/orch-go/internal/agent/tools.go:1`; `presence.go:1`; `peer-tools.go:1`; `daemon-client.go:1` | done | — |
| C2 daemon context calls | `packages/orch-go/internal/daemon/server/session-agents.go:1`; `spawn/plan.go:1`; `spawn/placement.go:1`; `orchd/orchd.go:1`; `held-ending.go:1`; `handlers/write.go:1`; `handlers/host.go:1`; `events.go:1`; `doctor/notify.go:1`; `servertest/servertest.go:1` | done | — |
| C3 settings/setup/presence context calls | `packages/orch-go/internal/settings/registry.go:1`; `auto-repair.go:1`; `setup/io.go:1`; `presence/store.go:1` | done | — |

No `context.Background()` or `context.TODO()` remains in the listed production sites; remaining matches are in tests or command roots.

## W5-p32-ctx-retry.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| C5b context calls and interfaces | `packages/orch-go/internal/adapters/opencode-session.go:1`; `opencode-server.go:1`; `claude.go:1`; `claude-version.go:1`; `internal/backends/process.go:1`; `orca/index.go:1`; `herdr/hud.go:1` | done | — |

No background/TODO context calls remain in the listed production files.

## W7-p32-root-go.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| R2 command clock | `packages/orch-go/internal/commands/daemon.go:120, 150, 192, 383, 424, 430` | done | — |
| R2 smoke clock | `packages/orch-go/internal/setup/smoke/smoke.go:1` | done | — |

The command daemon uses `services.Now` or passes `now`; smoke steps use `services.Now` and contain no `time.Now` call.

## Site counts

Counts below count named files/sites, not individual call expressions.

| wave file | done | not done |
|---|---:|---:|
| W3-p32-go.md | 34 | 0 |
| W3-p32-verbs.md | 7 | 0 |
| W4-p32-env.md | 17 | 1 |
| W5-p32-ctx-env.md | 18 | 0 |
| W5-p32-ctx-retry.md | 7 | 0 |
| W7-p32-root-go.md | 2 | 0 |
