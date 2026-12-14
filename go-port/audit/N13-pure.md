# N13: Pure functions

## Exported functions

| file:line | name | parameters and return type | purity |
|---|---|---|---|
| `packages/orch/src/worktrees/agent.ts:24` | `createAgentWorktree` | `(intent: WorktreeIntent, from: string, name: string, exec: WorktreeExec = runWorktreeCommand): PlacedWorktree` | not pure — Git and filesystem |
| `packages/orch/src/worktrees/agent.ts:47` | `discardFreshWorktree` | `(worktree: AgentWorktree, config: WorktreeConfig, warn: (message: string) => void): void` | not pure — Git and callback |
| `packages/orch/src/worktrees/agent.ts:57` | `listAgentWorktrees` | `(root: string, branchPrefix: string): string[]` | not pure — Git process execution |

The other nine modules export no functions.

## Module pairs and parity scripts

| TypeScript module | paired Go file | parity script exists |
|---|---|---|
| `packages/orch/src/types/plexer.ts` | `packages/orch-go/internal/types/plexer.go` | no |
| `packages/orch/src/types/policy.ts` | `packages/orch-go/internal/types/policy.go` | no |
| `packages/orch/src/types/process.ts` | `packages/orch-go/internal/types/process.go` | no |
| `packages/orch/src/types/question.ts` | `packages/orch-go/internal/types/question.go` | no |
| `packages/orch/src/types/queue.ts` | `packages/orch-go/internal/types/queue.go` | no |
| `packages/orch/src/types/screen.ts` | `packages/orch-go/internal/types/screen.go` | no |
| `packages/orch/src/types/services.ts` | `packages/orch-go/internal/types/services.go` | no |
| `packages/orch/src/types/settings.ts` | `packages/orch-go/internal/types/settings.go` | no |
| `packages/orch/src/types/store.ts` | `packages/orch-go/internal/types/store.go` | no |
| `packages/orch/src/worktrees/agent.ts` | `packages/orch-go/internal/worktrees/agent.go` | no |

Not checked: none.
