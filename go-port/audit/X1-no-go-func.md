| TypeScript symbol `file:line` | Go files of pair | Verdict with evidence |
|---|---|---|
| `packages/orch/src/acp/entries.ts:12` `acpEntryBuilder` | `packages/orch-go/internal/acp/entries.go` | renamed: `NewAcpEntryBuilder` constructs the corresponding builder (`internal/acp/entries.go:75`). |
| `packages/orch/src/adapters/pi.ts:437` `bridgeModelArgv` | `packages/orch-go/internal/adapters/pi.go` | renamed: `bridgeModelArgv` builds the same model flags (`internal/adapters/pi.go:108`). |
| `packages/orch/src/adapters/pi.ts:84` `parsePiModelsOutput` | `packages/orch-go/internal/adapters/pi.go` | renamed: `parsePiModelsOutput` parses the same model table (`internal/adapters/pi.go:114`). |
| `packages/orch/src/adapters/pi.ts:120` `settingsDefaultModel` | `packages/orch-go/internal/adapters/pi.go` | renamed: `settingsDefaultModel` resolves the same settings model (`internal/adapters/pi.go:149`). |
| `packages/orch/src/adapters/pi.ts:68` `toolPolicyArgv` | `packages/orch-go/internal/adapters/pi.go` | renamed: `toolPolicyArgv` builds the same tool policy flags (`internal/adapters/pi.go:90`). |
| `packages/orch/src/backends/herdr/wire.ts:65` `herdrReply` | `packages/orch-go/internal/backends/herdr/wire.go` | typescript-only: this is a generic Zod schema-preprocessing combinator; Go has per-reply parsers rather than a generic schema wrapper (for example, `internal/backends/herdr/wire.go:266`). |
| `packages/orch/src/cli/spec.ts:25` `UsageError` | `packages/orch-go/internal/cli/usage.go` | renamed: `UsageErrorFor` constructs the usage refusal (`internal/cli/usage.go:94`). |
| `packages/orch/src/commands/spawn/flags.ts:65` `worktreeFlags` | `packages/orch-go/internal/commands/spawn/flags.go` | renamed: `WorktreeFlagsOf` extracts the same flags (`internal/commands/spawn/flags.go:66`). |
| `packages/orch/src/commands/status/options.ts:22` `CallerScope` | `packages/orch-go/internal/commands/status/options.go` | renamed: `CallerScopeOf` derives the corresponding scope (`internal/commands/status/options.go:54`). |
| `packages/orch/src/daemon/client/report-session.ts:7` `PresenceSession` | `packages/orch-go/internal/daemon/client/report-session.go` | renamed: `ResolvePresenceSession` resolves the reporting session (`internal/daemon/client/report-session.go:48`). |
| `packages/orch/src/daemon/server/governance.ts:47` `governedParams` | `packages/orch-go/internal/daemon/server/governance.go` | renamed: `governedParams` performs the same local/peer governance selection (`internal/daemon/server/governance.go:65`). |
| `packages/orch/src/daemon/server/governance.ts:27` `stampGovernance` | `packages/orch-go/internal/daemon/server/governance.go` | renamed: `stampGovernance` stamps the same actor fields (`internal/daemon/server/governance.go:17`). |
| `packages/orch/src/daemon/server/handlers/peer.ts:44` `peerHandlers` | `packages/orch-go/internal/daemon/server/handlers/peer.go` | renamed: `NewPeerHandlers` creates the corresponding peer handlers (`internal/daemon/server/handlers/peer.go:71`). |
| `packages/orch/src/daemon/server/launch-policy.ts:39` `launchPolicy` | `packages/orch-go/internal/daemon/server/launch/launch-policy.go` | renamed: `launchPolicy` computes the equivalent launch policy (`internal/daemon/server/launch/launch-policy.go:47`). |
| `packages/orch/src/daemon/server/phase-clock.ts:2` `PhaseClock` | `packages/orch-go/internal/daemon/server/phase-clock.go` | renamed: `NewPhaseClock` constructs the phase clock (`internal/daemon/server/phase-clock.go:14`). |
| `packages/orch/src/daemon/server/replay.ts:15` `eventLogId` | `packages/orch-go/internal/daemon/server/replay.go` | renamed: `EventLogID` builds the same store-and-build identity (`internal/daemon/server/replay.go:18`). |
| `packages/orch/src/daemon/server/spawn/admission.ts:28` `LiveFleet` | `packages/orch-go/internal/daemon/server/spawn/admission/admission.go` | renamed: `LiveFleetOf` reads the views and presence into the equivalent fleet (`internal/daemon/server/spawn/admission/admission.go:32`). |
| `packages/orch/src/daemon/server/spawn/plan.ts:108` `worktreeIntent` | `packages/orch-go/internal/daemon/server/spawn/plan.go` | renamed: `WorktreeIntentOf` builds the same worktree intent (`internal/daemon/server/spawn/plan.go:131`). |
| `packages/orch/src/daemon/server/terminal-relaunch.ts:17` `InputPane` | `packages/orch-go/internal/daemon/server/terminal-relaunch.go` | renamed: `InputPaneOf` resolves the equivalent input-capable pane (`internal/daemon/server/terminal-relaunch.go:30`). |
| `packages/orch/src/host.ts:23` `hostOs` | `packages/orch-go/internal/host/host.go` | renamed: `HostOsCurrent` returns the current runtime OS (`internal/host/host.go:82`). |
| `packages/orch/src/host.ts:35` `hostShell` | `packages/orch-go/internal/host/host.go` | renamed: `HostShellOf` returns the shell argv for an OS (`internal/host/host.go:106`). |
| `packages/orch/src/host.ts:42` `hostShellDialect` | `packages/orch-go/internal/host/host.go` | renamed: `HostShellDialectOf` returns the shell dialect (`internal/host/host.go:114`). |
| `packages/orch/src/hosts/identity.ts:70` `boxHostIds` | `packages/orch-go/internal/hosts/identity.go` | renamed: `BoxHostIDs` returns the OS-visible hosts on the box (`internal/hosts/identity.go:121`). |
| `packages/orch/src/identity/launch.ts:7` `LaunchCredential` | `packages/orch-go/internal/identity/launch/launch.go` | renamed: `ReadLaunchCredential` reads and classifies the launch credential (`internal/identity/launch/launch.go:27`). |
| `packages/orch/src/notify/sinks.ts:68` `DesktopTier` | `packages/orch-go/internal/notify/sinks.go` | renamed: `FirstDesktopTier` selects the first available desktop tier (`internal/notify/sinks.go:145`). |
| `packages/orch/src/policy/capacity.ts:79` `fleetCapacity` | `packages/orch-go/internal/policy/capacity.go` | renamed: `FleetCapacityOf` computes fleet, space, and host capacity (`internal/policy/capacity.go:149`). |
| `packages/orch/src/protocol/methods.ts:566` `isRpcMethod` | `packages/orch-go/internal/protocol/wire/methods.go` | renamed: `IsRPCMethod` validates RPC method names (`internal/protocol/wire/methods.go:19`). |

Not checked: X2–X5, U1–U5, R1–R6, P1–P2.
