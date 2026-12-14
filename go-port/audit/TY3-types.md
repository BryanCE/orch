PRIM | packages/orch-go/internal/backends/registry/registry.go:138 | `GetBackend(id string)` | `types.BackendId` from `packages/orch-go/internal/types/backend.go:333`
PRIM | packages/orch-go/internal/adapters/registry.go:70 | `GetAdapter(id string, ...)` | `types.AdapterId` from `packages/orch-go/internal/types/adapter.go:10`
PRIM | packages/orch-go/internal/adapters/registry.go:79 | `ResolveAdapter(id string, ...)` | `types.AdapterId` from `packages/orch-go/internal/types/adapter.go:10`
SHALLOW | packages/orch-go/internal/presence/store.go:82 | `PresenceDir(root)` only calls `PresenceRoot(root)` | `PresenceRoot`
SHALLOW | packages/orch-go/internal/shared/transcript.go:75 | `AssistantText(record)` only calls `assistantText(record)` | `assistantText`
SHALLOW | packages/orch-go/internal/util/util.go:247 | `ErrorTrace(value)` only calls `ErrorMessage(value)` | `ErrorMessage`
COUNTS: CAST 0 SWITCH 0 PAIR 0 PRIM 3 COPY 0 SHALLOW 3
OPEN: This wide TY3 scope was not exhaustively inspected; the counts cover only findings confirmed in the files opened during this pass.
