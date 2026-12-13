Read-only lookups. Repo root /home/bryan/orch; the orch package is packages/orch. Goal: map everything a redesign touches. The redesign: `orch steer`, `orch broadcast` and `orch answer` go away and `orch message` becomes the one way to put text in front of a running agent, along any edge (lead to its worker, worker to its lead, paired orch to orch). Write findings only; change no code.

Answer shape for every lookup: a markdown file at the path the section names. Each item is `path:line` then one line on what it does. Group items under the headings the section lists. No prose beyond that.

## L1 The steer, broadcast and abort surface
Find every place `steer`, `broadcast` or `abort` appears as a user verb, an RPC method, a REST route or a handler. Search packages/orch/src, packages/orch/extensions, packages/web/src, packages/orch-go (skip *.gen.go), packages/orch/skills, packages/orch/docs, packages/orch/laws.
Headings:
### CLI (registry entry, command function, flags, help text)
### RPC methods and params schemas (src/protocol/)
### REST routes (src/protocol/route-table.ts, routes.ts)
### Server handlers (src/daemon/server/)
### Authority (what decides who may steer: lease, --steal, close-authority, caller)
### Callers inside orch (council, review, close, spawn report, worker prompt, anything else that sends a steer)
### Web UI
### Skills, docs, laws
### Tests (every test file that steers, broadcasts or aborts)
### The chain: `orch steer x "t"` from CLI parse to the harness, each hop as path:line
Write mail/findings/L1.md.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: mail/findings/L1.md" or "blocked: <exact error>".

## L2 The answer and questions path
Map `orch answer` and `orch questions` end to end.
Headings:
### CLI
### RPC methods, params, REST routes
### How a question is recorded (store table, columns, id or code, who writes it, per harness)
### The asking status (where an agent becomes `asking`, where it leaves it)
### How an answer reaches each harness (claude mod, pi, codex, opencode, typed prompts; deliverAnswer in src/control/dispatch.ts)
### What a mid-turn steer does to an asking agent today, if anything
### Monitor lines and events about questions
### Tests
### The chain: `orch answer x "t"` from CLI parse to the harness, each hop as path:line
Write mail/findings/L2.md.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: mail/findings/L2.md" or "blocked: <exact error>".

## L3 Message, mail and the agent graph
Map `orch message`, mail, and how orchd knows who is whose lead.
Headings:
### CLI (src/commands/orchs.ts cmdMessage, message read)
### RPC methods, params, REST routes for message, mail-text, orchs, orch-pair
### Server: the message handler, pairing check, mailDelivery and the mail.to_orch setting, the `[from orch ...; reply: ...]` header (src/daemon/server/handlers/write.ts)
### Outbox payload shapes: every `action` value and its schema, where they are parsed
### What produces a `MESSAGE <code> from <name>` monitor line, including mail from a worker to its lead: who sends it, by which verb or tool
### The lead of an agent: where the spawner or holder of an agent is stored (table, column), and every function that answers "is X the lead of Y", "does caller hold Y", "are X and Y paired"
### Settings: mail.*, and any setting named for steer or message
### Tests
Write mail/findings/L3.md.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: mail/findings/L3.md" or "blocked: <exact error>".

## L4 The internal control kind "steer"
Map `steer` as a control kind, capability and wire value below the CLI: what a harness must support to take text mid-turn.
Headings:
### Control types (src/types/control.ts, src/types/adapter.ts, src/types/agent.ts, src/types/held-session.ts)
### The dispatcher (src/control/dispatch.ts) and every caller of its steer path
### Adapters (src/adapters/*.ts): capability flags and wire formats for steer
### Bridges and links: src/protocol/bridge.ts, src/acp/link.ts, extensions/pi (seat, monitor), extensions/claude/mod.ts, extensions/codex
### Presence and status: src/agent/presence.ts, src/protocol/shapes/pane.ts, status-report.ts, notify.ts
### Store: outbox action values, any column or enum holding "steer"
### Laws: packages/orch/laws files naming steer
### Tests naming the steer kind or capability
Write mail/findings/L4.md.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: mail/findings/L4.md" or "blocked: <exact error>".
