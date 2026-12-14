CAST | packages/orch-go/internal/daemon/server/doctor/bins.go:19 | `Probe(context.Context, any, int64)` | `types.AcpRole`
CAST | packages/orch-go/internal/daemon/server/doctor/bins.go:44 | `Probe(context.Context, any)` | concrete session-open context type
CAST | packages/orch-go/internal/daemon/server/doctor/bins.go:48 | `type SessionOpenContext any` | concrete session-open context type
CAST | packages/orch-go/internal/daemon/server/doctor/bins.go:67 | `binding any` | `types.AcpRole`
CAST | packages/orch-go/internal/daemon/server/session-registry.go:48 | `place.(types.LocalProcessPlace)` | `types.LocalProcessPlace` checked assertion
CAST | packages/orch-go/internal/daemon/server/session-registry.go:55 | `place.(types.LinkedProcessPlace)` | `types.LinkedProcessPlace` checked assertion
PRIM | packages/orch-go/internal/daemon/server/handlers/role-cover.go:12 | exported `agent string` | `types.AgentId` from `packages/orch-go/internal/types/agent-place.go:7`
COUNTS: CAST 6, SWITCH 0, PAIR 0, PRIM 1, COPY 0, SHALLOW 0
Not checked: all other non-test Go files under packages/orch-go/internal/daemon/server/, including subdirectories doctor, handlers, council, launch, orchd, spawn, tabs, handlers/self, and handlers/table; no exhaustive switch, pair, copy, or shallow-function audit was completed.
