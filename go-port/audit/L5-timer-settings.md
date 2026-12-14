# L5: timer-setting reads

Settings keys and schema declarations in `packages/orch/src/settings/schema.ts`:

- `timeouts.reset_poll_ms`: line 293.
- `timeouts.spawn_attach_poll_ms`: line 290.
- `links.ping_interval_ms`: line 344.
- `links.retry_floor_ms`: line 348.
- `daemon.liveness_poll_ms`: line 356.

## `timeouts.reset_poll_ms`

- TypeScript `packages/orch/src/daemon/server/terminal-relaunch.ts:31` reads the current value into `pollMs`; `:32` passes it as `delayMs` to `retryingAsync`.
- TypeScript `packages/orch/src/daemon/server/handlers/lifecycle.ts:267` reads it into `pollMs`; `:272` uses it as timestamp slack in the `idleAfterClear` predicate.
- Go `packages/orch-go/internal/daemon/server/terminal-relaunch.go:50` reads it into `pollMs`; `:51` passes it as `DelayMs` to `retry.RetryingAsync`.
- Go `packages/orch-go/internal/daemon/server/handlers/lifecycle.go:541` reads it into `pollMs`; `:549` uses it as timestamp slack in the `idleAfterClear` predicate.

## `timeouts.spawn_attach_poll_ms`

- TypeScript `packages/orch/extensions/claude/hooks.ts:118` reads it into `pollMs`; `:116-119` passes it to `reportUntilAccepted` for status-report retries.
- TypeScript `packages/orch/src/adapters/opencode-session.ts:90` reads it into `pollMs`; `:109` passes it to `sleep` between model-list retries.
- Go `packages/orch-go/internal/extensions/claude/hooks.go:299` reads it into `PollMs`; `:295-300` passes it to `client.ReportUntilAccepted` for status-report retries.
- Go `packages/orch-go/internal/adapters/opencode-session.go:123` reads it into `poll`; `:170` passes it to `time.NewTimer` between model-list retries.

## `links.ping_interval_ms`

- TypeScript `packages/orch/src/hosts/link.ts:602` reads the setting and passes it to `setInterval` for the link ping tick.
- Go `packages/orch-go/internal/hosts/link/link.go:1296` reads it and passes it to `time.NewTicker` for the link ping tick.

## `links.retry_floor_ms`

- TypeScript `packages/orch/src/hosts/link.ts:273` reads it from the current delivery's `links` settings and passes it to `waitToRedial` when a connect attempt fails during delivery.
- TypeScript `packages/orch/src/hosts/link.ts:656` reads it in the exponential retry ceiling used by `scheduleRetry`.
- Go `packages/orch-go/internal/hosts/link/link.go:442` reads it and passes it to `sleep` between failed connects during delivery.
- Go `packages/orch-go/internal/hosts/link/link.go:1381` reads it in the exponential retry ceiling used by `scheduleRetryLocked`.

## `daemon.liveness_poll_ms`

- TypeScript `packages/orch/src/daemon/server/orchd.ts:282` reads the setting into `livenessPollMs`; `:283` passes it to `startLivenessTick`.
- Go `packages/orch-go/internal/daemon/server/orchd/orchd.go:611` reads the setting from `daemonSettings` and passes it to `server.StartLivenessTick`.

## DEAD settings

None. Every listed setting is read by runtime code on both sides.
