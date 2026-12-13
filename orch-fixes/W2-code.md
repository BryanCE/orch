Goal: a queued task's result reaches orchd's work loop before the done status that settles it. Code is under packages/orch/. Rule 13: no `as` casts, no `any`.

## T2 Send the result before the done status, in order
Root cause: extensions/claude/daemon.ts `report` sends a batch's requests in parallel (Promise.allSettled), and extensions/claude/mod.ts sends the done status before the result. orchd's work loop settles a task the moment status says done, with whatever result is stored then, so the result mail reads `null`.
Edit packages/orch/extensions/claude/daemon.ts:
- Replace `report` (about L120-125) so it sends the requests one after another, in order, and stops at the first that fails:
```ts
/** Send a batch in order, as orchd must apply it; distinguish an explicit refusal from an exchange that can be retried. */
export async function report($: Engine, options: DaemonOptions, requests: readonly Request[]): Promise<"accepted" | "refused" | "unreachable"> {
  for (const request of requests) {
    try {
      await call($, options, request.method, request.params, options.reportTimeoutMs);
    } catch (error: unknown) {
      return error instanceof RefusedError ? "refused" : "unreachable";
    }
  }
  return "accepted";
}
```
Edit packages/orch/extensions/claude/mod.ts:
- In the function that builds a turn's end reports (about L325), change `return [done, { method: "report-result", ... }];` so the result comes first: `return [{ method: "report-result", params: { key: session.key, result: { text, sessionPath, finishedAt, ...usage } } }, done];`
Edit packages/orch/test/claude-mod.test.ts, test "7: completion reports result and cumulative usage":
- Replace its last two lines (`const methods = ...` and the `expect(methods.indexOf("report-result")).toBeGreaterThan(...)`) with:
```ts
    const methods = f.all().map((line) => line.method);
    // The result lands before the done status that settles the run.
    expect(methods.indexOf("report-result")).toBeLessThan(methods.indexOf("report-status", methods.indexOf("report-result")));
```
Verify: extensions/claude/daemon.ts extensions/claude/mod.ts test/claude-mod.test.ts
Verify means: the repo's typecheck over packages/orch and oxlint on those three files, then from /home/bryan/orch run exactly `timeout 90 bun test packages/orch/test/claude-mod.test.ts packages/orch/test/claude-mod-daemon.test.ts` once. No other tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
