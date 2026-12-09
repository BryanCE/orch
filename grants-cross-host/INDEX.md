# grants-cross-host  (plan: grants-cross-host/PLAN.md)

## Settings through orchd
- W1 T1 T2 T4 T5            landed
- W1b T3a T3b T3c           landed; T3d running (settings-cmd-d)
- W1c T11b                  landed (prompt RPC tests; shared test/helpers/rpc-context.ts)
- W2 T6 T7 T9 T10           landed; T8 folded into W1b

## Grants decided where the human is: tasks/W3.md
- T12 src/grants/{store,origin,orch/index,registry}.ts         running (grants-layer)
- T13 protocol.ts, wire.ts, test/helpers/rpc-handlers.ts       running (grants-proto)
- T14a handlers/grant.ts, handlers/lifecycle.ts                running (grants-handlers)
- T14b handlers/grant-linked.ts, handlers/table.ts             after T12 T13 T14a
- T15 handlers/tool-gate.ts, commands/grant.ts                 after T12 T13
- T16 laws/Operator.bend, scripts/laws/topics/operator.ts      after T14b
- T17 test/grant-linked.test.ts                                after T14b

## CHECKPOINT
bun check; the settings-*, commands-hosts, grant-* test files; bun run laws
