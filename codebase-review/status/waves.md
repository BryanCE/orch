# Wave plans: what landed

Status uses the current source tree and supplied git snapshot. Every listed `M` path is uncommitted; `??` paths are untracked. The snapshot does not give per-file commit attribution, so an edited path is not evidence that its corresponding task is complete.

## W1
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Go number formatting (T1) | partial | uncommitted | packages/orch-go/internal/settings/display.go:41; packages/orch-go/internal/commands/verbs/panes.go:398 | Verify all named number sites and the test. |
| floatverb fmt.Sprint check (T2) | partial | uncommitted | packages/orch-go/tools/floatverb/main.go:99 | Verify fixture, test, and remaining findings. |
| status JSON absent cwd (T3) | unknown | uncommitted | packages/orch-go/internal/daemon/server/state.go:37 | Plan target fleet-rows.go was not established from available evidence; check its change and test. |
| lookup site maps (L1–L4) | partial | committed status unknown; source changes uncommitted | codebase-review/p32/go-clock-context.md:1 | Three maps exist; verify completeness and the fourth `go-stdout-exit.md` map is absent. |
| TypeScript/Go CLI smoke parity (T1) | partial | uncommitted | packages/orch/test/cli-parity.ts:18 | Plan requires `test/smoke.ts`; current observed parity file has a different name. Verify golden and executable smoke requirements. |

## W2
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| A handlers dead code/errors | partial | uncommitted | packages/orch-go/internal/daemon/server/handlers/peer.go:1 | Confirm findings removed and run required lint/build/vet/tests. |
| B daemon server dead code/errors | partial | uncommitted | packages/orch-go/internal/daemon/server/rpc.go:1 | Confirm findings removed and run required lint/build/vet/tests. |
| C settings/setup/services dead code/errors | partial | uncommitted | packages/orch-go/internal/settings/display.go:1 | Confirm findings removed and run required lint/build/vet/tests. |
| D commands/backends/store dead code/errors | partial | uncommitted | packages/orch-go/internal/commands/spawn/up.go:1 | Confirm findings removed and run required lint/build/vet/tests. |
| E remaining package dead code/errors | partial | uncommitted | packages/orch-go/internal/worktrees/repository.go:1 | Confirm findings removed and run required lint/build/vet/tests. |

## W3
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Go services/root environment map and CLI output conversion (G1–G4, T1–T5, V1–V7) | partial | uncommitted | packages/orch-go/internal/commands/exit.go:7; packages/orch-go/internal/services/services.go:26 | Verify all package signatures/callers and tests; global output/exit removal is not evidenced as complete. |

## W4
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Go daemon machine facts root (E1–E3) | partial | uncommitted | packages/orch-go/internal/daemon/server/orchd/orchd.go:253 | Confirm every daemon/backend env and hostname read uses facts, and verify. |

## W5
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Go contexts (C1–C5, C5b) | partial | uncommitted | packages/orch-go/internal/daemon/server/waiters_test.go:88 | Internal tests still use Background as expected; audit production call sites and verify. |

## W6
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Go clock injection (K1–K2) | partial | uncommitted | packages/orch-go/internal/daemon/server/waiters_test.go:88 | Tests inject clocks at some sites; verify every named production call and caller. |

## W7
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Go root machine facts/services (R1–R2) | partial | uncommitted | packages/orch-go/internal/services/services.go:26 | Verify command and smoke clock/environment wiring plus all roots. |

## W8
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| TypeScript services/machine, environment injection (TS1–TS5) | partial | uncommitted | packages/orch/src/commands/index.ts:209; packages/orch/src/host.ts:49 | Several direct `process.env` reads remain; finish the listed TS files and verify. |

## W9
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Go env service propagation (G1–G4) | partial | uncommitted | packages/orch-go/internal/services/services.go:26 | Go services now receive facts; confirm DaemonClient and every listed command use them. |
| TypeScript env site map (lookup/parity) | partial | committed status unknown; lookup file present | codebase-review/p32/ts-facts.md:1 | Verify map against final source and its required counts. |

## W10
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| TypeScript clock injection (D1–D4, D1b) | partial | uncommitted | packages/orch/src/queue.ts:70; packages/orch/src/backends/registration.ts:37 | Bare clock reads remain; complete the named areas and verify. |

## W11
| task | status | committed or uncommitted | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| Last Go environment/clock/process sites (X1–X3) | partial | uncommitted | packages/orch-go/internal/daemon/server/orchd/orchd.go:253 | Audit all named sites, then run build, vet, and tests. |

## Uncommitted files not explained by a wave task

- `packages/orch-go/internal/hosts/hoststest/` (untracked)
- `packages/orch-go/internal/machine/machinetest/` (untracked)
- `packages/orch/machine-allowed.json` (untracked)
- `packages/orch/machine-baseline.json` (untracked)
- `packages/orch/scripts/check-machine.ts` (untracked)

These appear to be machine-test/check artifacts; none of the listed wave task sections explicitly names them. The status snapshot also marks `codebase-review/status/` untracked; it is the assigned report output, not a source task file.
