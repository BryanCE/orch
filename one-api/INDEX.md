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
