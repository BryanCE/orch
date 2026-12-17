# Guards and Phase 4/8 facts

## Baselines

| file | entries | files named |
|---|---:|---|
| `packages/orch-go/exported-baseline.json` | 0 | none |
| `packages/orch-go/dupes-baseline.json` | 0 | none |
| `packages/orch-go/floatverb-baseline.json` | 2 | `internal/acp`, `internal/store` |
| `packages/orch-go/habits-baseline.json` | 0 | none |
| `packages/orch-go/layers-baseline.json` | 0 | none |
| `packages/orch-go/lint-baseline.json` | 18 | `internal/adapters`, `internal/backends/orca`, `internal/buildstamp`, `internal/commands/status`, `internal/extensions/omp`, `internal/notify`, `internal/notify/sinks`, `internal/policy`, `internal/protocol/wire`, `internal/schema`, `internal/settings`, `internal/shared/session`, `internal/store`, `internal/util`, `tools/check`, `tools/habits`, `tools/layers`, `tools/seams` |
| `packages/orch-go/nilfunc-baseline.json` | 0 | none |
| `packages/orch-go/oneimpl-baseline.json` | 0 | none |
| `packages/orch-go/sumswitch-baseline.json` | 0 | none |
| `packages/orch-go/twins-baseline.json` | 0 | none |
| `packages/orch/blocking-baseline.json` | 9 | `src/adapters/claude-version.ts`, `src/adapters/model-catalogue.ts`, `src/grants/garm/index.ts`, `src/hosts/identity.ts`, `src/process-identity.ts`, `src/retry.ts`, `src/settings/storage.ts`, `src/util.ts`, `src/worktrees/repository.ts` |
| `packages/orch/layers-baseline.json` | 4 | `src/commands/lock.ts`, `src/daemon/client/process.ts` (3 entries across this file and two imports) |
| `packages/orch/machine-baseline.json` | 33 | `packages/orch/src/extensions/claude/hooks.ts`, `packages/orch/src/extensions/claude/mod.ts`, `packages/orch/src/extensions/codex/index.ts`, `packages/orch/src/extensions/pi/monitor/watch.ts`, `packages/orch/src/extensions/pi/seat/domain.ts`, `packages/orch/src/extensions/pi/seat/manager.ts`, `packages/orch/src/adapters/opencode-server.ts`, `packages/orch/src/backends/headless/index.ts`, `packages/orch/src/backends/held/index.ts`, `packages/orch/src/backends/herdr/detect.ts`, `packages/orch/src/backends/herdr/hud.ts`, `packages/orch/src/backends/orca/detect.ts`, `packages/orch/src/backends/process.ts`, `packages/orch/src/backends/registration.ts`, `packages/orch/src/backends/tmux/detect.ts`, `packages/orch/src/daemon/client/process.ts`, `packages/orch/src/daemon/client/runtime-files.ts`, `packages/orch/src/daemon/server/acp-driver.ts`, `packages/orch/src/daemon/server/acp-probe.ts`, `packages/orch/src/daemon/server/setup.ts`, `packages/orch/src/grants/garm/binary.ts`, `packages/orch/src/host.ts`, `packages/orch/src/hosts/identity.ts`, `packages/orch/src/notify/ding.ts`, `packages/orch/src/notify/sinks.ts`, `packages/orch/src/queue.ts`, `packages/orch/src/shared/home.ts`, `packages/orch/src/store/connection.ts`, `packages/orch/src/store/spawn-registration.ts`, `packages/orch/src/store/store-identity.ts`, `packages/orch/src/util.ts`, `packages/orch/src/worktrees/worktrunk.ts` |
| `packages/orch/timers-baseline.json` | 0 | none |
| `packages/orch/machine-allowed.json` | 1 | `packages/orch/src/machine.ts` |

## Phase 4 and 8 facts

- `index.go`: **14** (`packages/orch-go/internal/backends/tmux/index.go:1`, `packages/orch-go/internal/commands/status/index.go:1`, `packages/orch-go/internal/grants/orch/index.go:1`).
- Hyphenated `.go` filenames: **unknown**; the file listing confirms many such files, but does not provide a total, and I cannot safely infer an exact count. Examples: `packages/orch-go/internal/agentstate/agent-state.go:1`, `packages/orch-go/internal/store/write-queue.go:1`, `packages/orch-go/internal/processidentity/process-identity.go:1`.
- `internal/util` exists: **25 Go files** (`packages/orch-go/internal/util/util.go:1`, `packages/orch-go/internal/util/copy.go:1`, `packages/orch-go/internal/util/read-shared.go:1`).
- `internal/shared` exists: **39 Go files recursively** (`packages/orch-go/internal/shared/home.go:1`, `packages/orch-go/internal/shared/lookup.go:1`, `packages/orch-go/internal/shared/session/environment.go:1`).
- `internal/types` exists: **53 Go files** (`packages/orch-go/internal/types/ids.go:1`, `packages/orch-go/internal/types/queue.go:1`, `packages/orch-go/internal/types/settings.go:1`).
- Exported Go names ending in `Id`: **30 type names** remain (the P4.1 rename target; examples: `packages/orch-go/internal/types/ids.go:4`, `packages/orch-go/internal/types/queue.go:27`, `packages/orch-go/internal/orchd/orchd.gen.go:4220`).
- Package-level `var` maps and slices outside tests: **79** (including generated protocol tables; examples: `packages/orch-go/internal/policy/vocabulary.go:6`, `packages/orch-go/internal/orchd/enums.gen.go:6`, `packages/orch-go/internal/orchd/routes.gen.go:164`).
- `orch.db` exists at the repository root; `.gitignore` does not name it (`.gitignore:1`, `orch.db` is present).
- `errors.md` exists at the repository root; `.gitignore` does not name it (`.gitignore:1`, `errors.md` is present).
- `packages/orch-go/xt.py` exists; `.gitignore` does not name it (`packages/orch-go/xt.py:1`, `.gitignore:1`).
