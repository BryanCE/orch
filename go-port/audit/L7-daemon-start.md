# L7 How each side finds and starts orchd

## 1. Entrypoint callers

| Caller `file:line` | What it does with the path |
|---|---|
| `packages/orch/src/daemon/client/reach.ts:203` | Passes `daemonEntrypoint()` to `daemonize` with no extra args to start/reach orchd. |
| `packages/orch/src/commands/daemon.ts:145` | Passes it to `runForeground` for `--fg`. |
| `packages/orch/src/commands/daemon.ts:150` | Passes it to `daemonize` for detached start. |
| `packages/orch/src/commands/index.ts:86` | Supplies it to `readDaemonCodeSkew` to hash/verify the daemon entrypoint. |
| `packages/orch/src/daemon/server/doctor/daemon.ts:114` | Supplies it to `readDaemonCodeSkew` to check daemon code skew. |
| `packages/orch-go/internal/daemon/client/reach.go:345` | `reachEntrypoint` returns it; `EnsureDaemon` passes the result to `Daemonize` at line 418. |
| `packages/orch-go/internal/commands/daemon.go:261` | `RunDaemonVerb` uses it for `RunForeground` (line 263) or detached `Daemonize` (line 266). |
| `packages/orch-go/internal/commands/index/index.go:331` | Supplies it to `preflightSkew` to check/sanitize command argv against daemon skew. |
| `packages/orch-go/internal/daemon/server/orchd/orchd.go:246` | Supplies it to `server.BootState` for daemon boot state. |

## 2. Start argv and environment

| Side / `file:line` | Runtime | Arguments | Environment |
|---|---|---|---|
| TypeScript `packages/orch/src/daemon/client/process.ts:207-210` (`commandFor`) | For `.js`, `.cjs`, `.mjs`, `.jsx`, `.tsx`, etc., `process.execPath` (the current JS runtime); otherwise the entrypoint itself. Runtime selection is `runningRuntime()` (`runtime.ts:16-20`: bun, deno, otherwise node). | JS entrypoint: `entrypointArgs(runtime, entrypoint, args)` (`runtime.ts:32-34`): `[script,...args]`, except deno uses `run -A script ...`. Non-JS: supplied `args` unchanged. `daemonize` passes the resulting command/argv to `spawn` (`process.ts:235-241`); foreground uses the same builder (`252-259`). | Caller environment after `daemonEnv` removes `node_modules/.bin` PATH entries; detached and foreground both use it. |
| Go `packages/orch-go/internal/daemon/client/process.go:296-318` (`Daemonize`), `325-343` (`RunForeground`) | `exec.Command(entrypoint, args...)`; no JS runtime selection/wrapping. | `entrypoint` followed by the supplied args (orchd callers use an empty args slice). | Detached: `os.Environ()` at callers, or `reachDaemonEnvironment()` from `EnsureDaemon` (filters package-runner PATH entries). Foreground: `os.Environ()`. |

## 3. Parity cases comparing entrypoint or start argv

| Script `file:line` | Go test `file:line` | Compared value |
|---|---|---|
| None found. `scripts/parity/daemon/client/process.ts` records only `daemonStartRefusal`, `unprovenLockRefusal`, and `daemonEnv` (lines 1-10); `internal/daemon/client/process_test.go:10-27` compares those three. No entrypoint or start-argv comparison. |

## 4. Go functions returning qualifying paths and callers

| Function `file:line` | Returned path | Callers `file:line` |
|---|---|---|
| `internal/util/util.go:129` `OrchEntrypoint` | `<root>/dist/bin/orch.js` | `internal/policy/command-gate.go:100`; `internal/daemon/server/doctor/runner.go:437`; `internal/daemon/server/spawn/viewers.go:229` |
| `internal/bridge-bundles/metadata.go:17` `ExtensionBundlePath` | `<root>/dist/extensions/<name>.js` | `internal/adapters/pi.go:456,496`; `internal/daemon/server/doctor/extensions.go:22` |
| `internal/grants/garm/binary.go:20` `GarmBinary` | Override from `ORCH_GARM_BINARY`, otherwise `<packageRoot>/dist/garm/garm-<goos>-<goarch>[.exe]` | `internal/grants/registry/registry.go:23`; `internal/commands/signer.go:83` |
| `internal/adapters/claude-plugin.go:84` `ClaudeModBundlePath` | `<root>/dist/extensions/claude-mod.js` | `internal/adapters/claude.go:483,593,651` |
| `internal/adapters/codex-notify.go:21` `CodexNotifyShimPath` | `<root>/dist/scripts/codex-notify.js` | No production caller found; parity test `internal/adapters/codex-notify_test.go:16`. |
| `internal/notify/sinks.go:76-86` `toastScript` | `<packageRoot>/scripts/wsl-toast.ps1` | `internal/notify/sinks.go:89` (`windowsToast`). |
| `internal/cli/doc.go:17` `HelpDocPath` | Relative `help/<name>.md` | `internal/cli/doc.go:21` (`ReadHelpDoc`); parity test `internal/cli/cli_test.go:88`. |

## 5. How packageRoot is found

- TypeScript `packages/orch/src/util.ts:37-50`: `locateRoot` resolves the real path of this module and searches upward for the nearest directory whose `package.json` declares an `orch` bin. If absent (e.g. a copied bundle), it resolves the `orch` executable found on PATH and searches upward from that real path. `packageRoot` caches the result and throws if none is found (`53-57`).
- Go `packages/orch-go/internal/util/util.go:104-117,120-126`: `OrchRootAbove` starts at the directory containing the supplied file and searches upward for the nearest `package.json` declaring the `orch` bin (up to 16 directories); `PackageRoot` returns that root or an error. Callers generally supply `os.Executable()` (e.g. `internal/daemon/client/reach.go:334-345` and `internal/daemon/server/orchd/orchd.go:176-185`). No PATH fallback is implemented.

Not checked: none.
