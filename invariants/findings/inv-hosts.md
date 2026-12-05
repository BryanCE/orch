## I-inv-hosts-1 Host IDs are nonblank strings with no surrounding whitespace
Statement: `isHostId` accepts exactly strings with `length > 0` and `trim() === value`; `hostIdFrom` refuses all others.
Kind: decision
Enforced at: `packages/orch/src/host.ts:7`, `packages/orch/src/host.ts:12`
Relied on at: `packages/orch/src/hosts/identity.ts:42`
Tested by: `host.test.ts`, `host-identity.test.ts`
Strength: enforced
Domain: all JavaScript values
Model: non-string → false; empty string → false; nonempty string with surrounding whitespace → false; other nonempty string → true.

## I-inv-hosts-2 Host OS is exactly linux, windows, or darwin
Statement: `HostOs` is restricted to `HOST_OS_VALUES`; `hostOsOf` maps `win32` to `windows`, `darwin` to `darwin`, `linux` to `linux`, and throws for other platforms.
Kind: decision
Enforced at: `packages/orch/src/types/host.ts:4`, `packages/orch/src/host.ts:21`
Relied on at: `packages/orch/src/host.ts:26`
Tested by: `host.test.ts`
Strength: enforced
Domain: `HOST_OS_VALUES`: `linux`, `windows`, `darwin`; Node platform input
Model: `win32 → windows`; `darwin → darwin`; `linux → linux`; every other platform → throw.

## I-inv-hosts-3 WSL is Linux, not a fourth host OS
Statement: WSL status is represented separately from `Host.os`; `detectHost` returns the OS plus the WSL flag.
Kind: structural
Enforced at: `packages/orch/src/types/host.ts:1`, `packages/orch/src/types/host.ts:6`, `packages/orch/src/host.ts:68`
Relied on at: `packages/orch/src/hosts/identity.ts:59`
Tested by: `host.test.ts`
Strength: enforced

## I-inv-hosts-4 A published host ID is a truncated SHA-256 hash of the OS machine ID with the orch prefix
Statement: `publishedHostId` hashes `orch-host:${machine}` with SHA-256 and publishes the first 32 hex characters; the raw machine ID is not the published ID.
Kind: structural
Enforced at: `packages/orch/src/hosts/identity.ts:39-41`
Relied on at: `packages/orch/src/hosts/identity.ts:53`
Tested by: `host-identity.test.ts`
Strength: enforced

## I-inv-hosts-5 Only an agent's recorded host may apply its relayed event to local state
Statement: `applyHostEvent` mutates the agent's local status, end state, and screen only when `agentLocation(directory, event.key)?.host === host.id`; event publication occurs regardless.
Kind: decision
Enforced at: `packages/orch/src/daemon/server/host-events.ts:38-47`
Relied on at: `packages/orch/src/daemon/server/host-events.ts:49`
Tested by: `host-events.test.ts`
Strength: enforced

## I-inv-hosts-6 A remotely ended or absent agent is represented as exited
Statement: `stateThere` returns `exited` when the row is absent, marked exited, or not alive; otherwise it returns a valid `AgentState`, or null for an invalid/unknown state.
Kind: decision
Enforced at: `packages/orch/src/daemon/server/host-events.ts:61-64`
Relied on at: `packages/orch/src/daemon/server/host-events.ts:94-100`
Tested by: `host-reconcile.test.ts`
Strength: enforced
Domain: row absent; `exited`; `alive`; `AgentState`; invalid or missing row state
Model: absent → exited; `row.exited` → exited; `!row.alive` → exited; alive and `isAgentState(row.state)` → row.state; otherwise → null.

## I-inv-hosts-7 A peer orch must be a human-started harness session
Statement: `isLeadingOrch` accepts only `kind === "session"` whose spawner is null or an operator; `peerOrchs` refuses when the switch is off or the caller is not leading.
Kind: decision
Enforced at: `packages/orch/src/daemon/server/peer-orchs.ts:18-22`, `packages/orch/src/daemon/server/peer-orchs.ts:30-42`
Relied on at: `packages/orch/src/daemon/server/peer-orchs.ts:48-54`
Tested by: `peer-orchs.test.ts`
Strength: enforced
Domain: row kind; `spawnedBy` null, operator, or other agent; `fleet.orch_peers` boolean
Model: kind not session → false; session with null spawner → true; session with operator spawner → true; session with any other spawner → false; peers disabled → throw; caller unresolved/not leading → throw; otherwise list eligible peers.

## I-inv-hosts-8 Peer views exclude the caller and dead agents
Statement: `peerView` includes only views whose id differs from `ownKey` and whose presence is `notDead`, then applies requested-key and visibility filters.
Kind: decision
Enforced at: `packages/orch/src/daemon/server/peer-view.ts:77-80`
Relied on at: `packages/orch/src/daemon/server/peer-view.ts:82-84`
Tested by: `peer-lease-visibility.test.ts`, `peer-project-scope.test.ts`
Strength: enforced

## Questions
