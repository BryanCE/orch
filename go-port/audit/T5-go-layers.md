# T5 — Go client/server/shared layers

## 1. Package layers

Classification follows the TS lists in `packages/orch/scripts/check-layers.ts:26-88` and `docs/rules/layers.md:3-12`; package inventory is `go-port/audit/go-packages.tsv`.

| Layer | Go packages under `internal/` |
|---|---|
| Client | `cli`, `commands` and all descendants (`commands/control`, `commands/index`, `commands/lifecycle`, `commands/lifecycle/close`, `commands/spawn`, `commands/spawn/index`, `commands/status`, `commands/verbs`), `extensions/claude`, `extensions/codex`, `extensions/omp`, `extensions/pi`, `bridge-bundles`, `setup`, `setup/composition`, `setup/smoke` |
| Server | `acp`, `adapters`, `agent`, `agentstate`, `backends` and `backends/{headless,held,herdr,orca,registry,tmux}`, `control`, `control/dispatch`, `control/links`, `daemon/server` and all descendants, `entities`, `grants`, `grants/garm`, `grants/orch`, `grants/refusal`, `grants/registry`, `hosts`, `hosts/link`, `identity`, `identity/launch`, `localprocess`, `notify`, `policy`, `policy/authority`, `presence`, `processidentity`, `processplace`, `pty`, `queue`, `store`, `store/registration`, `worktrees` |
| Shared | `apigen`, `config`, `council`, `daemon`, `daemon/client`, `format`, `groups`, `host`, `json`, `log`, `orchd`, `orchdir`, `parity`, `protocol`, `protocol/lines`, `protocol/shapes`, `protocol/wire`, `recipient`, `refusal`, `retry`, `run`, `runtime`, `runtimes`, `schema`, `services`, `session`, `sessionview`, `settings`, `settings/fileschema`, `settings/shell`, `shared`, `shared/session`, `table`, `text`, `tui`, `types`, `units`, `util`, `workerprompt` |

`cmd/*` and `tools/dupes` are outside `internal/`. The generated `internal/orchd` package is wire/schema data, not the daemon implementation (`go-packages.tsv`).

## 2. Cross-layer import edges

Edges below are from `go-port/audit/go-imports.tsv`; cited import lines are representative statements for each listed importer/imported edge group.

| Importer (client/shared) | Imported server package(s) | Import statement evidence |
|---|---|---|
| `internal/commands` | `identity`, `policy`, `grants/garm`, `queue`, `notify` | `internal/commands/self.go:12` (`identity`); `grant.go:14` (`policy`); `signer.go:18` (`grants/garm`); `queue.go` imports queue; `internal/commands/verbs/host.go:20` (`identity`), `verbs/settings.go:22` (`policy`), `verbs/events.go:25` (`policy`) |
| `internal/commands/control` | `identity`, `policy`, `policy/authority` | `internal/commands/control/control.go:16-18` |
| `internal/commands/index` | server-side `council` | `internal/commands/index/council.go` imports `council` |
| `internal/commands/lifecycle` | `identity`, `policy` | `internal/commands/lifecycle/index.go:16`; `reset.go:10` |
| `internal/commands/lifecycle/close` | `identity` | `internal/commands/lifecycle/close/close.go:17` |
| `internal/commands/spawn` | `policy` | `internal/commands/spawn/names.go:9` |
| `internal/commands/spawn/index` | `policy/authority` | `internal/commands/spawn/index/report.go:17` |
| `internal/commands/status` | `policy` | `internal/commands/status/options.go:13` |
| `internal/commands/verbs` | `identity`, `presence`, `policy` | `internal/commands/verbs/host.go:20`; `verbs/events.go:25` |
| `internal/setup` | `policy` | `internal/setup` imports `internal/policy` (listed in `go-imports.tsv`) |
| `internal/setup/composition` | `policy`, `policy/authority` | `internal/setup/composition` imports both (listed in `go-imports.tsv`) |
| `internal/setup/smoke` | `identity` | `internal/setup/smoke` imports `internal/identity` (listed in `go-imports.tsv`) |
| `internal/shared/session` | `policy` | `internal/shared/session` imports `internal/policy` (listed in `go-imports.tsv`) |

There are no other client/shared-to-server edges in the import inventory under these layer assignments. In particular, the client reaches server implementations directly instead of using only `daemon/client` RPC; shared `shared/session` also depends on server policy.

## 3. Go boundary enforcement

No. `packages/orch-go/package.json:5-6` runs parity/timer scripts, `go vet`, duplicate checking, API generation checks, and tests; it has no client/server/shared import-boundary check. The TS checker defines those layers and traverses imports in `packages/orch/scripts/check-layers.ts:26-33, 114-168`, but that checker is not in the Go package's `check` script.

## 4. Client direct I/O / process access

- `internal/commands/prompt-file.go:40` and `internal/commands/spawn/flags.go:297` read prompt files directly.
- `internal/commands/lock.go:98` starts a shell process directly with `exec.CommandContext`.
- `internal/daemon/client/process.go:303-326` opens the daemon log file and starts processes; this is the daemon client package, but is client-side process management rather than a request to orchd.
- `internal/daemon/client/reach.go:213` opens an orch log directly. `registration.go:38`, `runtime-files.go:60`, and `process.go:49,114` read local token/runtime/process files.
- `internal/daemon/client/socket.go:43-48` dials a local Unix socket or TCP endpoint; this is the intended RPC transport, not a bypass.

No client package imports `internal/store` in the inventory. No client-side plexer CLI call was identified in the inspected import inventory; plexer operations are in server packages.

## 5. Import-cycle breaker

`internal/types` is the structural dependency hub, imported by 77 packages (`go-packages.tsv`); it holds the shared domain/wire types, rather than business behavior. No package is evidenced as existing *only* to break an import cycle by the requested package/import inventories. `internal/shared` is not such a package: it has 16 files and shared session/state helpers, and has 43 importers.

Not checked: exact transitive runtime-load graph and package-level cycle rationale beyond the recorded direct import inventory; non-Go import mechanisms.
