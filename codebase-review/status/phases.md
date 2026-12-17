# Phase status

## Phase 0: a green check

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P0.1 B1 and B2 | partial | `packages/orch-go/internal/daemon/server/doctor/notify_test.go` | Verify both Windows test faults are fixed and guarded. |
| P0.2 `-race`; B31 | open | — | Add `-race` to the test command and prove or close B31. |
| P0.3 stale baseline | done | `packages/orch-go/habits-baseline.json:1-4` | None; deleted `internal/parity` entry is absent. |
| P0.4 Bryan runs `bun check` | open | `package.json:10` | Run the full check and record/fix all failures. |
| P0.5 Bryan commits | open | `codebase-review/status/git-status.txt:1` | Commit the completed Phase 0 changes. |

## Phase 1: bugs that are their own cause

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| B3 (+ floatverb) | open | — | Fix settings number formatting and guard all float-printing paths. |
| B4 | open | — | Fix the reported map-key ordering drift and add a regression test. |
| B15 | open | `packages/orch-go/internal/daemon/server/doctor/notify.go:22-25` | Fix the never-matching regexp and replace the wrong-output assertion. |
| B16 | open | — | Reject malformed outbox payloads in Go and test it. |
| B17 | open | — | Match absent-cwd JSON behavior and add a test. |
| B18 | open | — | Fix the reported cause and add a regression test. |
| B19 | open | — | Fix the reported cause and add a regression test. |
| B20 | open | — | Fix the reported cause and add a regression test. |
| B10 | open | — | Fix unknown `--with` names and test both builds. |
| B5 | open | — | Fix the reported cause and add a regression test. |
| B6 | open | — | Fix the reported cause and add a regression test. |
| B7 | open | — | Fix the reported cause and add a regression test. |
| B8 | open | — | Fix the reported cause and add a regression test. |
| B9 | open | — | Fix the reported cause and add a regression test. |
| B11 | open | — | Fix the reported cause and add a regression test. |
| B27 | open | — | Fix the reported cause and add a regression test. |
| B28 | open | — | Fix the reported cause and add a regression test. |
| B29 | open | — | Fix the reported cause and add a regression test. |
| B30 | open | — | Fix the reported cause and add a regression test. |

## Phase 2: parity at the outside

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P2.1 CLI parity | partial | `packages/orch/test/cli-parity.ts:1-24` | Expand beyond the small command list to every read-only command and every JSON form; wire into the gate and prove planted B3. |
| P2.2 RPC parity | open | — | Add a recorded/replayed case for every generated route. |
| P2.3 Delete remaining package parity tests | partial | `packages/orch-go/internal/adapters/claude_parity_test.go:1` | Three `*_parity_test.go` files remain; remove each only after its seam is covered. |

## Phase 3: shared causes

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P3.1 swallowed errors (B12-B14, B22-B26, TS twins, catch guard) | partial | `packages/orch-go/internal/daemon/server/fleet-rows.go:381-382` | Fix the remaining Go and TS cases and add the requested guard. |
| P3.2 machine facts at root | partial | `packages/orch-go/internal/machine/machine.go:1-12`; `packages/orch-go/cmd/orch/main.go:23-33` | Thread facts/context/process/file seams through all named consumers and finish both language guards. |
| P3.3 lifetimes | open | `packages/orch-go/internal/daemon/server/orchd/orchd.go:588` | Add owner/join/teardown semantics for listed Go and TS goroutines/promises and guard them. |

## Phase 4: make orch-go Go

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P4.1 Names | open | `packages/orch-go/internal/types/agent-place.go:7` | Rename `Id` types/usages and exported names to Go conventions. |
| P4.2 Mutable globals | open | — | Remove each baseline global package by package and stop generated mutable maps/slices. |
| P4.3 Files | open | — | Rename `index.go` and hyphenated files as planned. |
| P4.4 Split `internal/util` | open | — | Move helpers to owning packages and delete `util`. |
| P4.5 Split `internal/shared` | open | — | Move helpers to owning packages and delete `shared`. |
| P4.6 Dissolve `internal/types` | open | `packages/orch-go/internal/types/agent-place.go:1-7` | Move types to owning packages and replace invalid-state records; delete package. |
| P4.7 Other variant records | open | — | Replace the listed ad-hoc variant records with sealed interfaces. |
| P4.8 Optional at wire only | open | `packages/orch-go/internal/orchd/optional.go:13` | Convert Optional values at boundaries in the listed packages. |
| P4.9 Callback bags | partial | `packages/orch-go/internal/machine/machine.go:6-12` | Replace the remaining callback bags with constructors or consumer interfaces. |
| P4.10 Copied TypeScript faults | open | `packages/orch-go/internal/daemon/server/doctor/notify.go:22-25` | Review the copied-fault comments and fix or record each cause. |
| P4.11 CLI catalogue | open | `packages/orch-go/internal/orchd/cli.go:14-19` | Stop decoding the generated catalogue on repeated lookups. |

