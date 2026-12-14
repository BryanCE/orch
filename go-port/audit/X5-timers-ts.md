# X5 timers left to replace outside orchd, TypeScript side

| file:line | primitive | waits for | delay and source | existing event that says the same thing |
|---|---|---|---|---|
| `packages/orch/extensions/claude/daemon.ts:164` | `sleep` | orchd to answer a pending question | `options.retryMs` (plugin option) | none found |
| `packages/orch/extensions/claude/mod.ts:91` | `sleep` | orchd to accept a report batch | `daemon.retryMs` (plugin option) | none found |
| `packages/orch/extensions/claude/mod.ts:113` | `sleep` | more session events to join the report batch | `session.daemon.eventBatchMs` (plugin option) | none found |
| `packages/orch/extensions/claude/mod.ts:128` | `sleep` | orchd to accept the session-start status report | `session.daemon.retryMs` (plugin option) | none found |
| `packages/orch/extensions/claude/mod.ts:210` | `sleep` | orchd to answer the long-poll request after an error | `session.daemon.retryMs` (plugin option) | none found |
| `packages/orch/extensions/pi/monitor/watch.ts:70` | `setTimeout` | watched command's configured timeout | `spec.timeoutMs` (watch spec) | command completion: `packages/orch/extensions/pi/monitor/watch.ts:63` |
| `packages/orch/extensions/pi/monitor/watch.ts:102` | `setTimeout` | output lines to accumulate into a batch | `this.limits.batchMs` (watch limits) | output arrival: `packages/orch/extensions/pi/monitor/watch.ts:95` |
| `packages/orch/extensions/pi/seat/ui/takeover.ts:336` | `setTimeout` | repaint after a burst of transcript changes | 50 ms (literal) | view subscription callback: `packages/orch/extensions/pi/seat/ui/takeover.ts:316` |
| `packages/orch/extensions/pi/ui/live-render.ts:11` | `setInterval` | elapsed-time display refresh | `TICK_MS`, 1000 ms: `packages/orch/extensions/pi/ui/live-render.ts:4` | view subscription redraw: `packages/orch/extensions/pi/seat/ui/takeover.ts:96` |
| `packages/orch/src/adapters/model-catalogue.ts:96` | `retryingAsync` | harness model catalogue command to succeed | `CATALOGUE_RETRY` (2 attempts, 500 ms initial delay, 2× backoff): `packages/orch/src/adapters/model-catalogue.ts:26` | none found |
| `packages/orch/src/adapters/opencode-server.ts:107` | `setTimeout` | opencode server to announce its listening URL | `timeoutMs` argument from `settings.timeouts.server_ready_ms`: `packages/orch/src/adapters/opencode-server.ts:292` | stdout data/read: `packages/orch/src/adapters/opencode-server.ts:88` |
| `packages/orch/src/adapters/opencode-server.ts:218` | `setTimeout` | event stream to produce its next activity chunk | `settings.silence_ms` | stream activity: `packages/orch/src/adapters/opencode-server.ts:211` |
| `packages/orch/src/adapters/opencode-server.ts:237` | `sleep` | reconnect after opencode event stream ends | `settings.reconnect_ms` | stream end/error: `packages/orch/src/adapters/opencode-server.ts:207` |
| `packages/orch/src/adapters/opencode-server.ts:324` | `setTimeout` | last borrower to borrow the server again before shutdown | `settings.servers.idle_ms` | new borrow: `packages/orch/src/adapters/opencode-server.ts:272` |
| `packages/orch/src/adapters/opencode-session.ts:109` | `sleep` | requested model to appear in opencode's catalogue | `pollMs` from `context.settings.timeouts.spawn_attach_poll_ms`: `packages/orch/src/adapters/opencode-session.ts:91` | none found |
| `packages/orch/src/agent/daemon-client.ts:120` | `setTimeout` | daemon link reconnect attempt | effective `daemon.bridge_reconnect_ms` setting: `packages/orch/src/agent/daemon-client.ts:111` | socket close: `packages/orch/src/agent/daemon-client.ts:142` |
| `packages/orch/src/agent/model-control.ts:44` | `retryingAsync` | requested model to appear in the harness registry | `DEFAULT_REGISTRY_RETRY` (8 attempts, 250 ms initial delay, no backoff): `packages/orch/src/agent/model-control.ts:20` | none found |
| `packages/orch/src/agent/tools.ts:162` | `setInterval` | repeat notification while an orch question remains open | 60 seconds (`MS_PER_SECOND`): `packages/orch/src/agent/tools.ts:162` | answer/abort settles the wait: `packages/orch/src/agent/tools.ts:166` |
| `packages/orch/src/commands/daemon.ts:48` | `retryingAsync` | daemon status response, including a new start | 50 ms delay, 100 attempts: `packages/orch/src/commands/daemon.ts:48` | none found |
| `packages/orch/src/commands/lock.ts:34` | `sleep` | command lock to become available | `services.settings.current().timeouts.lock_poll_ms` | none found |
| `packages/orch/src/commands/spawn/models.ts:34` | `retryingAsync` | model pin RPC to succeed while bridge registers | `MODEL_PIN_RETRY` (5 attempts, 200 ms initial delay, 2× backoff): `packages/orch/src/commands/spawn/models.ts:30` | none found |
| `packages/orch/src/commands/spawn/report.ts:64` | `sleep` | spawned agents to report startup | `timeouts.spawn_attach_poll_ms` | status response: `packages/orch/src/commands/spawn/report.ts:51` |
| `packages/orch/src/control/dispatch.ts:258` | `sleep` | gap between the two abort key presses | `timeouts.abort_gap_ms` | none found |
| `packages/orch/src/control/outcome.ts:24` | `setTimeout` | agent to report a control-command outcome | `timeoutMs` argument from adapter command timeout | control-outcome report: `packages/orch/src/control/outcome.ts:31` |
| `packages/orch/src/daemon/client/process.ts:151` | `retryingAsync` | daemon process to exit after SIGTERM | 50 ms interval, attempts calculated from `graceMs`: `packages/orch/src/daemon/client/process.ts:148` | none found |
| `packages/orch/src/daemon/client/reach.ts:77` | `sleep` | daemon to answer during bind grace | 50 ms (literal) | none found |
| `packages/orch/src/daemon/client/rpc.ts:43` | `setTimeout` | daemon socket connection | `timeoutMs` argument | connect/error event: `packages/orch/src/daemon/client/rpc.ts:48` |
| `packages/orch/src/daemon/client/rpc.ts:118` | `setTimeout` | daemon RPC response | `timeoutMs` argument | reply/error line: `packages/orch/src/daemon/client/rpc.ts:122` |
| `packages/orch/src/daemon/client/rpc.ts:190` | `setTimeout` | daemon reconnect attempt | `backoffMs`, starting at `reconnectBaseMs` and capped at `reconnectCapMs` | socket close/error: `packages/orch/src/daemon/client/rpc.ts:181` |
| `packages/orch/src/daemon/client/socket.ts:46` | `sleep` | report to be accepted by orchd | `timing.pollMs` | none found |
| `packages/orch/src/daemon/client/socket.ts:169` | `setTimeout` | daemon socket request's first response line | `timeoutMs` argument | response line: `packages/orch/src/daemon/client/socket.ts:176` |
| `packages/orch/src/notify/sinks.ts:135` | `AbortSignal.timeout` | webhook response | `settings.timeouts.notify_ms` | none found |
| `packages/orch/src/retry.ts:39` | `sleep` | next retry after a returned retryable result | `waitMs(policy, attempt)` | none found |
| `packages/orch/src/retry.ts:43` | `sleep` | next retry after an exception | `waitMs(policy, attempt)` | none found |
| `packages/orch/src/settings/storage.ts:72` | `sleepSync` | settings lock to become available | `policy.interval_ms` | none found |
| `packages/orch/src/setup/smoke.ts:55` | `setTimeout` | smoke result polling interval | 500 ms (literal) | none found |
| `packages/orch/src/setup/smoke.ts:83` | `sleep` | smoke agent to report its result | 500 ms (literal) | none found |
| `packages/orch/src/util.ts:187` | `setTimeout` | requested sleep duration | `ms` argument | none found |
| `packages/orch/src/util.ts:194` | `Atomics.wait` (`sleepSync`) | requested synchronous sleep duration | `ms` argument | none found |
