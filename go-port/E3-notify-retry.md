# E3: one notification builder in TypeScript, one retry wait

Paths are under `packages/orch/`. Verify with `bunx oxlint <files>` from the repo root. Do not run `tsc`, `bun check` or `bun test`: the lead runs them.

## T1 notificationFor in src/agent/tools.ts
Go builds an agent's state-change notification in one function, `notificationFor` in `internal/agent/tools.go`. This is its TypeScript twin.
Edit `src/agent/tools.ts`, as a module-level function before the function that holds the two literals (L143 and L415), with `state`'s parameter type being the type the `state` variable has there:
```ts
/** The state-change notification for the agent whose presence state is state. */
function notificationFor(state: <that type>, oldState: AgentState, newState: AgentState, task: string, ts: string): BridgeNotification {
  return {
    key: state.key,
    space: undefined,
    agent: state.label ?? state.agent,
    tab: state.tabLabel,
    model: state.model ? `${state.model.id}:${state.thinking ?? ""}`.replace(/:$/, "") : null,
    oldState,
    newState,
    task,
    ts,
  };
}
```
importing `AgentState` as a type the way this file's neighbours do, and keeping any other field the two literals set today.
- L143: `const notificationEvent = notificationFor(state, askingPreviousState ?? "working", "asking", \`Q: ${params.question}\`, ts);`
- L415: `notify(notificationFor(state, state.state, "blocked", notificationSummary, new Date().toISOString()));`
Verify: src/agent/tools.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 one wait after a failed attempt in src/retry.ts
Edit `src/retry.ts`, before `retrying` (the async one, L22):
```ts
/** The wait before the attempt after a failed one, or null when the policy has none left. Throws error when the policy does not retry it. */
function waitAfterFailure(policy: RetryPolicy, attempt: number, error: unknown): number | null {
  if (policy.retryable !== undefined && !policy.retryable(error)) throw error;
  return attempt < policy.attempts - 1 ? waitMs(policy, attempt) : null;
}
```
- `retrying`'s catch body becomes `last = error;`, `const delay = waitAfterFailure(policy, attempt, error);`, `if (delay !== null) await (options.sleepAsync?.(delay) ?? sleep(delay));`.
- `retryingSync`'s catch body becomes `last = error;`, `const delay = waitAfterFailure(policy, attempt, error);`, `if (delay !== null) (options.sleepSync ?? sleepSync)(delay);`.
Verify: src/retry.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
