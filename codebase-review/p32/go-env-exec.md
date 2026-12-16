# Go environment and process sites

## `internal/adapters`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/adapters/claude-version.go:29` | `runClaudeVersion` | Runs version binary with timeout context | `ctx` | adapter version probe via registry; no `types.Services` in chain found |
| `internal/adapters/opencode-server.go:359` | `serverEnv` | Inherits process environment | nothing | `opencodeServerOwner.start`; no `types.Services` in chain found |

## `internal/backends`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/backends/process.go:98` | `SystemOS.Spawn` | Starts requested argv | request | backend process role; created through backend registry from daemon setup |
| `internal/backends/process.go:126` | `mergedEnvironment` | Copies process environment | nothing | `SystemOS.Spawn` → backend process role; daemon setup |
| `internal/backends/headless/index.go:267` | `environmentWith` | Copies process environment | nothing | `launch` → `Spawn`; backend registry / daemon setup |
| `internal/backends/headless/index.go:393` | `startDetachedHeadless` | Starts requested argv | argv, opts, env, log file | `launch` → `Spawn`; backend registry / daemon setup |
| `internal/backends/held/index.go:295` | `processEnvironment` | Reads inherited environment | nothing | `heldLaunchEnv` → `HeldAgentEnv` or `StartHeldAgent`; backend registry / daemon setup |
| `internal/backends/herdr/hud.go:85` | `NewHerdrHud` | Copies process environment | clock, random, observer, logger | backend registry construction → daemon setup |

## `internal/commands`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/commands/lock.go:108` | lock command handler | Reads `SHELL` | `ctx`, command inputs; no `types.Services` | command `Run` dispatch → `cmd/orch/main` |
| `internal/commands/lock.go:136` | lock command handler | Copies process environment for child | `ctx`, command inputs; no `types.Services` | command `Run` dispatch → `cmd/orch/main` |
| `internal/commands/lock.go:174` | lock command handler | Scans process environment | `ctx`, command inputs; no `types.Services` | command `Run` dispatch → `cmd/orch/main` |
| `internal/commands/daemon.go:183` | daemon command handler | Reads environment for foreground daemon | `services` (`types.Services`) | command `Run` dispatch → `cmd/orch/main` |
| `internal/commands/daemon.go:186` | daemon command handler | Reads environment for daemonized process | `services` (`types.Services`) | command `Run` dispatch → `cmd/orch/main` |
| `internal/commands/signer.go:78` | signer command handler | Reads child process environment | `services` (`types.Services`), `ctx` | command `Run` dispatch → `cmd/orch/main` |

## `internal/daemon/client`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/daemon/client/registration.go:81` | environment builder | Copies process environment | nothing | registration setup called from daemon client; no `types.Services` in chain found |
| `internal/daemon/client/process.go:274` | `Daemonize` | Starts daemon entrypoint | entrypoint, args, env | `commands.daemon` (`types.Services`) / `reachDaemon` (`cmd/orch/main` path) |
| `internal/daemon/client/process.go:295` | `RunForeground` | Starts daemon entrypoint | entrypoint, args, env | `commands.daemon` (`types.Services`) |
| `internal/daemon/client/reach.go:329` | `reachDaemonEnvironment` | Copies process environment | nothing | `ReachDaemon` → command callers, including `cmd/orch/main` |

## `internal/daemon/server`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/daemon/server/rpc.go:1281` | `StartRpcServer` | Reads `HOME` and other environment values for endpoint paths | `ctx`, state, handlers, options | `daemon/orchd` startup → `cmd/orchd/main` |
| `internal/daemon/server/guard.go:17` | `GuardOf` | Passes environment lookup and snapshot to guard registry | `ctx`; state struct | daemon handlers; `cmd/orchd/main` initializes daemon state |
| `internal/daemon/server/ownership.go:60` | `NewDaemonOwner` | Captures child environment | probe; nothing for environment | daemon lifecycle callers → `daemon/orchd` → `cmd/orchd/main` |
| `internal/daemon/server/ownership.go:62` | `NewDaemonOwner` | Creates replacement process | probe; nothing for process creation | daemon lifecycle callers → `daemon/orchd` → `cmd/orchd/main` |
| `internal/daemon/server/handlers/tool-gate.go:94` | `gatedRuling` | Supplies environment lookup/snapshot and process runner to grant check | `ctx`; state struct | `GateToolCall` → RPC handler table → `cmd/orchd/main` |
| `internal/daemon/server/handlers/host-add.go:100` | `environOf` | Reads all environment entries | nothing | `ScanHost`/`HostKey`/authorization handler → RPC handler table → `cmd/orchd/main` |
| `internal/daemon/server/handlers/host-add.go:110` | `hostName` | Reads machine hostname | nothing | `ScanHost`/`HostKey`/authorization handler → RPC handler table → `cmd/orchd/main` |
| `internal/daemon/server/doctor/runner.go:376` | doctor grant check closure | Reads environment snapshot | `services` (`DoctorContext`) and `ctx` | `RunDoctor`; caller is doctor RPC handler → `cmd/orchd/main` |

