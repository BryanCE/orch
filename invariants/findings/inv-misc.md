## I-inv-misc-1 groupsNamed prefers exact id or label matches over case-insensitive label matches
Statement: `groupsNamed(groups, target)` returns all groups whose `id` or `label` exactly equals `target` when at least one exists; only when there are no exact matches does it return groups whose label matches case-insensitively.
Kind: decision
Enforced at: `packages/orch/src/groups.ts:5-9`
Relied on at: `packages/orch/src/groups.ts:3`
Tested by: none
Strength: enforced
Domain: any `BackendGroup[]` and string `target`
Model: exact `id` or `label` matches → exact matches; otherwise case-insensitive label matches → those matches.

## I-inv-misc-2 Retry attempts are bounded by RetryPolicy.attempts
Statement: `retryingAsync` and `retryingSync` invoke the operation no more than `policy.attempts` times; a final retryable failure throws an exhausted error, while a non-retryable error is thrown unchanged.
Kind: state-machine
Enforced at: `packages/orch/src/retry.ts:31-51`, `packages/orch/src/retry.ts:54-74`
Relied on at: `packages/orch/src/retry.ts:27-29`
Tested by: none
Strength: enforced
Domain: asynchronous or synchronous operation; `policy.attempts`; optional `policy.retryable`
Model: each attempt succeeds without a retry-requesting result → return value; retry-requesting result before final attempt → wait then continue; retry-requesting result on final attempt → return value; operation throws and `retryable` rejects → throw original error; operation throws otherwise before final attempt → wait then continue; attempts exhausted by errors → throw exhausted error.

## I-inv-misc-3 Notification delivery skips events outside the configured state filter
Statement: `NotifierRegistry.deliver` returns `true` without looking up or invoking a notifier when `eventState(event)` is undefined or is not in `entry.on ?? NOTIFY_DEFAULT_ON`.
Kind: decision
Enforced at: `packages/orch/src/notify/router.ts:21`, `packages/orch/src/notify/router.ts:51-53`
Relied on at: `packages/orch/src/notify/router.ts:97-103`
Tested by: none
Strength: enforced
Domain: `eventState(event)` values; `NotifyEntry.on`; `NOTIFY_DEFAULT_ON`
Model: state undefined → return true; state not included in configured/default states → return true; state included → continue delivery checks.

## Questions
