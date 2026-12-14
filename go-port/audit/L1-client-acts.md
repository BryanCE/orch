# L1: client code that acts on the machine

The layers rule says: “A client parses or collects input, calls orchd over RPC, and shows the answer.”

## `todo.md:219` — identity imports

These locations import `internal/identity`; the quoted call is the corresponding current use. The RPC methods listed are already present in `packages/orch/src/protocol/methods.ts`.

| File:line | Current call | Daemon method | Finding |
|---|---|---|---|
| `internal/commands/whoami.go:12` | `identity.CallerCredential(os.Getenv)` | `self` (`WhoAmI` calls it) | `MOVE self` |
| `internal/commands/agent-read.go:10` | `wire.AgentReadCall(...)` with `CallerParam()` | `agent-read` | `MOVE agent-read` |
| `internal/commands/resolve.go:10` | `wire.ResolveTargetCall(...)` / `wire.ResolveLifecycleCall(...)` | `resolve-target`, `resolve-lifecycle`, and `owned-agents` | `MOVE resolve-target` |
| `internal/commands/orchs.go:14` | `wire.OrchsCall(...)`, `wire.OrchPairCall(...)`, `wire.OrchUnpairCall(...)` | `orchs`, `orch-pair`, `orch-unpair` | `MOVE orchs` |
| `internal/commands/attach.go:25` | `wire.AttachScreenCall(...)` | `attach-screen` | `MOVE attach-screen` |
| `internal/commands/runs.go:13` | `wire.RunsCall(...)` | `runs` | `MOVE runs` |
| `internal/commands/daemon.go:17` | `json.Marshal(identity.CallerCredential(os.Getenv))` | No single method: `governed` overlays caller credentials onto the requested call. | `ALLOWED` — the client collects request input and calls orchd, per the quoted layers sentence. |
| `internal/commands/self.go:12` | `identity.CallerCredential(os.Getenv)` passed to `WhoAmI` | `self` | `MOVE self` |
| `internal/commands/lifecycle/index.go:16` | `wire.AgentWaitCall(...)` | `agent-wait` | `MOVE agent-wait` |
| `internal/commands/lifecycle/close/close.go:17` | `wire.CloseTargetsCall(...)` | `close-targets` | `MOVE close-targets` |
| `internal/commands/verbs/host.go:20` | `wire.HostScanCall(...)`, `wire.HostAuthorizeParams{...}`, `wire.HostTrustCall(...)` | `host-scan`, `host-authorize`, `host-trust` | `MOVE host-scan` |

The listed import-line references do not all match current imports: `agent-read.go`, `resolve.go`, `orchs.go`, `runs.go`, `lifecycle/index.go`, `lifecycle/close/close.go`, and `verbs/host.go` do not currently import `internal/identity`; their live RPC calls are shown above. Their corresponding call sites already use daemon methods rather than acting on the machine directly.

## `todo.md:226` — machine actions

| File:line | Current call | Daemon method | Finding |
|---|---|---|---|
| `internal/commands/lock.go:98` | `child.Start()` in `startShell`, after `startShell(ctx, shellPath(), "-c", command)` | `command-lock` exists for lock arbitration, but no method executes the shell command | `NEW METHOD` |
| `internal/daemon/client/process.go:303-326` | `cmd.Start()` in `Daemonize` and `RunForeground` | No daemon-start method exists in `methods.ts` | `NEW METHOD` |
| `internal/daemon/client/reach.go:213` | `os.Open(orchlog.LogFile(directory))` | No method reads the orch log | `NEW METHOD` |

## Go layers baseline

`packages/orch-go/layers-baseline.json` has one load: `internal/daemon/client/process.go -> internal/processidentity`. It is the import at `internal/daemon/client/process.go:17`.