## `internal/extensions`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/extensions/claude/hooks.go:240` | environment lookup helper | Looks up named process variable | nothing | Claude hook construction/use; no `types.Services` in chain found |

## `internal/hosts`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/hosts/ssh.go:108` | `SpawnRemoteOrch` | Starts SSH command | links and argv | `hosts/link` operations; daemon/command callers (some carry `types.Services`) |
| `internal/hosts/identity.go:36` | `commandMachineID` | Runs machine-ID command | command, args, pattern | `HostIdentity` → many daemon/service callers; `cmd/orchd/main` initializes daemon |
| `internal/hosts/identity.go:83` | `isWsl` | Reads `WSL_DISTRO_NAME` | nothing | `HostIdentity` → many daemon/service callers; `cmd/orchd/main` initializes daemon |
| `internal/hosts/identity.go:107` | `HostIdentity` | Reads hostname | nothing | direct daemon/service callers; `cmd/orchd/main` initializes daemon |

## `internal/notify`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/notify/sinks/remediation.go:29` | `NotifierRemediation` | Checks WSL environment flag | id, command, declared OS; no environment function | notifier construction/call; no `types.Services` in chain found |
| `internal/notify/sinks/ding.go:90` | `ExecSoundRunner` | Starts sound player with context | `ctx` | `PlayDing` receives runner; notification service caller → daemon setup |

## `internal/processidentity`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/processidentity/processtest/child.go:18` | child test-process helper | Starts current test binary | test name; nothing injectable | test helper only; no production `Services`/main caller |
| `internal/processidentity/processtest/child.go:19` | child test-process helper | Copies environment for child | test name; nothing injectable | test helper only; no production `Services`/main caller |
| `internal/processidentity/processtest/child.go:44` | child test-process helper | Reads test marker variable | nothing | test helper only; no production `Services`/main caller |

## `internal/pty`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/pty/pty_unix.go:58` | `spawn` | Starts requested PTY command | request, logger | `NodePtyProvider.Spawn`; daemon pty provider → `cmd/orchd/main` |
| `internal/pty/node-pipes.go:22` | `NodePipes` | Starts requested piped process | request, logger | `daemon/orchd` pty provider → `cmd/orchd/main` |

## `internal/run`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/run/run.go:35` | `Exec` | Starts requested process with context | `ctx`, command | callers pass it as runner (e.g. tool-gate); RPC handler chain → `cmd/orchd/main` |

## `internal/util`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/util/start-token_unix.go:22` | `PsField` | Runs `ps` for process metadata with context | pid, field, internally created `ctx` | process identity probes → daemon/client or daemon setup → `cmd/orchd/main` |
| `internal/util/link-dir.go:16` | `LinkDir` | Starts Windows junction command | target, link | setup skills command → `cmd/orch/main` |

## `internal/services`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `internal/services/services.go:63` | service builder | Reads WSL environment flag for host detection | service-construction inputs; `osValue`, release | `cmd/orch/main` or `cmd/orchd/main` construction path |

## `cmd/orch-ding`

| file:line | enclosing function | fact read | already receives | nearest caller holding Services or `cmd/.../main` |
|---|---|---|---|---|
| `cmd/orch-ding/main.go:84` | `main` | Reads log-path environment variable | nothing | `cmd/orch-ding/main` |
| `cmd/orch-ding/main.go:96` | `main` | Starts requested player process with context | `ctx` | `cmd/orch-ding/main` |

## Package totals

- `internal`: 42 sites. A parameter at `internal`'s entry cannot reach all sites: it is not a Go package boundary and sites span independent packages/entry paths.
- `cmd/orch-ding`: 2 sites. One parameter at `main` would reach both sites if passed to the helpers/calls.