## Phase 5: owners that do too many jobs

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P5.1 RPC server split | open | `packages/orch-go/internal/daemon/server/rpc.go:1` | Separate transport, protocol, watches/subscriptions, and lifecycle owners. |
| P5.2 Spawn preparation/placement | open | `packages/orch-go/internal/daemon/server/spawn/index/index.go:1` | Consolidate per-agent placement and split the large spawn owner. |
| P5.3 Settings command (Go and TS) | open | `packages/orch-go/internal/commands/verbs/settings.go:1` | Split settings domains into focused owners in both builds. |
| P5.4 Lifecycle/lease handlers | open | `packages/orch-go/internal/daemon/server/handlers/lifecycle.go:1` | Split spawn, lease/reap, questions, and `SpawnHeadless`. |
| P5.5 Doctor runner | open | `packages/orch-go/internal/daemon/server/doctor/runner.go:130` | Make checks small, table-driven owners with explicit inputs. |
| P5.6 Settings help | open | `packages/orch-go/internal/settings/help.go:25` | Replace `declareSettings` roster function with a table. |
| P5.7 Command gate | open | `packages/orch-go/internal/policy/command-gate.go:1` | Separate shell scanning from wrapper parsing and lock matching. |
| P5.8 Long coordinators | open | `packages/orch-go/internal/commands/index/index.go:391` | Break up the named Go and TS coordinators. |
| P5.9 Duplicated projections/mappings/JSON round trips | open | `packages/orch-go/internal/commands/self.go:18-20` | Route through shared owning functions and use typed values directly. |

## Phase 6: tests

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P6.1 `export_test.go` hooks | partial | `packages/orch-go/internal/daemon/server/export_test.go:1` | Review all exported hooks and move non-seam assertions to public interfaces. |
| P6.2 Sleeps/skips | open | `packages/orch-go/internal/daemon/server/orchd/lifecycle_test.go:236` | Replace real-time sleeps and skips with events or an injected clock. |
| P6.3 TS global mocks/patches | partial | `packages/orch/test/retention.test.ts:293-326` | Remove module mocks and global fetch/clock/env patches through injected seams. |

## Phase 7: guards

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P7.1 Baselines to zero/delete | partial | `packages/orch-go/habits-baseline.json:1-4` | Other baselines and lint allowlists remain; clear them and remove modes. |
| P7.2 Add `fallow:health` to check | open | `package.json:10-11` | Add `fallow:health` to the root check script. |
| P7.3 Banned-name/qualifier guard | open | — | Add the guard for both builds. |
| P7.4 Red-run test per guard | open | — | Plant violations in temporary trees and prove red/green for every guard. |
| P7.5 Guard tools return write errors | open | — | Return/report write errors from the named tools. |

## Phase 8: repo hygiene

| item | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|
| P8.1 Untrack `orch.db` and `errors.md` | open | `orch.db` (tracked; present in checkout) | Untrack both files and add ignore rules. |
| P8.2 Choose current docs; delete stale docs | open | — | Bryan must choose current docs; then remove stale files/folders. |
| P8.3 Delete/move `xt.py` | open | `packages/orch-go/xt.py:1` | Delete or move the Python file. |

## Open and partial items in REVIEW order

P0.1, P0.2, P0.4, P0.5; B3, B4, B15, B16-B20, B10, B5-B9, B11, B27-B30; P2.1-P2.3; P3.1-P3.3; P4.1-P4.11; P5.1-P5.9; P6.1-P6.3; P7.1-P7.5; P8.1-P8.3.
