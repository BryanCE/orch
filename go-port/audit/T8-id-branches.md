# T8: Code that branches on a harness or plexer id

| Location | ID | Kind |
|---|---|---|
| `packages/orch/src/types/adapter.ts:15` | pi, omp, claude, codex, opencode | registry entry |
| `packages/orch-go/internal/types/adapter.go:13` | pi, omp, claude, codex, opencode | registry entry |
| `packages/orch/src/types/backend.ts:268` | herdr, tmux, orca | registry entry |
| `packages/orch/src/types/backend.ts:272` | headless | registry entry |
| `packages/orch/src/types/plexer.ts:29` | headless | registry/type discriminator |
| `packages/orch-go/internal/types/backend.go:341-344` | herdr, tmux, orca, headless | registry entry |
| `packages/orch/src/bridge-bundles/metadata.ts:6-7` | pi, omp | registry entry mapping shipped bundles to source dirs |
| `packages/orch-go/internal/bridge-bundles/metadata.go:11` | pi, omp | registry entry mapping shipped bundles to source dirs |
| `packages/orch-go/internal/settings/schema.go:41` | herdr, tmux, orca | settings/schema registry |
| `packages/orch-go/internal/settings/schema.go:47` | herdr, tmux, orca | settings/schema registry |
| `packages/orch/src/setup/notifiers.ts:356` | herdr, tmux, orca | registry lookup (via `PLEXER_IDS`) |
| `packages/orch-go/internal/setup/notifiers.go:72` | herdr, tmux, orca | behavior branch |
| `packages/orch/src/commands/status/table.ts:14` | headless | help/message string (detached-environment label) |
| `packages/orch-go/internal/commands/status/table.go:14` | headless | help/message string (detached-environment label) |
| `packages/orch/src/setup/smoke.ts:16` | headless | behavior selection (smoke spawn backend) |
| `packages/orch-go/internal/setup/smoke/smoke.go:46` | headless | behavior selection (smoke spawn backend) |
| `packages/orch/src/daemon/server/setup.ts:317` | headless | behavior branch (availability check) |

## Findings

### TypeScript
- `packages/orch/src/setup/notifiers.ts:356` filters by plexer identity through `PLEXER_IDS`; it should select backends by a notification capability.
- `packages/orch/src/daemon/server/setup.ts:317` explicitly checks the `headless` backend for smoke availability; it should ask for the required spawn/form capability and resolve an eligible backend.
- `packages/orch/src/setup/smoke.ts:16` hard-codes `headless` for smoke spawning; it should select a backend by the smoke form's capabilities.

### Go
- `packages/orch-go/internal/setup/notifiers.go:72` branches on the three plexer IDs; it should select backends by a notification capability.
- `packages/orch-go/internal/setup/smoke/smoke.go:46` hard-codes `headless` for smoke spawning; it should select a backend by the smoke form's capabilities.

One-sided hits: TypeScript has the smoke-availability check at `packages/orch/src/daemon/server/setup.ts:317`; no corresponding Go hit was found. Other listed hits have counterparts on both sides.

Not checked: test files, generated files, and the adapters/backend implementations in their own ID directories, as specified.
