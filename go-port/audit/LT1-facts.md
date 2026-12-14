| file:line | literal | limits or names | same value other side | settings key |
|---|---|---|---|---|
| `packages/orch/extensions/claude/mod-api.ts:6` | `600_000` | Claude HTTP call timeout ceiling in ms | `packages/orch-go/internal/extensions/claude/tool-gate.go:16` (same duration value; shell ceiling) | none |
| `packages/orch/extensions/claude/mod.ts:26` | `400` | maximum reported text characters | none | none |
| `packages/orch/extensions/claude/hooks.ts:33` | `400` | maximum reported text characters | `packages/orch-go/internal/extensions/claude/hooks.go:23` | none |
| `packages/orch/extensions/claude/asks.ts:54` | `400` | maximum tool-input question summary characters | none | none |
| `packages/orch/extensions/claude/tool-gate.ts:12` | `120_000` | default shell timeout in ms | `packages/orch-go/internal/extensions/claude/tool-gate.go:15` | none |
| `packages/orch/extensions/claude/tool-gate.ts:13` | `600_000` | maximum shell timeout in ms | `packages/orch-go/internal/extensions/claude/tool-gate.go:16` | none |
| `packages/orch/extensions/codex/index.ts:23` | `400` | maximum notify status text characters | `packages/orch-go/internal/extensions/codex/index.go:10` | none |
| `packages/orch-go/cmd/apigen/main.go:25` | `"../orch/protocol/openapi.json"` | default OpenAPI document path | none | none |
| `packages/orch-go/cmd/apigen/main.go:26` | `"internal/orchd"` | default generated package directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:27` | `"internal/protocol/wire"` | default wire package directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:28` | `"../orch/protocol/store-schema.json"` | default store schema path | none | none |
| `packages/orch-go/cmd/apigen/main.go:29` | `"internal/store"` | default store package directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:30` | `"../orch/drizzle"` | default migrations directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:31` | `"../orch/protocol/settings-schema.json"` | default settings schema path | none | none |
| `packages/orch-go/cmd/apigen/main.go:32` | `"internal/settings/fileschema"` | default settings file-schema directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:33` | `"internal/types"` | default generated types directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:34` | `"../orch"` | default orch assets source directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:35` | `"internal/assets"` | default assets output directory | none | none |
| `packages/orch-go/cmd/apigen/main.go:115` | `"help"` | asset subdirectory name | none | none |
| `packages/orch-go/cmd/apigen/main.go:115` | `"skills"` | asset subdirectory name | none | none |
| `packages/orch-go/cmd/apigen/main.go:115` | `"scripts"` | asset subdirectory name | none | none |

Not checked: none.
