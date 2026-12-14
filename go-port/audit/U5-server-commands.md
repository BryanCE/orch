| importing `file:line` | symbol used | declared `file:line` | kind | function reaches store, starts process, or opens file |
|---|---|---|---|---|
| `packages/orch-go/internal/daemon/server/command-names.go:3` | `commands.Commands` | `packages/orch-go/internal/commands/registry.go:455` | variable | — |
| `packages/orch-go/internal/daemon/server/fleet-rows.go:8` | `commands.FirstNonEmptyText` | `packages/orch-go/internal/commands/target.go:13` | function | no |
| `packages/orch-go/internal/daemon/server/fleet-rows.go:8` | `status.DisplayStatusState` | `packages/orch-go/internal/commands/status/options.go:221` | function | no |
| `packages/orch-go/internal/daemon/server/work-loop.go:15` | `commands.WriteDelivery` | `packages/orch-go/internal/commands/delivery.go:57` | function | no |
| `packages/orch-go/internal/daemon/server/work-loop.go:15` | `commands.Delivery` | `packages/orch-go/internal/commands/delivery.go:13` | type | — |
| `packages/orch-go/internal/daemon/server/work-loop.go:15` | `commands.DisplayName` | `packages/orch-go/internal/commands/resolve.go:25` | function | no |
| `packages/orch-go/internal/daemon/server/work-loop.go:15` | `commands.DeliveryAction` | `packages/orch-go/internal/commands/delivery.go:22` | type | — |
| `packages/orch-go/internal/daemon/server/work-loop.go:15` | `commands.DeliveryOptions` | `packages/orch-go/internal/commands/delivery.go:38` | type | — |

`packages/orch-go/internal/daemon/server/command-names.go`: Go-only; no TypeScript port or matching TypeScript import (`packages/orch-go/parity.tsv:553`).
`packages/orch-go/internal/daemon/server/fleet-rows.go`: TypeScript port `packages/orch/src/daemon/server/fleet-rows.ts` (`packages/orch-go/parity.tsv:210`); matching imports `packages/orch/src/daemon/server/fleet-rows.ts:4` and `:7`; neither is `import type`.
`packages/orch-go/internal/daemon/server/work-loop.go`: TypeScript port `packages/orch/src/daemon/server/work-loop.ts` (`packages/orch-go/parity.tsv:291`); matching imports `packages/orch/src/daemon/server/work-loop.ts:6` and `:7`; neither is `import type`.

Other Go files under `packages/orch-go/internal/daemon/` importing `internal/commands`, `internal/tui` or `internal/cli`: none.

Not checked: none.
