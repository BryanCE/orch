# LK3: Stubs and unfinished code in Go

Findings that indicate missing behavior come first. Searches exclude generated Go and test files where the task specifies.

## 1. Unfinished-code markers

| File:line | Text | TypeScript twin implements it? |
|---|---|---|
| `internal/backends/herdr/index.go:633` | “Registering its notifier with the sink registry is not ported yet.” | Yes. `src/backends/herdr/index.ts` creates the notifier and calls `registerNotifier(herdrBackend.notifier)` at module scope. This is missing Go behavior. |
| `internal/control/dispatch/dispatch.go:119` | “a live agent whose bridge is not yet attached” | Not a TODO or stub; ordinary description of the dispatch condition. The paired TypeScript module implements the same behavior. |
| `internal/setup/smoke/smoke.go:210` | “does not yet mean orch can deliver work” | Not a TODO or stub; explanatory smoke-test output. |
| `internal/daemon/server/handlers/command-lock.go:146` | “patterns this command must hold and does not yet” | Not a TODO or stub; describes a lock predicate. |
| `internal/daemon/server/spawn/index/index.go:969` | “A home not yet open” | Not a TODO or stub; describes placement sequencing. |
| `internal/daemon/server/rpc.go:325` | “bytes queued and not yet written” | Not a TODO or stub; describes queued output. |
| `internal/daemon/server/http-envelope.go:45` | “body bytes not yet read” | Not a TODO or stub; describes unread request bytes. |
| `internal/store/outbox-rows.go:100` | “writes that are not yet due” | Not a TODO or stub; describes retry timing. |

The remaining matches are not unfinished-code markers: `internal/commands/index/setup.go:469` says cancellation skips a notifier step; `internal/settings/read_options.go:78` says no settings file means there is nothing to do; `internal/settings/shell/index.go:59` describes an operation outside the editor; `internal/settings/shell/compaction.go:89` describes a recorded model key; `internal/settings/help.go:89` describes the effect of a timeout; `internal/apigen/patch-fields.go:66` describes a helper; `internal/tui/terminal_unix.go:27` describes repeated restoration; `internal/hosts/link/link.go:1397` describes a cancelled redial; and `internal/adapters/claude.go:876` describes Claude's launch-only effort setting. The matches under `*_test.go` are test-fake comments, not runtime stubs.

## 2. `panic` sites

All listed panics are invariant or programmer-error paths, not implementation stubs; none is a placeholder for missing behavior.

| File:line | Classification / condition |
|---|---|
| `internal/orchd/cli.go:18` | Invariant: embedded CLI JSON fails to decode. |
| `internal/orchd/patch.go:63` | Invariant: unknown internal patch state in `Apply`. |
| `internal/orchd/patch.go:95` | Invariant: unknown internal patch state in `MarshalJSON`. |
| `internal/types/pty.go:85` | Invariant: unknown held-terminal variant. |
| `internal/settings/schema-tree.go:35` | Invariant: embedded settings schema cannot decode. |
| `internal/settings/schema-tree.go:39` | Invariant: embedded settings schema lacks the global schema. |
| `internal/settings/repair.go:79` | Invariant: unknown repair action. |
| `internal/settings/repair.go:125` | Invariant: unknown repair choice. |
| `internal/settings/manager.go:236` | Invariant: constructor/setup error deemed impossible at this call site. |
| `internal/settings/manager.go:243` | Invariant: constructor/setup error deemed impossible at this call site. |
| `internal/settings/manager.go:251` | Invariant: constructor/setup error deemed impossible at this call site. |
| `internal/settings/write.go:40` | Invariant: panic recovery rethrows the recovered failure after cleanup. |
| `internal/settings/write.go:47` | Invariant: propagates a settings-update failure through panic/recovery. |
| `internal/settings/registry.go:151` | Invariant: registry initialization error deemed impossible. |
| `internal/settings/registry.go:353` | Invariant: registry initialization error deemed impossible. |
| `internal/settings/registry.go:417` | Invariant: registry initialization error deemed impossible. |
| `internal/settings/shell/prompt.go:99` | Invariant: prompt I/O error at a must-succeed call site. |
| `internal/settings/shell/prompt.go:107` | Invariant: prompt I/O error at a must-succeed call site. |
| `internal/settings/shell/prompt.go:115` | Invariant: prompt I/O error at a must-succeed call site. |
| `internal/settings/schema.go:66` | Invariant: embedded schema initialization failure. |
| `internal/settings/fileschema/fileschema.go:45` | Invariant: embedded settings-file schemas fail to load. |
| `internal/settings/fileschema/fileschema.go:53` | Invariant: embedded schemas lack a requested generated schema. |
| `internal/settings/parse.go:173` | Invariant: unknown setting-kind variant. |
| `internal/settings/read.go:238` | Invariant: read/initialization error deemed impossible at this call site. |
| `internal/settings/read.go:247` | Invariant: read/initialization error deemed impossible at this call site. |
| `internal/settings/unknown-keys.go:41` | Invariant: embedded schema failure. |
| `internal/settings/unknown-keys.go:45` | Invariant: schema output violates the settings-file shape. |
| `internal/settings/unknown-keys.go:49` | Invariant: schema output is not valid JSON. |
| `internal/protocol/wire/schemas.go:28` | Invariant: embedded protocol schemas fail to load. |
| `internal/daemon/server/handlers/screen.go:35` | Invariant: encoding a string-only screen chunk fails. |
| `internal/daemon/server/http-envelope.go:95` | Invariant: static route table fails to build. |
| `internal/daemon/server/screens.go:157` | Invariant: connection is used for a screen it is not attached to. |
| `internal/adapters/opencode-server.go:71` | Invariant: required adapter/server initialization failure. |
| `internal/adapters/claude.go:927` | Invariant: required Claude adapter operation failure. |
| `internal/adapters/claude.go:942` | Invariant: required Claude adapter operation failure. |
| `internal/adapters/claude.go:1041` | Invariant: required Claude adapter operation failure. |

