## I-inv-hosts-1 Host IDs are nonblank strings with no surrounding whitespace
Verdict: confirmed
Why: `isHostId` checks string, nonzero length, and exact equality to `trim()`; `hostIdFrom` throws otherwise (`packages/orch/src/host.ts:7-13`).
Model: non-string → false; empty string → false; nonempty string with surrounding whitespace → false; other nonempty string → true.
Pure function: `packages/orch/src/host.ts:isHostId`

## I-inv-hosts-2 Host OS is exactly linux, windows, or darwin
Verdict: confirmed
Why: `HOST_OS_VALUES` contains exactly those three members and `hostOsOf` maps `win32` to `windows`, and throws on other platform values (`packages/orch/src/types/host.ts:4`; `packages/orch/src/host.ts:21-25`).
Model: win32 → windows; darwin → darwin; linux → linux; every other platform → throw.
Pure function: `packages/orch/src/host.ts:hostOsOf`

## I-inv-hosts-3 WSL is Linux, not a fourth host OS
Verdict: confirmed
Why: `Host.os` is `HostOs`, with WSL represented by a separate boolean; `detectHost` returns `{ os: hostOs(), wsl: isWsl() }` (`packages/orch/src/types/host.ts:1-7`; `packages/orch/src/host.ts:68-70`).
Pure function: none

## I-inv-hosts-4 A published host ID is a truncated SHA-256 hash of the OS machine ID with the orch prefix
Verdict: confirmed
Why: `publishedHostId` hashes `orch-host:${machine}` with SHA-256 and slices 32 hex characters; `hostIdentity` uses it on `machineId(os)` (`packages/orch/src/hosts/identity.ts:39-41,53-55`).
Pure function: `packages/orch/src/hosts/identity.ts:publishedHostId`

## I-inv-hosts-5 Only an agent's recorded host may apply its relayed event to local state
Verdict: confirmed
Why: Agent-local updates are inside the `agentLocation(... )?.host === host.id` guard; `publishRelayed` is outside it (`packages/orch/src/daemon/server/host-events.ts:38-50`).
Pure function: none

## I-inv-hosts-6 A remotely ended or absent agent is represented as exited
Verdict: confirmed
Why: `stateThere` returns exited for absent, exited, or non-alive rows; otherwise it accepts only `isAgentState` values and returns null for invalid states (`packages/orch/src/daemon/server/host-events.ts:61-64`).
Model: absent → exited; `row.exited` → exited; `!row.alive` → exited; alive and valid state → that state; otherwise → null. `AgentState`: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown (`packages/orch/src/agent-state.ts:10-12`).
Pure function: `packages/orch/src/daemon/server/host-events.ts:stateThere` (private)

## I-inv-hosts-7 A peer orch must be a human-started harness session
Verdict: confirmed
Why: `isLeadingOrch` requires session kind and either null spawner or an operator spawner; `peerOrchs` requires peers enabled and a leading caller before listing other live eligible sessions (`packages/orch/src/daemon/server/peer-orchs.ts:18-22,48-57`).
Model: kind not session → false; session with null spawner → true; session with operator spawner → true; session with another spawner → false; peers disabled → throw; caller missing/unresolved/not leading → throw; otherwise return other live leading orchs with recorded live processes and views.
Pure function: `packages/orch/src/daemon/server/peer-orchs.ts:isLeadingOrch`

## I-inv-hosts-8 Peer views exclude the caller and dead agents
Verdict: confirmed
Why: Initial view selection removes `ownKey` and any presence for which `notDead` is false; requested keys and visibility are filtered afterward (`packages/orch/src/daemon/server/peer-view.ts:77-84`).
Pure function: none

## I-inv-misc-1 groupsNamed prefers exact id or label matches over case-insensitive label matches
Verdict: confirmed
Why: It returns exact id/label matches when nonempty, otherwise case-insensitive label matches (`packages/orch/src/groups.ts:5-9`).
Model: exact `id` or `label` matches → exact matches; otherwise case-insensitive label matches → those matches.
Pure function: `packages/orch/src/groups.ts:groupsNamed`

## I-inv-misc-2 Retry attempts are bounded by RetryPolicy.attempts
Verdict: confirmed
Why: Both functions loop only while `attempt < policy.attempts`; retry-requesting results return their value at the final attempt, non-retryable errors propagate unchanged, and exhausted thrown errors produce the exhausted error (`packages/orch/src/retry.ts:26-49,52-72`).
Model: operation returns without retry request → return value; requests retry before final attempt → wait and continue; requests retry on final attempt → return value; throws and `retryable` rejects → throw original error; throws otherwise before final attempt → wait and continue; attempts exhausted after errors → throw exhausted error.
Pure function: none (the exported functions include operations and waiting side effects)

## I-inv-misc-3 Notification delivery skips events outside the configured state filter
Verdict: confirmed
Why: `deliver` returns true before notifier lookup when state is undefined or excluded by `entry.on ?? NOTIFY_DEFAULT_ON` (`packages/orch/src/notify/router.ts:21,51-54`).
Model: state undefined → return true; state excluded by configured/default states → return true; state included → continue delivery checks.
Pure function: none
