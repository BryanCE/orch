Port one TypeScript file of packages/orch/src to Go, whole, in one pass. The section names the file.

Read first: go-port/W4.md, go-port/W8.md, go-port/W9.md. `go-port/layout.tsv` gives the Go package and file of every source file. A dependency's Go name is its TypeScript name in PascalCase, in the package that table names.

Write the Go file, its `_test.go` beside it, and for its pure functions a parity script at packages/orch/scripts/parity/<same path>.ts.
- Port every declaration of the file, top to bottom. Never stop partway, never split the work, never leave a stub.
- A Go dependency that does not exist yet: call it by the name above anyway and list it in the report. Never ask a question: decide as the TypeScript does.
- Run `gofmt -w` on the Go files you wrote. Run nothing else: no go vet, no go test, no oxlint, no tsc, no bun.
- Edit only the files of this task.
Report: one line. "done: <files>; missing: <names, or none>".

## finish adapters/claude.ts
Source: packages/orch/src/adapters/claude.ts, 581 lines. Go file: packages/orch-go/internal/adapters/claude.go, package adapters. The Go file exists and is partial: read both, then add every declaration the Go file lacks, through the `ClaudeAdapter` type, which sets `Harness` on the `types.AgentAdapter` it declares.
## finish agent/tools.ts
Source: packages/orch/src/agent/tools.ts, 450 lines. Go file: packages/orch-go/internal/agent/tools.go, package agent. The Go file exists and is partial: read both, then add every `harness.on(...)` handler and helper the Go file lacks.
## finish the adapters' base methods
`types.HarnessRole` in packages/orch-go/internal/types/adapter.go is the five methods every TypeScript adapter has. In packages/orch-go/internal/adapters, make `PiAdapter` (pi.go), `CodexAdapter` (codex.go) and `OmpAdapter` (omp.go) implement it as their TypeScript does in packages/orch/src/adapters/, and set `Harness` in the `types.AgentAdapter` each declares. An adapter that reads the store for its state or result takes its reader in its constructor.
## daemon/server/rpc.ts
Source: packages/orch/src/daemon/server/rpc.ts, 701 lines. Go file: packages/orch-go/internal/daemon/server/rpc.go, package server.
## commands/settings.ts
Source: packages/orch/src/commands/settings.ts, 697 lines. Go file: packages/orch-go/internal/commands/verbs/settings.go, package verbs.
## commands/registry.ts
Source: packages/orch/src/commands/registry.ts, 564 lines. Go file: packages/orch-go/internal/commands/registry.go, package commands.
## daemon/server/spawn/index.ts
Source: packages/orch/src/daemon/server/spawn/index.ts, 496 lines. Go file: packages/orch-go/internal/daemon/server/spawn/index/index.go, package index.
## backends/herdr/index.ts
Source: packages/orch/src/backends/herdr/index.ts, 480 lines. Go file: packages/orch-go/internal/backends/herdr/index.go, package herdr.
## daemon/server/handlers/write.ts
Source: packages/orch/src/daemon/server/handlers/write.ts, 419 lines. Go file: packages/orch-go/internal/daemon/server/handlers/write.go, package handlers.
## daemon/server/handlers/lifecycle.ts
Source: packages/orch/src/daemon/server/handlers/lifecycle.ts, 413 lines. Go file: packages/orch-go/internal/daemon/server/handlers/lifecycle.go, package handlers.
## backends/tmux/index.ts
Source: packages/orch/src/backends/tmux/index.ts, 374 lines. Go file: packages/orch-go/internal/backends/tmux/index.go, package tmux.
## settings/registry.ts
Source: packages/orch/src/settings/registry.ts, 372 lines. Go file: packages/orch-go/internal/settings/registry.go, package settings.
## commands/events.ts
Source: packages/orch/src/commands/events.ts, 370 lines. Go file: packages/orch-go/internal/commands/verbs/events.go, package verbs.
## commands/control.ts
Source: packages/orch/src/commands/control.ts, 362 lines. Go file: packages/orch-go/internal/commands/control/control.go, package control.
## daemon/server/session-agents.ts
Source: packages/orch/src/daemon/server/session-agents.ts, 340 lines. Go file: packages/orch-go/internal/daemon/server/session-agents.go, package server.
## daemon/server/setup.ts
Source: packages/orch/src/daemon/server/setup.ts, 339 lines. Go file: packages/orch-go/internal/daemon/server/launch/setup.go, package launch.
## setup/composition.ts
Source: packages/orch/src/setup/composition.ts, 331 lines. Go file: packages/orch-go/internal/setup/composition/composition.go, package composition.
## daemon/server/handlers/lease.ts
Source: packages/orch/src/daemon/server/handlers/lease.ts, 327 lines. Go file: packages/orch-go/internal/daemon/server/handlers/lease.go, package handlers.
## settings/write.ts
Source: packages/orch/src/settings/write.ts, 325 lines. Go file: packages/orch-go/internal/settings/write.go, package settings.
## daemon/server/work-loop.ts
Source: packages/orch/src/daemon/server/work-loop.ts, 324 lines. Go file: packages/orch-go/internal/daemon/server/work-loop.go, package server.
## backends/orca/index.ts
Source: packages/orch/src/backends/orca/index.ts, 318 lines. Go file: packages/orch-go/internal/backends/orca/index.go, package orca.
## daemon/server/spawn/placement.ts
Source: packages/orch/src/daemon/server/spawn/placement.ts, 317 lines. Go file: packages/orch-go/internal/daemon/server/spawn/placement.go, package spawn.
## daemon/server/orchd.ts
Source: packages/orch/src/daemon/server/orchd.ts, 303 lines. Go file: packages/orch-go/internal/daemon/server/orchd/orchd.go, package orchd.
## daemon/client/rpc.ts
Source: packages/orch/src/daemon/client/rpc.ts, 290 lines. Go file: packages/orch-go/internal/daemon/client/rpc.go, package client.
## daemon/server/handlers/table.ts
Source: packages/orch/src/daemon/server/handlers/table.ts, 283 lines. Go file: packages/orch-go/internal/daemon/server/handlers/table/table.go, package table.
## control/dispatch.ts
Source: packages/orch/src/control/dispatch.ts, 279 lines. Go file: packages/orch-go/internal/control/dispatch/dispatch.go, package dispatch.
## commands/panes.ts
Source: packages/orch/src/commands/panes.ts, 276 lines. Go file: packages/orch-go/internal/commands/verbs/panes.go, package verbs.
## daemon/server/council.ts
Source: packages/orch/src/daemon/server/council.ts, 276 lines. Go file: packages/orch-go/internal/daemon/server/council/council.go, package council.
## commands/setup.ts
Source: packages/orch/src/commands/setup.ts, 274 lines. Go file: packages/orch-go/internal/commands/index/setup.go, package index.
## backends/headless/index.ts
Source: packages/orch/src/backends/headless/index.ts, 273 lines. Go file: packages/orch-go/internal/backends/headless/index.go, package headless.
## commands/host.ts
Source: packages/orch/src/commands/host.ts, 269 lines. Go file: packages/orch-go/internal/commands/verbs/host.go, package verbs.
## daemon/server/handlers/relaunch.ts
Source: packages/orch/src/daemon/server/handlers/relaunch.ts, 266 lines. Go file: packages/orch-go/internal/daemon/server/handlers/relaunch.go, package handlers.
## commands/results.ts
Source: packages/orch/src/commands/results.ts, 260 lines. Go file: packages/orch-go/internal/commands/verbs/results.go, package verbs.
## daemon/server/status-report.ts
Source: packages/orch/src/daemon/server/status-report.ts, 255 lines. Go file: packages/orch-go/internal/daemon/server/status-report.go, package server.
## commands/daemon.ts
Source: packages/orch/src/commands/daemon.ts, 254 lines. Go file: packages/orch-go/internal/commands/daemon.go, package commands.
## daemon/server/doctor/runner.ts
Source: packages/orch/src/daemon/server/doctor/runner.ts, 253 lines. Go file: packages/orch-go/internal/daemon/server/doctor/runner.go, package doctor.
## commands/spawn/flags.ts
Source: packages/orch/src/commands/spawn/flags.ts, 251 lines. Go file: packages/orch-go/internal/commands/spawn/flags.go, package spawn.
## settings/shell/state.ts
Source: packages/orch/src/settings/shell/state.ts, 249 lines. Go file: packages/orch-go/internal/settings/shell/state.go, package shell.
## backends/held/index.ts
Source: packages/orch/src/backends/held/index.ts, 243 lines. Go file: packages/orch-go/internal/backends/held/index.go, package held.
## daemon/client/reach.ts
Source: packages/orch/src/daemon/client/reach.ts, 243 lines. Go file: packages/orch-go/internal/daemon/client/reach.go, package client.
## daemon/server/fleet-rows.ts
Source: packages/orch/src/daemon/server/fleet-rows.ts, 243 lines. Go file: packages/orch-go/internal/daemon/server/fleet-rows.go, package server.
## commands/index.ts
Source: packages/orch/src/commands/index.ts, 243 lines. Go file: packages/orch-go/internal/commands/index/index.go, package index.
## commands/spawn/report.ts
Source: packages/orch/src/commands/spawn/report.ts, 235 lines. Go file: packages/orch-go/internal/commands/spawn/index/report.go, package index.
## daemon/server/spawn/admission.ts
Source: packages/orch/src/daemon/server/spawn/admission.ts, 231 lines. Go file: packages/orch-go/internal/daemon/server/spawn/admission/admission.go, package admission.
## commands/status/options.ts
Source: packages/orch/src/commands/status/options.ts, 228 lines. Go file: packages/orch-go/internal/commands/status/options.go, package status.
## entities/inventory.ts
Source: packages/orch/src/entities/inventory.ts, 227 lines. Go file: packages/orch-go/internal/entities/inventory.go, package entities.
## commands/queue.ts
Source: packages/orch/src/commands/queue.ts, 227 lines. Go file: packages/orch-go/internal/commands/queue.go, package commands.
