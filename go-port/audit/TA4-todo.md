14.A Go layers check | DONE | `packages/orch-go/package.json:5` runs `go run ./tools/layers`; `packages/orch-go/tools/layers/main.go:1-12` defines the transitive layer gate and baseline ratchet.
14.The Go CLI links the store. | DONE | `packages/orch-go/internal/commands/queue.go:4-18` has no `internal/queue` import; its queue rendering accepts shared `types.TaskRec`.
14.Eight command files import `internal/identity` | PART | The layer tooling now distinguishes `internal/identity/self` (`packages/orch-go/tools/layers/main.go:47`); `packages/orch-go/internal/commands/whoami.go:12` still imports `internal/identity`, so verify remaining command dependencies are shared-only.
14.`internal/commands/verbs` imports `internal/presence`. | DONE | `packages/orch-go/internal/commands/verbs/host.go:1-30` imports no `internal/presence`.
14.`internal/setup/composition` imports `internal/policy/authority` | PART | `packages/orch-go/internal/setup/composition/composition.go:9-20` imports `policy/authority` and `policy/placement`; whether those now avoid `internal/worktrees` was not established from this file.
14.`internal/commands/signer.go:18` imports `internal/grants/garm`. | DONE | `packages/orch-go/internal/commands/signer.go:14-19` imports `internal/grants/garm/terminal`, the terminal-only flow.
14.`internal/policy` is one Go package | PART | `packages/orch-go/internal/setup/composition/composition.go:12` imports `policy/placement`; `internal/policy` remains separately imported in other packages, so a complete shared/server split is not evidenced.
14.`internal/shared/session` imports `internal/policy`. | DONE | Current `packages/orch-go/layers-baseline.json:1-3` contains no such load; it records only `daemon/client/process.go -> internal/processidentity`.
14.The Go orchd links CLI code. | DONE | `packages/orch-go/internal/daemon/server/command-names.go:4-8`, `fleet-rows.go:4-15`, and `work-loop.go:4-22` import no `internal/commands` or `internal/commands/status`.
14.Client code that acts on the machine itself | PART | `packages/orch-go/layers-baseline.json:2` still records `internal/daemon/client/process.go -> internal/processidentity`; other specifically named process/log accesses were not checked against current code.
15.Nine enums in `internal/types/` are hand copies | PART | Several are now aliases, e.g. `packages/orch-go/internal/types/settings.go:100-121`; `packages/orch-go/audit/T2-apigen.md:12-22` records remaining hand declarations, but not all were rechecked.
15.`SettingSource` and every other hand-written Go constant | PART | `packages/orch-go/internal/types/settings.go:431` now says `"global"`, matching TS; the constant is still hand-declared there rather than shown generated.
15.Settings are declared twice | NOT DONE | `packages/orch-go/internal/types/settings.go:143-181,374-420` still declares `OrchSettings` and `GlobalSettings` alongside the generated file shape.
15.JSON round trips between a hand type and a generated one | NOT DONE | `packages/orch-go/internal/settings/read.go:240-249` still decodes defaults through generic JSON; `packages/orch-go/audit/T2-apigen.md:29-36` records the other conversions.
15.`internal/runtimes` and `internal/runtime` both declare | NOT DONE | Both package rows remain in `go-port/audit/go-packages.tsv:67,84`.
15.Hand-built ordered JSON | Not checked: current `settings/write.go` and `commands/verbs/settings.go` implementations were not inspected.
15.`RetryingAsync` forwards to `RetryingSync` | NOT DONE | `packages/orch-go/internal/retry/retry.go:65-67` directly returns `RetryingSync(...)`.
15.The Go and TypeScript duplication baselines are empty. | Not checked: neither baseline contents nor current duplication scans were checked.
16.Open every Go package under 150 lines | NOT DONE | `go-port/audit/T6-small-packages.md` was not present; `go-port/audit/go-packages.tsv:1-100` still reports numerous small packages to rule on.
16.For the 30 file pairs with the largest Go excess | NOT DONE | `go-port/audit/T7-loc.md` was not present; no measured cause report was available.
16.`internal/config` (13 lines, `PlexerTimeouts`) | Not checked: current config package contents and its backend importer were not opened.
16.`internal/sessionview` (35 lines, one getter) | Not checked: current package and its importer were not opened.
16.`internal/table` (54 lines, `RenderTable`) | Not checked: current package/importer were not opened.
16.`internal/bridge-bundles` (19 lines) | Not checked: current package and adapter package were not opened.
16.`internal/protocol/lines` and `internal/protocol/shapes` | Not checked: current package contents and proposed destination were not opened.
16.`internal/processidentity`, `internal/processplace` and `internal/localprocess` | Not checked: current decision-chain implementations were not opened.
16.`internal/extensions/pi` and `internal/extensions/claude` | Not checked: current packages and section 6's hook commands were not opened.
16.Backend role wrappers | Not checked: the cited backend wrapper implementations were not opened.
16.The nullable pointer idiom, unpack, copy to a local | Not checked: the cited Go implementations were not opened.
16.`parity.tsv` requires one Go file per TypeScript file | NOT DONE | `packages/orch/scripts/check-parity.ts:4-16,28-36` still defines a two-tree TS/Go pair map.
17.The parity cases are the reusable part | NOT DONE | `packages/orch/scripts/parity/calls.ts:1-29` emits cases at runtime; no committed case-file use was established (`go-port/audit/T3-parity.md:1-8`).
17.`internal/parity/parity.go:22-46` starts `bun <script>`. | NOT DONE | `go-port/audit/T3-parity.md:1` confirms the runner starts Bun to execute scripts.
17.`check-parity.ts` fixes two roots | NOT DONE | `packages/orch/scripts/check-parity.ts:28-36` hard-codes `src/bin/extensions` and `internal/cmd` roots.
17.The hash stamp records that someone declared a pair matched | NOT DONE | `packages/orch/scripts/check-parity.ts:62-89,238-253` stamps source hashes without comparing behavior.
17.`parity-baseline.json` accepts the gaps | NOT DONE | `packages/orch/scripts/check-parity.ts:17-21,265-277` explicitly baselines coverage failures.
18.`src/setup/notifiers.ts:356` and `internal/setup/notifiers.go:72` | NOT DONE | `go-port/audit/T8-id-branches.md:24-30` identifies the plexer-id selection in both implementations.
18.`src/setup/smoke.ts:16` and `internal/setup/smoke/smoke.go:46` | NOT DONE | `go-port/audit/T8-id-branches.md:31-36` identifies hard-coded `headless` selection on both sides.
18.`src/daemon/server/setup.ts:317` checks the `headless` backend | NOT DONE | `go-port/audit/T8-id-branches.md:26-30` records the TypeScript id branch and no Go counterpart.
18.`internal/settings/schema.go:41,47` lists `herdr, tmux, orca` | NOT DONE | `go-port/audit/T8-id-branches.md:14` identifies the hand-written registry list.

Not checked: the individual section 16 package-merge decisions and cause counts noted above; section 15 ordered-JSON and duplication-baseline items; whether the remaining client process/log accesses in section 14 have changed.
