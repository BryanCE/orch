# X2 — exported TypeScript functions with no Go function (second half)

| TypeScript function | Go files in pair | Verdict and evidence |
|---|---|---|
| `packages/orch/src/protocol/rest-request.ts:36` (`restRequestFor`) | `packages/orch-go/internal/protocol/wire/rest-request.go` | renamed: `RestRequestFor`, `packages/orch-go/internal/protocol/wire/rest-request.go:73` |
| `packages/orch/src/protocol/routes.ts:162` (`paramsObject`) | `packages/orch-go/internal/protocol/wire/routes.go` | inlined: schema field lookup and object-param handling are performed by `QueryParams`, `packages/orch-go/internal/protocol/wire/routes.go:168` |
| `packages/orch/src/settings/append-system.ts:131` (`promptEntries`) | `packages/orch-go/internal/settings/append-system.go` | renamed: `PromptEntriesFor`, `packages/orch-go/internal/settings/append-system.go:236` |
| `packages/orch/src/settings/append-system.ts:21` (`promptEntry`) | `packages/orch-go/internal/settings/append-system.go` | renamed: `PromptEntryFromText`, `packages/orch-go/internal/settings/append-system.go:24` |
| `packages/orch/src/settings/append-system.ts:30` (`promptPath`) | `packages/orch-go/internal/settings/append-system.go` | renamed: `PromptPathFrom`, `packages/orch-go/internal/settings/append-system.go:44` |
| `packages/orch/src/settings/schema-tree.ts:49` (`jsonSchemaNode`) | `packages/orch-go/internal/settings/schema-tree.go` | renamed: `jsonSchemaNode`, `packages/orch-go/internal/settings/schema-tree.go:84` |
| `packages/orch/src/shared/lookup.ts:17` (`indexPresenceById`) | `packages/orch-go/internal/shared/lookup.go` | renamed: `IndexPresenceByID`, `packages/orch-go/internal/shared/lookup.go:24` |
| `packages/orch/src/store/agent-rows.ts:199` (`agentById`) | `packages/orch-go/internal/store/agent-rows.go` | renamed: `AgentByID`, `packages/orch-go/internal/store/agent-rows.go:526` |
| `packages/orch/src/store/agent-rows.ts:243` (`agentIdByProcess`) | `packages/orch-go/internal/store/agent-rows.go` | renamed: `AgentIDByProcess`, `packages/orch-go/internal/store/agent-rows.go:566` |
| `packages/orch/src/store/agent-rows.ts:266` (`agentIdBySessionToken`) | `packages/orch-go/internal/store/agent-rows.go` | renamed: `AgentIDBySessionToken`, `packages/orch-go/internal/store/agent-rows.go:595` |
| `packages/orch/src/store/agent-rows.ts:379` (`hostById`) | `packages/orch-go/internal/store/agent-rows.go` | renamed: `HostByID`, `packages/orch-go/internal/store/agent-rows.go:757` |
| `packages/orch/src/store/connection.ts:381` (`closeAllStores`) | `packages/orch-go/internal/store/connection.go` | renamed: `CloseAllStores`, `packages/orch-go/internal/store/connection.go:68` |
| `packages/orch/src/store/connection.ts:31` (`Orm` type) | `packages/orch-go/internal/store/connection.go`, `packages/orch-go/internal/store/open.go`, `packages/orch-go/internal/store/handle.go` | typescript-only: the Drizzle ORM type is replaced by the Go `*Store` database API (`Open`, `packages/orch-go/internal/store/connection.go:155`). |
| `packages/orch/src/store/connection.ts:352` (`ormForRead`) | `packages/orch-go/internal/store/connection.go`, `packages/orch-go/internal/store/open.go` | renamed: `OpenReadOnly`, `packages/orch-go/internal/store/open.go:41` |
| `packages/orch/src/store/connection.ts:347` (`storeExists`) | `packages/orch-go/internal/store/connection.go`, `packages/orch-go/internal/store/open.go` | missing; TypeScript callers: `packages/orch/src/store/agent-rows.ts:271`, `packages/orch/src/store/connection.ts:353` |
| `packages/orch/src/store/host-rows.ts:35` (`hostIdOfName`) | `packages/orch-go/internal/store/host-rows.go` | renamed: `HostIDOfName`, `packages/orch-go/internal/store/host-rows.go:77` |
| `packages/orch/src/store/lease-rows.ts:38` (`openLeaseId`) | `packages/orch-go/internal/store/lease-rows.go` | renamed: `OpenLeaseID`, `packages/orch-go/internal/store/lease-rows.go:120` |
| `packages/orch/src/store/orch-pair-rows.ts:30` (`pairedOrchIds`) | `packages/orch-go/internal/store/orch-pair-rows.go` | renamed: `PairedOrchIDs`, `packages/orch-go/internal/store/orch-pair-rows.go:43` |
| `packages/orch/src/store/outbox-rows.ts:76` (`selectOutboxByIdPrefix`) | `packages/orch-go/internal/store/outbox-rows.go` | renamed: `SelectOutboxByIDPrefix`, `packages/orch-go/internal/store/outbox-rows.go:106` |
| `packages/orch/src/store/question-rows.ts:66` (`questionById`) | `packages/orch-go/internal/store/question-rows.go` | renamed: `QuestionByID`, `packages/orch-go/internal/store/question-rows.go:95` |
| `packages/orch/src/store/row-values.ts:2` (`nullableJsonText`) | `packages/orch-go/internal/store/row-values.go` | renamed: `NullableJSONText`, `packages/orch-go/internal/store/row-values.go:8` |
| `packages/orch/src/store/store-identity.ts:10` (`storeId`) | `packages/orch-go/internal/store/store-identity.go` | renamed: `StoreID`, `packages/orch-go/internal/store/store-identity.go:11` |
| `packages/orch/src/store/task-rows.ts:156` (`taskById`) | `packages/orch-go/internal/store/task-rows.go` | renamed: `TaskByID`, `packages/orch-go/internal/store/task-rows.go:212` |
| `packages/orch/src/util.ts:70` (`packageManifest`) | `packages/orch-go/internal/util/util.go` | renamed: `PackageManifestAt`, `packages/orch-go/internal/util/util.go:132` |
| `packages/orch/src/util.ts:259` (`pidAlive`) | `packages/orch-go/internal/util/util.go`, `packages/orch-go/internal/processidentity/process-identity_linux.go`, `packages/orch-go/internal/processidentity/process-identity_darwin.go`, `packages/orch-go/internal/processidentity/process-identity_windows.go` | renamed: `PIDAlive`, `packages/orch-go/internal/util/util.go:379` |
| `packages/orch/src/util.ts:231` (`readJsonFile`) | `packages/orch-go/internal/util/util.go` | missing; TypeScript callers: `packages/orch/src/adapters/pi.ts:109`, `packages/orch/src/adapters/pi.ts:121`, `packages/orch/src/util.ts:72` |

Not checked: none.
