# one-api: every message on an orch wire comes from one definition

Plan: PLAN.md. Goal: every message that crosses a process boundary to or from orchd has its shape in one
place, `packages/orch/src/daemon/client/protocol.ts` (zod). `scripts/protocol/export.ts` writes it to
`protocol/rpc.schema.json`, and `packages/orch-go` generates Go from that. Nothing builds or
parses a wire message by hand.

## Wave 0 (lookups): tasks/W0-lookups.md
- L1  packages/orch/src/daemon/server/   push lines orchd writes
- L2  packages/orch/src/ clients         hand-built requests and hand-parsed lines
- L3  packages/orch/extensions/          harness extensions to orchd
- L4  packages/web/                      web server and browser to orchd
- L5  packages/orch/src/hosts/           orchd to orchd peer link
- L6  every other boundary               plexer, garm, hooks, codex events, ACP, files
- L7  protocol.ts                        z.custom, TS-only and guard-checked types on the wire
- L8  packages/orch/src, extensions, web socket connect and line framing copies

## Wave 1: tasks/W1.md (worktrees)
- T1  src/protocol/bridge.ts       bridge messages, notice, delivery, question option
- T2  src/protocol/notify.ts       notify events
- T3  src/protocol/screen.ts, lane.ts   screen chunks, lanes
- T4  scripts/check-bridge.ts      a mod may bundle a pure package

## Wave 2: tasks/W2.md (after wave 1 merges)
- T5  src/protocol/lines.ts, codec.ts; wire.ts keeps transport
- T6  scripts/protocol/export.ts carries lines
- T7  daemon.request_timeout_ms: one timeout for every request that waits for an answer

## Wave 3 (after wave 2 lands): tasks/W3.md
- T8   src/protocol/lines.ts: every wire line carries `kind`; SERVER_LINE is a discriminatedUnion;
       RpcLine = z.infer<SERVER_LINE>; parse = safeParse, encode = JSON.stringify; mapping code goes
- T9   src/daemon/client/socket.ts, src/agent/daemon-client.ts, src/commands/{control,attach}.ts:
       typed requests and results only (no payload: unknown, no hand result checks)
- T10  packages/web/src/server/daemon.ts onto the orch client; its connect, readLines, RpcMessage,
       ORCH_DAEMON_HOST/PORT and literal 3716 go
- T11  extensions/claude/daemon.ts onto the codec: exchange parses with parseRpcLine + daemonResult;
       answerState, gateRuling, callerAgent checks and the monitor shape go
- T12  src/backends/herdr: pane/tab and notification shapes only in wire.ts
- T13  One place in the event log for every subscriber. Cause: the local subscribeEvents keeps only
       `since` (client/rpc.ts:252) and the server reads it with `since()` (server/rpc.ts:248), which
       never checks the log, so after a restart the new log is never replayed; the peer link keeps
       `{seq, log}` and the server checks it with `resume()` (server/replay.ts:60). `watch`
       (server/rpc.ts:233) has the same `since()` path. Fix: one `EVENT_LOG_PLACE {log, seq}` schema in
       src/protocol/ replaces `HostEventCursor` (store/host-rows.ts:45) and `EventLogPlace`
       (server/replay.ts); `subscribe-events` and `watch` take `place` in place of `since`/`log` and
       answer the current place; the server resumes every subscriber through `resume()` (origin
       filter only for a peer); a subscriber that gets snapshot-required follows on from the
       place the answer gave. RECONNECT_BASE_MS and RECONNECT_CAP_MS (client/rpc.ts:14-15) become
       settings (Rule 17).
Later waves: types derive (the ~30 `satisfies` interfaces and isTaskOptions), discovery and env
schemas, the check and the law, then Go piece 2 on the generated types.
