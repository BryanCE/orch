# Waves W8–W11 named-site status

“Not done” means the task’s end state is not shown across the named sites. Line references identify remaining sites; where a site has many occurrences, representative lines are given.

## W8-p32-ts.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| TS1 Services carries the machine | `packages/orch/src/types/services.ts:43`; `packages/orch/src/commands/index.ts:209,211`; `packages/orch/src/daemon/server/orchd.ts:155` | done | — |
| TS2 The daemon's environment | `packages/orch/src/daemon/client/runtime-files.ts:15-17`; `client/process.ts:32,244,264`; `server/setup.ts:172`; `server/acp-probe.ts:9`; `server/acp-driver.ts:14` | not done | Replace remaining direct environment reads with the passed environment / `services.machine.getenv` and pass it from callers. |
| TS3 The backends' environment | `packages/orch/src/backends/herdr/hud.ts:47`; `backends/process.ts:25`; `backends/headless/index.ts:216`; `backends/held/index.ts:172` | not done | Pass environment into these functions and construct child environments from it. |
| TS4 The shared environment readers | `packages/orch/src/host.ts:49`; `shared/home.ts:8`; `util.ts:35,122-123`; `store/connection.ts:272` | not done | Replace these direct reads with an injected `getenv` / environment parameter and thread it from callers. |
| TS5 Commands, grants, bridge, worktrees and notify | `packages/orch/src/grants/garm/binary.ts:31,43`; `worktrees/worktrunk.ts:30`; `notify/ding.ts:73`; `notify/sinks.ts:24`; `adapters/opencode-server.ts:304` | not done | Pass the root machine environment through these sites instead of reading `process.env`. |

Counts: TS1 1 done, 0 not done; TS2–TS5 each 0 done, 1 not done.

## W9-env-go.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| G2 The command package environment | `packages/orch-go/internal/commands/lock_test.go:52,58,72,89,107`; `commands/status/live_test.go:42,44` | not done | In production, command environment wiring is largely injected; update remaining helper/test command sites to use injected environment where they are part of the contract. |
| G3 The command subpackages environment | `packages/orch-go/internal/commands/agent/peer-tools.go:62,70,81,103,137,174`; `commands/agent/peers.go:31`; `commands/agent/daemon-client.go:101,119,142` | not done | Thread services/client `getenv` into these command functions and replace `os.Getenv` arguments. |

Counts: G2 0 done, 1 not done; G3 0 done, 1 not done.

## W10-ts-clock.md and W10-ts-clock-d1.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| D1 The clock in orchd's core | `packages/orch/src/daemon/server/*.ts` | done | — |
| D2 The clock in orchd's handlers and doctor | `packages/orch/src/daemon/server/handlers` and `doctor` | done | — |
| D3 The clock in store, queue, settings, format, commands and control | `packages/orch/src/queue.ts:70`; `store/store-identity.ts:18`; `store/spawn-registration.ts:39,50`; `backends/registration.ts:37` | not done | Thread `services.machine.now()` or a required `now` callback into each remaining clock read. |
| D4 The clock in agents, adapters, backends and daemon client | `packages/orch/src/backends/herdr/hud.ts:56,176`; `backends/held/index.ts:199` | not done | Inject and use the root `now` callback at these timestamp sites. |
| D1b The clock in orchd's core | `packages/orch/src/daemon/server/*.ts` | done | — |

Counts: W10-ts-clock.md D1 1 done/0 not done; D2 1/0; D3 0/1; D4 0/1. W10-ts-clock-d1.md D1b 1/0.

## W11-go-last.md

| task | site (path:line) | done or not | what is left (one exact edit) |
|---|---|---|---|
| X1 Processes in daemon client, backends and ownership | `packages/orch-go/internal/daemon/client/process.go:275,296`; `internal/backends/process.go:100`; `internal/backends/headless/index.go:397`; `internal/daemon/server/ownership.go:65` | not done | Replace each direct `exec.Command` with the injected process starter. |
| X2 Host identity and other processes | `packages/orch-go/internal/hosts/ssh.go:108`; `internal/util/link-dir.go:16`; `internal/util/start-token_unix.go:22`; `internal/adapters/claude-version.go:29`; `internal/notify/sinks/ding.go:88` | not done | Inject the required runner/starter in each listed process-launch site. |
| X3 Last environment and clock reads | `packages/orch-go/internal/adapters/opencode-session.go:223,234`; `internal/adapters/opencode-server.go:359`; `internal/daemon/client/reach.go:329`; `internal/daemon/client/registration.go:82`; `internal/notify/sinks/remediation.go:29`; `internal/store/connection.go:54,191`; `internal/store/write-queue.go:220,230`; `internal/settings/storage.go:125` | not done | Replace direct OS/time reads with required callbacks from services/state; use injected `now().Sub(t)` for elapsed time. |

Counts: X1 0 done, 1 not done; X2 0/1; X3 0/1.
