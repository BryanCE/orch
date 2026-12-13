Port one TypeScript file of packages/orch/src to Go, whole, in one pass. The section names the file.

Read first: go-port/W4.md, go-port/W8.md, go-port/W9.md. `go-port/layout.tsv` gives the Go package and file of every source file. A dependency's Go name is its TypeScript name in PascalCase, in the package that table names.

Write the Go file, its `_test.go` beside it, and for its pure functions a parity script at packages/orch/scripts/parity/<same path>.ts.
- Port every declaration of the file, top to bottom. Never stop partway, never split the work, never leave a stub.
- A Go dependency that does not exist yet: call it by the name above anyway and list it in the report. Never ask a question: decide as the TypeScript does.
- Run `gofmt -w` on the Go files you wrote. Run nothing else: no go vet, no go test, no oxlint, no tsc, no bun.
- Edit only the files of this task.
Report: one line. "done: <files>; missing: <names, or none>".

## backends/herdr/hud.ts
Source: packages/orch/src/backends/herdr/hud.ts, 220 lines. Go file: packages/orch-go/internal/backends/herdr/hud.go, package herdr.
## settings/shell/edit.ts
Source: packages/orch/src/settings/shell/edit.ts, 217 lines. Go file: packages/orch-go/internal/settings/shell/edit.go, package shell.
## agent/read.ts
Source: packages/orch/src/agent/read.ts, 211 lines. Go file: packages/orch-go/internal/agent/read.go, package agent.
## daemon/server/doctor/backends.ts
Source: packages/orch/src/daemon/server/doctor/backends.ts, 202 lines. Go file: packages/orch-go/internal/daemon/server/doctor/backends.go, package doctor.
## settings/append-system.ts
Source: packages/orch/src/settings/append-system.ts, 182 lines. Go file: packages/orch-go/internal/settings/append-system.go, package settings.
## settings/shell/sinks.ts
Source: packages/orch/src/settings/shell/sinks.ts, 181 lines. Go file: packages/orch-go/internal/settings/shell/sinks.go, package shell.
## commands/attach.ts
Source: packages/orch/src/commands/attach.ts, 181 lines. Go file: packages/orch-go/internal/commands/attach.go, package commands.
## entities/lifecycle.ts
Source: packages/orch/src/entities/lifecycle.ts, 171 lines. Go file: packages/orch-go/internal/entities/lifecycle.go, package entities.
## daemon/server/spawn/viewers.ts
Source: packages/orch/src/daemon/server/spawn/viewers.ts, 171 lines. Go file: packages/orch-go/internal/daemon/server/spawn/viewers.go, package spawn.
## commands/council.ts
Source: packages/orch/src/commands/council.ts, 168 lines. Go file: packages/orch-go/internal/commands/index/council.go, package index.
## notify/sinks.ts
Source: packages/orch/src/notify/sinks.ts, 159 lines. Go file: packages/orch-go/internal/notify/sinks.go, package notify.
## daemon/server/status-events.ts
Source: packages/orch/src/daemon/server/status-events.ts, 158 lines. Go file: packages/orch-go/internal/daemon/server/status-events.go, package server.
## control/close-attempt.ts
Source: packages/orch/src/control/close-attempt.ts, 157 lines. Go file: packages/orch-go/internal/control/links/close-attempt.go, package links.
## commands/status/live.ts
Source: packages/orch/src/commands/status/live.ts, 157 lines. Go file: packages/orch-go/internal/commands/status/live.go, package status.
## daemon/server/handlers/restart-form.ts
Source: packages/orch/src/daemon/server/handlers/restart-form.ts, 157 lines. Go file: packages/orch-go/internal/daemon/server/handlers/restart-form.go, package handlers.
## commands/models.ts
Source: packages/orch/src/commands/models.ts, 153 lines. Go file: packages/orch-go/internal/commands/verbs/models.go, package verbs.
## daemon/server/handlers/drive.ts
Source: packages/orch/src/daemon/server/handlers/drive.ts, 147 lines. Go file: packages/orch-go/internal/daemon/server/handlers/drive.go, package handlers.
## entities/close-targets.ts
Source: packages/orch/src/entities/close-targets.ts, 144 lines. Go file: packages/orch-go/internal/entities/close-targets.go, package entities.
## daemon/server/spawn/plan.ts
Source: packages/orch/src/daemon/server/spawn/plan.ts, 144 lines. Go file: packages/orch-go/internal/daemon/server/spawn/plan.go, package spawn.
## daemon/server/doctor/settings-file.ts
Source: packages/orch/src/daemon/server/doctor/settings-file.ts, 143 lines. Go file: packages/orch-go/internal/daemon/server/doctor/settings-file.go, package doctor.
## daemon/server/handlers/review.ts
Source: packages/orch/src/daemon/server/handlers/review.ts, 141 lines. Go file: packages/orch-go/internal/daemon/server/handlers/review.go, package handlers.
## commands/lifecycle/close.ts
Source: packages/orch/src/commands/lifecycle/close.ts, 140 lines. Go file: packages/orch-go/internal/commands/lifecycle/close/close.go, package close.
## settings/project.ts
Source: packages/orch/src/settings/project.ts, 139 lines. Go file: packages/orch-go/internal/settings/project.go, package settings.
## daemon/server/handlers/settings.ts
Source: packages/orch/src/daemon/server/handlers/settings.ts, 136 lines. Go file: packages/orch-go/internal/daemon/server/handlers/settings.go, package handlers.
## daemon/server/host-events.ts
Source: packages/orch/src/daemon/server/host-events.ts, 134 lines. Go file: packages/orch-go/internal/daemon/server/host-events.go, package server.
## commands/grant.ts
Source: packages/orch/src/commands/grant.ts, 130 lines. Go file: packages/orch-go/internal/commands/grant.go, package commands.
## daemon/server/session-registry.ts
Source: packages/orch/src/daemon/server/session-registry.ts, 126 lines. Go file: packages/orch-go/internal/daemon/server/session-registry.go, package server.
## adapters/opencode.ts
Source: packages/orch/src/adapters/opencode.ts, 124 lines. Go file: packages/orch-go/internal/adapters/opencode.go, package adapters.
## entities/resolve.ts
Source: packages/orch/src/entities/resolve.ts, 123 lines. Go file: packages/orch-go/internal/entities/resolve.go, package entities.
## commands/review.ts
Source: packages/orch/src/commands/review.ts, 123 lines. Go file: packages/orch-go/internal/commands/index/review.go, package index.
## daemon/server/handlers/pane.ts
Source: packages/orch/src/daemon/server/handlers/pane.ts, 120 lines. Go file: packages/orch-go/internal/daemon/server/handlers/pane.go, package handlers.
## daemon/server/tabs.ts
Source: packages/orch/src/daemon/server/tabs.ts, 120 lines. Go file: packages/orch-go/internal/daemon/server/tabs/tabs.go, package tabs.
## commands/lifecycle/reload.ts
Source: packages/orch/src/commands/lifecycle/reload.ts, 118 lines. Go file: packages/orch-go/internal/commands/lifecycle/reload.go, package lifecycle.
## daemon/server/handlers/host.ts
Source: packages/orch/src/daemon/server/handlers/host.ts, 117 lines. Go file: packages/orch-go/internal/daemon/server/handlers/host.go, package handlers.
## notify/router.ts
Source: packages/orch/src/notify/router.ts, 114 lines. Go file: packages/orch-go/internal/notify/router.go, package notify.
## daemon/server/doctor/declared-vs-reality.ts
Source: packages/orch/src/daemon/server/doctor/declared-vs-reality.ts, 112 lines. Go file: packages/orch-go/internal/daemon/server/doctor/declared-vs-reality.go, package doctor.
## daemon/server/handlers/screen.ts
Source: packages/orch/src/daemon/server/handlers/screen.ts, 111 lines. Go file: packages/orch-go/internal/daemon/server/handlers/screen.go, package handlers.
## settings/manager.ts
Source: packages/orch/src/settings/manager.ts, 110 lines. Go file: packages/orch-go/internal/settings/manager.go, package settings.
## commands/lease.ts
Source: packages/orch/src/commands/lease.ts, 109 lines. Go file: packages/orch-go/internal/commands/lease.go, package commands.
## daemon/server/spawn/models.ts
Source: packages/orch/src/daemon/server/spawn/models.ts, 109 lines. Go file: packages/orch-go/internal/daemon/server/spawn/admission/models.go, package admission.
## settings/schema-tree.ts
Source: packages/orch/src/settings/schema-tree.ts, 108 lines. Go file: packages/orch-go/internal/settings/schema-tree.go, package settings.
## backends/orca/hud.ts
Source: packages/orch/src/backends/orca/hud.ts, 107 lines. Go file: packages/orch-go/internal/backends/orca/hud.go, package orca.
## daemon/server/handlers/grant.ts
Source: packages/orch/src/daemon/server/handlers/grant.ts, 106 lines. Go file: packages/orch-go/internal/daemon/server/handlers/grant.go, package handlers.
## commands/lifecycle/rename.ts
Source: packages/orch/src/commands/lifecycle/rename.ts, 106 lines. Go file: packages/orch-go/internal/commands/lifecycle/rename.go, package lifecycle.
## daemon/server/handlers/grant-linked.ts
Source: packages/orch/src/daemon/server/handlers/grant-linked.ts, 105 lines. Go file: packages/orch-go/internal/daemon/server/handlers/grant-linked.go, package handlers.
## daemon/server/launch-policy.ts
Source: packages/orch/src/daemon/server/launch-policy.ts, 102 lines. Go file: packages/orch-go/internal/daemon/server/launch/launch-policy.go, package launch.
## daemon/server/events.ts
Source: packages/orch/src/daemon/server/events.ts, 101 lines. Go file: packages/orch-go/internal/daemon/server/events.go, package server.
## commands/status/fetch.ts
Source: packages/orch/src/commands/status/fetch.ts, 99 lines. Go file: packages/orch-go/internal/commands/status/fetch.go, package status.
## daemon/server/doctor/notify.ts
Source: packages/orch/src/daemon/server/doctor/notify.ts, 97 lines. Go file: packages/orch-go/internal/daemon/server/doctor/notify.go, package doctor.
## setup/smoke.ts
Source: packages/orch/src/setup/smoke.ts, 97 lines. Go file: packages/orch-go/internal/setup/smoke/smoke.go, package smoke.
## daemon/server/handlers/space.ts
Source: packages/orch/src/daemon/server/handlers/space.ts, 95 lines. Go file: packages/orch-go/internal/daemon/server/handlers/space.go, package handlers.
## commands/settings-session.ts
Source: packages/orch/src/commands/settings-session.ts, 94 lines. Go file: packages/orch-go/internal/commands/settings-session.go, package commands.
## daemon/server/handlers/command-lock.ts
Source: packages/orch/src/daemon/server/handlers/command-lock.ts, 93 lines. Go file: packages/orch-go/internal/daemon/server/handlers/command-lock.go, package handlers.
## commands/space.ts
Source: packages/orch/src/commands/space.ts, 92 lines. Go file: packages/orch-go/internal/commands/verbs/space.go, package verbs.
## commands/clean.ts
Source: packages/orch/src/commands/clean.ts, 91 lines. Go file: packages/orch-go/internal/commands/clean.go, package commands.
## commands/spawn/index.ts
Source: packages/orch/src/commands/spawn/index.ts, 91 lines. Go file: packages/orch-go/internal/commands/spawn/index/index.go, package index.
## commands/whoami.ts
Source: packages/orch/src/commands/whoami.ts, 89 lines. Go file: packages/orch-go/internal/commands/whoami.go, package commands.
## settings/shell/ask.ts
Source: packages/orch/src/settings/shell/ask.ts, 88 lines. Go file: packages/orch-go/internal/settings/shell/ask.go, package shell.
## daemon/server/retention.ts
Source: packages/orch/src/daemon/server/retention.ts, 88 lines. Go file: packages/orch-go/internal/daemon/server/retention.go, package server.
## daemon/server/mail.ts
Source: packages/orch/src/daemon/server/mail.ts, 87 lines. Go file: packages/orch-go/internal/daemon/server/mail.go, package server.
## daemon/server/handlers/status.ts
Source: packages/orch/src/daemon/server/handlers/status.ts, 86 lines. Go file: packages/orch-go/internal/daemon/server/handlers/status.go, package handlers.
## commands/spawn/models.ts
Source: packages/orch/src/commands/spawn/models.ts, 84 lines. Go file: packages/orch-go/internal/commands/spawn/models.go, package spawn.
## settings/unknown-keys.ts
Source: packages/orch/src/settings/unknown-keys.ts, 82 lines. Go file: packages/orch-go/internal/settings/unknown-keys.go, package settings.
## agent/harness-bridge.ts
Source: packages/orch/src/agent/harness-bridge.ts, 82 lines. Go file: packages/orch-go/internal/agent/harness-bridge.go, package agent.
## commands/orchs.ts
Source: packages/orch/src/commands/orchs.ts, 80 lines. Go file: packages/orch-go/internal/commands/orchs.go, package commands.
## notify/monitor.ts
Source: packages/orch/src/notify/monitor.ts, 79 lines. Go file: packages/orch-go/internal/notify/monitor.go, package notify.
## commands/doctor.ts
Source: packages/orch/src/commands/doctor.ts, 78 lines. Go file: packages/orch-go/internal/commands/doctor.go, package commands.
## settings/shell/compaction.ts
Source: packages/orch/src/settings/shell/compaction.ts, 77 lines. Go file: packages/orch-go/internal/settings/shell/compaction.go, package shell.
## daemon/server/terminal-relaunch.ts
Source: packages/orch/src/daemon/server/terminal-relaunch.ts, 77 lines. Go file: packages/orch-go/internal/daemon/server/terminal-relaunch.go, package server.
## settings/shell/repair-screen.ts
Source: packages/orch/src/settings/shell/repair-screen.ts, 75 lines. Go file: packages/orch-go/internal/settings/shell/repair-screen.go, package shell.
## daemon/server/handlers/machine.ts
Source: packages/orch/src/daemon/server/handlers/machine.ts, 75 lines. Go file: packages/orch-go/internal/daemon/server/handlers/machine.go, package handlers.
## commands/resolve.ts
Source: packages/orch/src/commands/resolve.ts, 74 lines. Go file: packages/orch-go/internal/commands/resolve.go, package commands.
## adapters/opencode-driver.ts
Source: packages/orch/src/adapters/opencode-driver.ts, 71 lines. Go file: packages/orch-go/internal/adapters/opencode-driver.go, package adapters.
## backends/registry.ts
Source: packages/orch/src/backends/registry.ts, 70 lines. Go file: packages/orch-go/internal/backends/registry/registry.go, package registry.
## commands/lock.ts
Source: packages/orch/src/commands/lock.ts, 70 lines. Go file: packages/orch-go/internal/commands/lock.go, package commands.
## commands/runs.ts
Source: packages/orch/src/commands/runs.ts, 69 lines. Go file: packages/orch-go/internal/commands/runs.go, package commands.
## commands/lifecycle/index.ts
Source: packages/orch/src/commands/lifecycle/index.ts, 69 lines. Go file: packages/orch-go/internal/commands/lifecycle/index.go, package lifecycle.
## daemon/server/handlers/tool-gate.ts
Source: packages/orch/src/daemon/server/handlers/tool-gate.ts, 67 lines. Go file: packages/orch-go/internal/daemon/server/handlers/tool-gate.go, package handlers.
## commands/status/index.ts
Source: packages/orch/src/commands/status/index.ts, 66 lines. Go file: packages/orch-go/internal/commands/status/index.go, package status.
## settings/edits.ts
Source: packages/orch/src/settings/edits.ts, 65 lines. Go file: packages/orch-go/internal/settings/edits.go, package settings.
## daemon/server/handlers/fleet.ts
Source: packages/orch/src/daemon/server/handlers/fleet.ts, 65 lines. Go file: packages/orch-go/internal/daemon/server/handlers/fleet.go, package handlers.
## daemon/server/handlers/host-add.ts
Source: packages/orch/src/daemon/server/handlers/host-add.ts, 65 lines. Go file: packages/orch-go/internal/daemon/server/handlers/host-add.go, package handlers.
## daemon/server/acp-driver.ts
Source: packages/orch/src/daemon/server/acp-driver.ts, 63 lines. Go file: packages/orch-go/internal/daemon/server/acp-driver.go, package server.
## commands/signer.ts
Source: packages/orch/src/commands/signer.ts, 63 lines. Go file: packages/orch-go/internal/commands/signer.go, package commands.
## daemon/server/fleet-status.ts
Source: packages/orch/src/daemon/server/fleet-status.ts, 63 lines. Go file: packages/orch-go/internal/daemon/server/fleet-status.go, package server.
## commands/logs.ts
Source: packages/orch/src/commands/logs.ts, 62 lines. Go file: packages/orch-go/internal/commands/logs.go, package commands.
## commands/lifecycle/reset.ts
Source: packages/orch/src/commands/lifecycle/reset.ts, 62 lines. Go file: packages/orch-go/internal/commands/lifecycle/reset.go, package lifecycle.
## daemon/server/handlers/peer.ts
Source: packages/orch/src/daemon/server/handlers/peer.ts, 61 lines. Go file: packages/orch-go/internal/daemon/server/handlers/peer.go, package handlers.
## settings/defects.ts
Source: packages/orch/src/settings/defects.ts, 57 lines. Go file: packages/orch-go/internal/settings/defects.go, package settings.
## daemon/server/home.ts
Source: packages/orch/src/daemon/server/home.ts, 57 lines. Go file: packages/orch-go/internal/daemon/server/home.go, package server.
## backends/hud.ts
Source: packages/orch/src/backends/hud.ts, 57 lines. Go file: packages/orch-go/internal/backends/registry/hud.go, package registry.
## daemon/server/handlers/harness.ts
Source: packages/orch/src/daemon/server/handlers/harness.ts, 56 lines. Go file: packages/orch-go/internal/daemon/server/handlers/harness.go, package handlers.
## daemon/server/handlers/resolve.ts
Source: packages/orch/src/daemon/server/handlers/resolve.ts, 56 lines. Go file: packages/orch-go/internal/daemon/server/handlers/resolve.go, package handlers.
## daemon/server/replay.ts
Source: packages/orch/src/daemon/server/replay.ts, 56 lines. Go file: packages/orch-go/internal/daemon/server/replay.go, package server.
## daemon/server/handlers/grant-signer.ts
Source: packages/orch/src/daemon/server/handlers/grant-signer.ts, 52 lines. Go file: packages/orch-go/internal/daemon/server/handlers/grant-signer.go, package handlers.
## daemon/client/serve.ts
Source: packages/orch/src/daemon/client/serve.ts, 51 lines. Go file: packages/orch-go/internal/daemon/client/serve.go, package client.
## entities/census.ts
Source: packages/orch/src/entities/census.ts, 51 lines. Go file: packages/orch-go/internal/entities/census.go, package entities.
## daemon/server/pane-painter.ts
Source: packages/orch/src/daemon/server/pane-painter.ts, 51 lines. Go file: packages/orch-go/internal/daemon/server/pane-painter.go, package server.
## adapters/registry.ts
Source: packages/orch/src/adapters/registry.ts, 51 lines. Go file: packages/orch-go/internal/adapters/registry.go, package adapters.
## grants/orch/index.ts
Source: packages/orch/src/grants/orch/index.ts, 50 lines. Go file: packages/orch-go/internal/grants/orch/index.go, package orch.
## grants/registry.ts
Source: packages/orch/src/grants/registry.ts, 49 lines. Go file: packages/orch-go/internal/grants/registry/registry.go, package registry.
## commands/update.ts
Source: packages/orch/src/commands/update.ts, 49 lines. Go file: packages/orch-go/internal/commands/update.go, package commands.
## settings/shell/prompt.ts
Source: packages/orch/src/settings/shell/prompt.ts, 48 lines. Go file: packages/orch-go/internal/settings/shell/prompt.go, package shell.
## daemon/server/result-delivery.ts
Source: packages/orch/src/daemon/server/result-delivery.ts, 48 lines. Go file: packages/orch-go/internal/daemon/server/result-delivery.go, package server.
## settings/shell/signer.ts
Source: packages/orch/src/settings/shell/signer.ts, 47 lines. Go file: packages/orch-go/internal/settings/shell/signer.go, package shell.
## commands/self.ts
Source: packages/orch/src/commands/self.ts, 41 lines. Go file: packages/orch-go/internal/commands/self.go, package commands.
## daemon/server/held-ending.ts
Source: packages/orch/src/daemon/server/held-ending.ts, 39 lines. Go file: packages/orch-go/internal/daemon/server/held-ending.go, package server.
## services.ts
Source: packages/orch/src/services.ts, 38 lines. Go file: packages/orch-go/internal/services/services.go, package services.
## daemon/server/handlers/wait.ts
Source: packages/orch/src/daemon/server/handlers/wait.ts, 36 lines. Go file: packages/orch-go/internal/daemon/server/handlers/wait.go, package handlers.
## settings/shell/index.ts
Source: packages/orch/src/settings/shell/index.ts, 35 lines. Go file: packages/orch-go/internal/settings/shell/index.go, package shell.
## daemon/server/handlers/adopt.ts
Source: packages/orch/src/daemon/server/handlers/adopt.ts, 32 lines. Go file: packages/orch-go/internal/daemon/server/handlers/adopt.go, package handlers.
## daemon/server/doctor/models.ts
Source: packages/orch/src/daemon/server/doctor/models.ts, 30 lines. Go file: packages/orch-go/internal/daemon/server/doctor/models.go, package doctor.
## commands/machine.ts
Source: packages/orch/src/commands/machine.ts, 29 lines. Go file: packages/orch-go/internal/commands/machine.go, package commands.
## daemon/server/doctor/grant-signing.ts
Source: packages/orch/src/daemon/server/doctor/grant-signing.ts, 28 lines. Go file: packages/orch-go/internal/daemon/server/doctor/grant-signing.go, package doctor.
## settings/auto-repair.ts
Source: packages/orch/src/settings/auto-repair.ts, 27 lines. Go file: packages/orch-go/internal/settings/auto-repair.go, package settings.
## grants/store.ts
Source: packages/orch/src/grants/store.ts, 26 lines. Go file: packages/orch-go/internal/grants/store.go, package grants.
## commands/agent-read.ts
Source: packages/orch/src/commands/agent-read.ts, 25 lines. Go file: packages/orch-go/internal/commands/agent-read.go, package commands.
## settings/shell/save.ts
Source: packages/orch/src/settings/shell/save.ts, 24 lines. Go file: packages/orch-go/internal/settings/shell/save.go, package shell.
## daemon/server/worker-header.ts
Source: packages/orch/src/daemon/server/worker-header.ts, 23 lines. Go file: packages/orch-go/internal/daemon/server/worker-header.go, package server.
## daemon/server/acp-probe.ts
Source: packages/orch/src/daemon/server/acp-probe.ts, 21 lines. Go file: packages/orch-go/internal/daemon/server/acp-probe.go, package server.
## daemon/client/report-session.ts
Source: packages/orch/src/daemon/client/report-session.ts, 21 lines. Go file: packages/orch-go/internal/daemon/client/report-session.go, package client.
## daemon/server/handlers/owned.ts
Source: packages/orch/src/daemon/server/handlers/owned.ts, 20 lines. Go file: packages/orch-go/internal/daemon/server/handlers/owned.go, package handlers.
## settings/shell/models.ts
Source: packages/orch/src/settings/shell/models.ts, 18 lines. Go file: packages/orch-go/internal/settings/shell/models.go, package shell.
## daemon/server/handlers/close.ts
Source: packages/orch/src/daemon/server/handlers/close.ts, 16 lines. Go file: packages/orch-go/internal/daemon/server/handlers/close.go, package handlers.
## settings/shell/lineup.ts
Source: packages/orch/src/settings/shell/lineup.ts, 15 lines. Go file: packages/orch-go/internal/settings/shell/lineup.go, package shell.
## commands/status/verb.ts
Source: packages/orch/src/commands/status/verb.ts, 13 lines. Go file: packages/orch-go/internal/commands/status/verb.go, package status.
## commands/fleet.ts
Source: packages/orch/src/commands/fleet.ts, 12 lines. Go file: packages/orch-go/internal/commands/fleet.go, package commands.
