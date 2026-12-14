| Timer (`file:line`) | Primitive | What it waits for | Delay and source | Existing event/function |
|---|---|---|---|---|
| `packages/orch/src/daemon/server/acp-probe.ts:13` | `setTimeout` | ACP initialization reply | `timeoutMs` argument | none found |
| `packages/orch/src/daemon/server/handlers/lifecycle.ts:274` | `retryingAsync` | Agent status becomes idle after clear | `reset_poll_ms` setting; up to `reset_ready_ms` setting | `acceptStatusReport` (`packages/orch/src/daemon/server/status-report.ts:88`) |
| `packages/orch/src/daemon/server/handlers/wait.ts:20` | `retryingAsync` | Agent reports the requested status | `reset_poll_ms` setting; bounded by `timeoutMs` argument | `acceptStatusReport` (`packages/orch/src/daemon/server/status-report.ts:88`) |
| `packages/orch/src/daemon/server/held-ending.ts:34` | `setTimeout` | Restart callback before ending held agents and re-executing orchd | 10 ms literal | none found |
| `packages/orch/src/daemon/server/loop-watchdog.ts:35` | `setInterval` | Next event-loop-delay sample | `intervalMs` argument (`logging.stall_poll_ms` setting at `packages/orch/src/daemon/server/orchd.ts:250`) | none found |
| `packages/orch/src/daemon/server/orchd.ts:275` | `setInterval` | Next outbox drain attempt | `daemon.outbox_drain_ms` setting | `drainOutbox` (`packages/orch/src/daemon/server/outbox.ts:130`) |
| `packages/orch/src/daemon/server/question-waiters.ts:19` | `setTimeout` | A question changes or the requested wait elapses | `waitMs` argument | `questionsChanged` (`packages/orch/src/daemon/server/question-waiters.ts:4`) |
| `packages/orch/src/daemon/server/rpc.ts:330` | `setTimeout` | Await-pushes receives a push or its requested wait elapses | `request.params.waitMs` | Incoming push handlers `watcher.push` / `push` (`packages/orch/src/daemon/server/rpc.ts:294`, `:313`) |
| `packages/orch/src/daemon/server/session-agents.ts:224` | `sleep` | Session close or process exit during session shutdown | `timeouts.session_close_ms` setting | `process.exited` promise (`packages/orch/src/daemon/server/session-agents.ts:224`); no session-close event handler found |
| `packages/orch/src/daemon/server/status-report.ts:251` | `setInterval` | Next agent-process liveness and retention pass | `intervalMs` argument (`daemon.liveness_poll_ms` setting at `packages/orch/src/daemon/server/orchd.ts:243`) | none found |
| `packages/orch/src/daemon/server/terminal-relaunch.ts:32` | `retryingAsync` | Shell prompt is detected | `reset_poll_ms` setting; bounded by `reset_ready_ms` setting | none found |
| `packages/orch/src/daemon/server/terminal-relaunch.ts:38` | `sleep` | Abort-gap delay after Escape before command input | `timeouts.abort_gap_ms` setting | none found |
| `packages/orch/src/daemon/server/update.ts:26` | `AbortSignal.timeout` | Registry fetch completes or times out | `update.fetch_timeout_ms` setting | Fetch completion (`checkRelease`, `packages/orch/src/daemon/server/update.ts:19`); no separate completion event function found |
| `packages/orch/src/daemon/server/wake.ts:32` | `setTimeout` | Wake signal, abort, or timeout | `timeoutMs` argument | `wake` (`packages/orch/src/daemon/server/wake.ts:23`); abort event listener (`packages/orch/src/daemon/server/wake.ts:33`) |
| `packages/orch/src/hosts/link.ts:269` | `setTimeout` | Link reconnects after a failed connection attempt | `links.retry_floor_ms` setting | none found |
| `packages/orch/src/hosts/link.ts:293` | `setTimeout` | Far orchd answers an RPC request | `links.request_timeout_ms` + `waitMs` argument | `receive` (`packages/orch/src/hosts/link.ts:405`) |
| `packages/orch/src/hosts/link.ts:490` | `setTimeout` | Far orchd sends its host greeting | `links.request_timeout_ms` setting | `receive` (`packages/orch/src/hosts/link.ts:405`) |
| `packages/orch/src/hosts/link.ts:599` | `setInterval` | Next host-link ping / silence check | `links.ping_interval_ms` setting | none found |
| `packages/orch/src/hosts/link.ts:657` | `setTimeout` | Next host-link retry | Randomized backoff from `links.retry_after_loss_ms`, `links.retry_floor_ms`, `links.retry_cap_ms` settings | none found |
