Read first: mail/plan.md (the model and the new shapes). Repo root /home/bryan/orch; test paths are packages/orch/test/. Goal: port the tests to the one `message` verb. `src/` already compiles on the new shapes; read the source when a test's expectation is unclear, and change the test, never `src/`. If a test can only pass by changing src/, report it in one line and stop.

The renames, all of them:
1. Bridge wire: `{ action: "steer", text }` is `{ action: "message", text }`. Every `takes: [...]` list says `"message"` where it said `"steer"`.
2. Outbox row: `{ action: "mail", from, text }` is `{ action: "message", from, sender, text }`, `sender` the sending agent's name. A steer row `{ action: "steer", text }` is a message row too, with the sender's id and name.
3. `ControlAction` kind `"steer"` is `"message"`. `adapter.steer(` is `adapter.message(`; `SteerRequest` is `MessageRequest`. `presence` counter `steersReceived` is `messagesReceived`.
4. RPC `steer` and `answer` are gone. `message` params: `{ target, text, questionId?, caller, ... }`: no `from`; the sender is the caller its credential names (orchd stamps `actor`). Its result is `{ accepted, id, ack, answered }`. An old `answer` call is a `message` to the asking agent, and its result has `answered: true`. `council-steer` is `council-message`.
5. Server functions: `steer(state, params)` and `answer(state, params)` are gone; call `message(state, params)` from src/daemon/server/handlers/write.ts. `acceptMail(...)` is gone: a test that queued mail directly calls `queueMessage(directory, target, { from, sender, text })` from src/daemon/server/mail.ts; a test of who may send calls `message`. `mailDelivery` is `messageLanding`. `confirmTextWrite(state, action, agent, text, gate)` is `confirmTextWrite(state, agent, { action, text }, gate)`. `deliverTaskResult(orchDir, settings, taskId, logger)` is `deliverTaskResult(orchDir, taskId, logger)`.
6. Peer drive: `{ action: "steer", key, text, actor }` is `{ action: "message", key, text, from, sender, down: true, questionId: null, actor }`; `{ action: "answer", key, text, questionId, actor }` is `{ action: "message", key, text, from, sender, down: true, questionId, actor }`. Results with action `"steer"` or `"answer"` are action `"message"` with `answered`.
7. CLI: `orch steer x t`, `orch answer x t` are `orch message x t`; `orch broadcast "t" a b` is `orch message a,b t`; `orch broadcast "t" --all` is `orch message --all t`. `orch council steer` is `orch council message`. Delivery report action `"steer"` and `"broadcast"` are `"message"`.
8. A message typed into a prompt opens `[from <sender>; reply: orch message <sender> "<text>"] `, and for a leading-orch recipient that watches nothing `[from <sender>; reply: orch message <sender> "<text>"; to keep talking, arm orch monitor] `. The old `[from <name>] ` and `[from orch <name>; ...]` headers are gone.
9. Routes: `/agents/{target}/steer` and `/agents/{target}/answer` are gone; `message` is `POST /agents/{target}/messages`; `council-message` is `POST /councils/{name}/messages`.
10. A message reaching an asking agent from its outbox is refused by the dispatcher with `cannot deliver a message to <target> now: it is asking a question. ...`.
11. A test of behaviour that no longer exists (broadcast's own output, steer's own refusal text) is ported to message's, or deleted when message has no such behaviour. Never weaken an assertion to make it pass.

Never run tests, builds, tsc or any orch command: the lead runs them one file at a time. Verify with oxlint on your files only: `bunx oxlint -c packages/orch/.oxlintrc.json <your files>` from /home/bryan/orch.

## A Dispatcher, adapters, links
Port: control-dispatch.test.ts, adapter-roles.test.ts, adapter-pi.test.ts, claude-adapter.test.ts, every-agent-has-a-link.test.ts, dispatch-channel-first.test.ts, transfer-does-not-disturb.test.ts, helpers/adapter.ts, check-bridge.test.ts, bridge-apply.test.ts.
Verify: oxlint on those files.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean" or "blocked: <exact error>".

## B Outbox and retention
Port: outbox-ack.test.ts, store-outbox.test.ts, outbox.test.ts, outbox-replay.test.ts, retention.test.ts, daemon-decision-trail.test.ts, port-seam-boundary.test.ts.
Verify: oxlint on those files.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean" or "blocked: <exact error>".

## C Mail edges and channels
Port: port-seam-channel.test.ts, cross-pack-result-delivery.test.ts, peer-orchs.test.ts, peer-identity.test.ts, peer-project-scope.test.ts.
Add, in the file whose fixtures already build that setup:
- peer-orchs.test.ts: a `message` from one leading orch to another it is not paired with is refused with "is not paired with you"; after `pairOrchs` the same message is accepted with `answered: false`.
- port-seam-channel.test.ts: a `message` from a worker to the agent that spawned it travels up: it lands as `mail.to_spawner` says, and the typed prompt opens `[from <worker name>; reply: orch message <worker name> "<text>"]`.
- port-seam-channel.test.ts: a `message` from a lead to its worker lands as `mail.to_worker` says, its prompt opening `[from <lead name>; reply: orch message <lead name> "<text>"] `.
Verify: oxlint on those files.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean" or "blocked: <exact error>".

## D Linked hosts and answers
Port: held-drive.test.ts, held-spawn.test.ts, helpers/held-far.ts, acp-far.test.ts, hosts-link.test.ts, helpers/rpc-handlers.ts, answer-dispatch.test.ts.
Add, in answer-dispatch.test.ts or held-drive.test.ts, whichever already builds an asking agent:
- a `message` down to an agent that is asking answers it: the result has `answered: true`, the agent receives an `answer` delivery (not a message), and the question is settled.
- a `message` with a `questionId` that is not the pending one is refused with `question <id> is not pending for <agent>`.
- a `message` with a `questionId` to an agent that is not asking is refused with `<agent> is not asking question <id>`.
Verify: oxlint on those files.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean" or "blocked: <exact error>".

## E Bridges, ACP, opencode, the Claude mod
Port: acp-link.test.ts, acp-agents.test.ts, opencode-server.test.ts, bridge-link-server.test.ts, bridge-client.test.ts, agent-links.test.ts, claude-mod.test.ts, claude-asks.test.ts, daemon-events.test.ts. The opencode server's own prompt mode `"steer"` and pi's `deliverAs: "steer"` stay: those are the harness APIs.
Verify: oxlint on those files.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean" or "blocked: <exact error>".

## F Protocol and CLI
Port: rest-request.test.ts, route-table.test.ts, routes.test.ts, broker-daemon-hardening.test.ts, delivery-report.test.ts, commands-daemon.test.ts, commands-status.test.ts, commands-space.test.ts, council-command.test.ts, council-handlers.test.ts, daemon-rpc.test.ts.
Verify: oxlint on those files.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean" or "blocked: <exact error>".

## G Authority
Port: lease-authority.test.ts, owner-scoping.test.ts, close-always.test.ts, commands-lease.test.ts, cli-backends-tmux.test.ts, os-executors.test.ts, helpers/agent.ts. cli-backends-tmux.test.ts drives a real plexer: edit it, never run it.
Add, in lease-authority.test.ts: a `message` down to an agent a live foreign holder leases is refused with the same refusal `dispatch` gets there; a `message` from that agent up to its own holder is accepted.
Verify: oxlint on those files.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean" or "blocked: <exact error>".
