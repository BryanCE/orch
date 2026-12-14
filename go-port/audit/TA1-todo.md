00.Each consumer that reads a value | NOT DONE | `packages/orch/src/daemon/server/orchd.ts:200-213` subscribes only the listed capacity/hosts/log-level/model consumers; `packages/orch-go/internal/daemon/server/orchd/orchd.go:423-467` likewise shows a finite subscriber set, not every runtime setting consumer.
00.A project change reaches only the config | NOT DONE | `packages/orch/src/daemon/server/orchd.ts:200-213` has project-change subscriptions for config and capacity only.
0.Outbox drain interval drain on the | NOT DONE | `packages/orch/src/daemon/server/orchd.ts:275` still uses `setInterval`; Go twin `packages/orch-go/internal/daemon/server/orchd/orchd.go:585` still uses `time.NewTicker`.
0.Liveness tick exit events from the | NOT DONE | `packages/orch/src/daemon/server/status-report.ts:268` still starts an interval; Go twin `packages/orch-go/internal/daemon/server/status-report.go:614` still starts a ticker.
0.Loop watchdog remove it with its | NOT DONE | `packages/orch/src/daemon/server/loop-watchdog.ts:35` and `packages/orch-go/internal/daemon/server/loop-watchdog.go:24` still run periodic timers.
0.orch lock poll orchd answers the | NOT DONE | `packages/orch/src/commands/lock.ts:34` still sleeps between checks; Go `packages/orch-go/internal/commands/lock.go:79` still selects on `time.After`.
0.wait reset relaunch and clear polls | NOT DONE | `packages/orch/src/daemon/server/handlers/lifecycle.ts` still retries idle state (Go `packages/orch-go/internal/daemon/server/handlers/lifecycle.go:551`); `packages/orch/src/daemon/server/terminal-relaunch.ts:38` still sleeps.
0.Spawn attach poll commands spawn report | NOT DONE | `packages/orch/src/commands/spawn/report.ts:64` still sleeps while pending; Go twin `packages/orch-go/internal/commands/spawn/index/report.go` remains in the timer baseline.
0.Socket and reach connect polls daemon | NOT DONE | `packages/orch/src/daemon/client/socket.ts:46` polls with sleep and `packages/orch/src/daemon/client/reach.ts:77` sleeps; Go `packages/orch-go/internal/daemon/client/socket.go` and `reach.go` remain in the timer baseline.
0.tmux status poll tmux hooks or | NOT DONE | `packages/orch/src/backends/tmux/index.ts` remains in `packages/orch/timers-baseline.json`.
0.Setup smoke poll the result event | NOT DONE | `packages/orch/src/setup/smoke.ts:84` still sleeps while waiting.
0.Link ping and reconnect socket close | NOT DONE | `packages/orch/src/hosts/link.ts:599` uses a ping interval and `:657` schedules retry; Go twin `packages/orch-go/internal/hosts/link/link.go:1317,1407` does likewise.
0.Daemon-client reconnect reconnect on orchd's | NOT DONE | `packages/orch/src/agent/daemon-client.ts:121` and `packages/orch/src/daemon/client/rpc.ts:190` still use timers; Go `packages/orch-go/internal/daemon/client/rpc.go:65,222` still uses `time.AfterFunc`.
0.Tools re-notify interval notify on the | NOT DONE | `packages/orch/src/agent/tools.ts:162` uses `setInterval`; Go twin `packages/orch-go/internal/agent/tools.go:463` uses `time.NewTicker`.
0.Retry with delay retry.ts retry.go | NOT DONE | `packages/orch/src/retry.ts:39,43` and `packages/orch-go/internal/retry/retry.go:65-71` retain delayed retry; callers remain listed in `packages/orch/timers-baseline.json`.
0.One-shot deadlines RPC reply timeouts | NOT DONE | `packages/orch/timers-baseline.json` still includes one-shot timers; examples: `packages/orch/src/daemon/client/rpc.ts:43,118`, `packages/orch/src/daemon/server/acp-probe.ts:13`, `packages/orch/src/daemon/server/held-ending.ts:34`.
0.Extensions Claude mod retry and batch | NOT DONE | Extension timers remain in `packages/orch/timers-baseline.json` (including Claude and pi entries).
0.Setup spinner setup io.go and the | NOT DONE | `packages/orch-go/internal/setup/io.go:501` still starts `time.NewTicker`; TS clack spinner remains in the timer baseline.
0.Settings that only fed a timer go | NOT DONE | `packages/orch/src/settings/schema.ts` still defines timer settings; the timer baseline and timer-setting references remain (for example `packages/orch/src/daemon/server/orchd.ts:275`).
1.internal/daemon/server/command-names.go imports | NOT DONE | The named files are still listed as open in `packages/orch/go-port/findings/open-after-compile.txt` under server imports client commands.
1.Duplicate ioctl helper in internal/tui | DONE | `packages/orch-go/internal/tui/terminal_unix.go:17,22,52` calls shared `packages/orch-go/internal/util/ioctl_unix.go:18`; no second helper remains.
1.JSON round trips left from before | NOT DONE | Hand/generated JSON round trips are still listed in `packages/orch/go-port/findings/open-after-compile.txt` under `types.NotifyEvent` cleanup.
1.internal/entities test fakes embed a | DONE | `packages/orch-go/internal/entities/backend_fake_test.go:10-12` provides `unexpectedBackend` implementations for fake backends.
1.internal/commands/lock_test.go runs a | DONE | `packages/orch-go/internal/commands/lock_test.go:33-36,74-85` substitutes the test binary for a shell.
1.Two council tests call t.Skipf | DONE | No council test has `t.Skipf`; the remaining matches are unrelated store/apigen tests.
1.Delete cmd/orch-status status lives in | DONE | `packages/orch-go/cmd` has no `orch-status` files.
1a.Clear the Go baseline to [] | DONE | `packages/orch-go/dupes-baseline.json:1` is `[]`.
1a.Clear the TypeScript baseline to empty | DONE | `packages/orch/.fallow-dupes-baseline.json:1-5` has empty clone group and fingerprint arrays.
2.status --json writes keys alphabetically | NOT DONE | `packages/orch-go/internal/commands/status/ordered.go` still owns ordered status output; the discrepancy is recorded in `packages/orch/go-port/findings/open-after-compile.txt`.
2.DefaultOwnershipDeps.Start starts the replacement | NOT DONE | `packages/orch-go/internal/daemon/server/ownership.go` remains listed as starting replacement orchd without process-group detachment in `packages/orch/go-port/findings/open-after-compile.txt`.
2.StoreReplaced tracks only stores opened | DONE | `packages/orch-go/internal/store/connection.go:85-87` documents replacement tracking; `connection_test.go:150-170` covers the tracking behavior.
2.Store memo resets on every Close | DONE | `packages/orch-go/internal/store/connection.go:68` implements `CloseAllStores`; `connection_test.go:170-195` tests it.
2.PromptConfirm is a Yes/No select | NOT DONE | `packages/orch-go/internal/setup/io.go` remains recorded as using `PromptSelect` without a `PromptConfirm` counterpart in `packages/orch/go-port/findings/open-after-compile.txt`.
2.PromptMultiselect checks an option unless | NOT DONE | `packages/orch-go/internal/setup/io.go` remains recorded as default-checking options unlike TypeScript in `packages/orch/go-port/findings/open-after-compile.txt`.
2.Windows TUI SetRawMode TerminalSize OnResize | NOT DONE | `packages/orch-go/internal/tui/terminal_windows.go` remains recorded as unsupported/no-op in `packages/orch/go-port/findings/open-after-compile.txt`.
2.Windows pty has no Pid | NOT DONE | `packages/orch-go/internal/pty/pty_windows.go` remains recorded as lacking `Pid()` in `packages/orch/go-port/findings/open-after-compile.txt`.
2.Held screen replay drops margins the | NOT DONE | `packages/orch-go/internal/daemon/server/held.go` remains recorded as losing terminal replay state in `packages/orch/go-port/findings/open-after-compile.txt`.
2.orch-go settings with no terminal exits | NOT DONE | `packages/orch-go/internal/commands/verbs/settings.go` remains listed with the no-terminal behavior in `packages/orch/go-port/findings/open-after-compile.txt`.
2.orch-go settings --json reports source | NOT DONE | `packages/orch-go/internal/types/settings.go:431` still declares the source as `install`; TypeScript declares `global` at `packages/orch/src/types/settings.ts:125`.
2.orch-go help spawn lists --plexer as | NOT DONE | The help mismatch remains listed in `packages/orch/go-port/findings/open-after-compile.txt` under `internal/commands`.
2.Verbs compared so far through both binaries | NOT DONE | `packages/orch/go-port/findings/open-after-compile.txt` records only the verbs already compared; the item requires every remaining verb.
Not checked: none.
