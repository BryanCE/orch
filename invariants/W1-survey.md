# W1: survey the true invariants of orch

Every task is a read-only lookup. Your scope is listed in your section. Paths are relative to
/home/bryan/orch. `src/` means `packages/orch/src/`. `test/` means `packages/orch/test/`.

## What counts as a true invariant

A property that holds in every reachable state of orch: something the code guarantees,
refuses to violate, or depends on to stay correct. The code decides what is true. A docs rule
or comment that the code breaks still gets an entry, marked `violated` with the file:line that
breaks it.

Look for:
- Data laws: uniqueness, foreign keys, "exactly one", "never both", "at most N", nullability
  pairs (column A set iff column B set), enum domains.
- State machines: an agent's or task's or lease's states and the only legal transitions.
- Decision functions: pure functions that map a finite input to an allow or refuse
  (authority, admission, caps, routing). Write out their whole table.
- Structural laws: who may import what, which module owns a wire format, one writer per table.
- Protocol laws: an RPC always answers once, an ack precedes a delivery, ids are unique.

Skip style, naming and anything trivially true from the type system alone.

## Report

Write one file, `invariants/findings/<your agent name>.md`, and nothing else. One section per
invariant, in this shape:

```markdown
## I-<your agent name>-<n> <the law in one line>
Statement: exact, in terms of the real names (types, tables, columns, functions, states).
Kind: data | state-machine | decision | structural | protocol
Enforced at: file:line, file:line (the code that makes a violation impossible or refused)
Relied on at: file:line (code that would break if it failed)
Tested by: test file names, or none
Strength: enforced | tested-only | assumed | violated
Counterexample: file:line and the input, when Strength is violated. Otherwise omit.
Domain: the finite values it ranges over (enum members, flags, states), copied from the code.
Model: for a decision or state-machine invariant, the full truth table or transition list,
copied from the code. Every row. Otherwise omit.
```

Aim for 10 to 25 invariants, the strongest first. Every file:line must be one you read.
Every enum member and table row must be copied from the code, not inferred.
End the file with a section `## Questions` listing anything you could not settle from the
code, one line each.

## T1 inv-agent-model
Scope: src/identity/, src/entities/, src/agent/, src/agent-state.ts, src/process-identity.ts,
src/process-place.ts, src/session.ts, src/session-view.ts, the agent tables in src/db/schema.ts,
docs/rules/agent-model.md.

## T2 inv-authority
Scope: src/policy/, src/commands/target.ts, src/identity/self.ts, docs/rules/authority.md,
src/daemon/server/ownership.ts, src/daemon/server/governance.ts,
src/daemon/server/handlers/lease.ts, handlers/adopt.ts, handlers/close.ts, handlers/owned.ts,
handlers/grant.ts.

## T3 inv-store
Scope: src/db/schema.ts (all tables), src/store/, src/queue.ts, src/daemon/server/retention.ts,
outbox.ts, receipts.ts, replay.ts, state.ts, store-recovery.ts. Read packages/orch/drizzle/
but never edit it.

## T4 inv-daemon-spawn
Scope: src/daemon/server/spawn/, capacity.ts, launch-policy.ts, tabs.ts, held.ts,
held-ending.ts, session-agents.ts, session-registry.ts, terminal-relaunch.ts,
handlers/lifecycle.ts, handlers/relaunch.ts, handlers/restart-form.ts, handlers/pane.ts.

## T5 inv-daemon-work
Scope: src/daemon/server/work-loop.ts, rpc.ts, http-envelope.ts, handlers/write.ts,
handlers/command-lock.ts, handlers/queue.ts, handlers/wait.ts, mail.ts, question-waiters.ts,
result-delivery.ts, wake.ts, status-events.ts, status-report.ts, events.ts, event-bus.ts,
control-outcomes.ts, loop-watchdog.ts, src/daemon/client/.

## T6 inv-arch
Scope: src/adapters/, src/backends/, src/control/, src/acp/, src/presence/,
src/bridge-bundles/, packages/orch/extensions/ (skim), docs/rules/harness-plexer.md,
learnings/2026-07-16-harness-plexer-architecture.md, packages/orch/scripts/check-bridge.ts.

## T7 inv-settings
Scope: src/settings/, src/setup/, src/config.ts, src/orch-dir.ts, src/runtime.ts,
src/runtimes.ts, src/daemon/server/doctor/, src/daemon/server/setup.ts,
src/daemon/server/project-settings.ts.

## T8 inv-commands
Scope: src/commands/, src/cli/, docs/rules/layers.md, packages/orch/scripts/check-layers.ts,
packages/orch/layers-baseline.json, src/daemon/server/handlers/ not named in another section.

## T9 inv-edges
Scope: src/hosts/, src/worktrees/, src/notify/, src/council/, src/shared/, src/groups.ts,
src/host.ts, src/recipient.ts, src/refusal.ts, src/retry.ts, src/daemon/server/host-events.ts,
peer-orchs.ts, peer-view.ts, council.ts.

## T9a inv-hosts
Scope: src/hosts/, src/host.ts, src/daemon/server/host-events.ts, peer-orchs.ts, peer-view.ts.

## T9b inv-misc
Scope: src/worktrees/, src/groups.ts, src/recipient.ts, src/refusal.ts, src/retry.ts, src/notify/.

## T9c inv-shared
Scope: src/shared/, src/council/, src/daemon/server/council.ts.