## 3. Commented no-op / zero-return functions

The requested search found no function whose body only returns a zero value or `nil` as a commented no-op. `internal/commands/index/setup.go:469` has `return nil // cancel skips the whole notifier step`, but that is an intentional cancellation result, not a no-op function. Other matches are explanatory prose, not no-op bodies.

## 4. `runtime.GOOS` branches

| File:line | Systems handled |
|---|---|
| `internal/hosts/identity.go:97` | Linux, Windows, macOS; unsupported systems return an error at line 105. |
| `internal/processidentity/process-identity.go:77` | Linux only; non-Linux returns false. |
| `internal/processidentity/process-identity.go:115` | Linux only; non-Linux returns no stamped pid. |
| `internal/processidentity/process-identity.go:152` | Linux, Windows, and the remaining supported Unix/macOS path. |
| `internal/processidentity/process-identity.go:164` | Linux-specific behavior. |
| `internal/processidentity/process-identity.go:193` | Windows-specific behavior. |
| `internal/settings/fileschema/fileschema.go:62` | Windows path rules when Windows; POSIX rules otherwise. |
| `internal/backends/orca/cli.go:95` | Linux selects `orca-ide`; other systems select `orca`. |
| `internal/host/host.go:83` | Maps the current runtime platform to Linux, Windows, or macOS host OS. |
| `internal/host/host.go:141` | Linux-only branch; all other systems take the non-Linux path. |
| `internal/daemon/client/process.go:271` | Windows-specific process handling. |

The Linux-only pid/environment and tty probes in `internal/processidentity/process-identity.go:77,115` have no corresponding Windows/macOS implementation in TypeScript either; they are explicitly Linux-specific capabilities, not a Go-only narrowing. No GOOS branch was found that is Linux-only while its TypeScript twin handles Windows or macOS too.

Other `runtime.GOOS` occurrences select platform arguments or report the platform rather than branching: daemon endpoint paths (`internal/daemon/client/serve.go:47`, `registration.go:30`, `internal/daemon/server/rpc.go:1260`), grant-signing inputs (`internal/daemon/server/handlers/tool-gate.go:94`, `internal/daemon/server/guard.go:19`, `internal/daemon/server/spawn/index/index.go:83`, `internal/daemon/server/doctor/runner.go:413`), host reporting (`internal/daemon/client/reach.go:36`), and signer binary selection (`internal/commands/signer.go:73`, with `internal/worktrees/worktrunk.go:44` likewise passing the platform to a selector). `stdRuntime.GOOS` in `internal/adapters/claude.go:1048` is also passed to a platform-aware version probe.

## 5. TypeScript files without any parity row

None. There are 544 TypeScript files under `packages/orch/src` and `packages/orch/extensions`; `parity.tsv` has a row for each of those paths (509 `src/` rows and 35 `extensions/` rows).