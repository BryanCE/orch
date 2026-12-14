| TypeScript `file:line` | Function | Parameters and return type as written | Purity |
|---|---|---|---|
| `packages/orch/src/shared/prerequisites.ts:5` | `bindingPrerequisites` | `(adapters: readonly AgentAdapter[]): { readonly command: string; readonly acp: AcpRole }[]` | not pure — adapter argv callback |
| `packages/orch/src/shared/prerequisites.ts:16` | `posix` | `(command: string): InstallCommands` | pure |
| `packages/orch/src/shared/prerequisites.ts:20` | `everywhere` | `(command: string): InstallCommands` | pure |
| `packages/orch/src/shared/prerequisites.ts:32` | `installCommand` | `(entry: Prerequisite | undefined, nixos: boolean, os: HostOs): string \| null` | pure |
| `packages/orch/src/shared/prerequisites.ts:38` | `repickCommand` | `(harnessId: string): string` | pure |
| `packages/orch/src/shared/prerequisites.ts:45` | `signedOutFix` | `(harnessId: string, signIn: string \| null): string` | pure |
| `packages/orch/src/shared/shell-prompt.ts:23` | `atShellPrompt` | `(foreground: ForegroundProcesses): boolean` | pure |
| `packages/orch/src/shared/space.ts:9` | `spaceOfIn` | `(views: ReadonlyMap<string, AgentView>): SpaceLookup` | pure |
| `packages/orch/src/shared/space.ts:14` | `spaceName` | `(id: string \| null \| undefined, resolver: SpaceResolver): string \| null` | not pure — resolver callback input |
| `packages/orch/src/shared/space.ts:23` | `sameSpace` | `(a: string \| null \| undefined, b: string \| null \| undefined): boolean` | pure |
| `packages/orch/src/shared/space.ts:36` | `withinSpaceCeiling` | `(agentSpace: string \| null \| undefined, ceiling: string \| null): boolean` | pure |
| `packages/orch/src/shared/space.ts:41` | `scopeToSpace` | `<T>(spaceOfKey: SpaceLookup, items: T[], keyOf: (item: T) => string \| null, currentSpace: string \| null, opts: { all: boolean }): T[]` | not pure — callbacks supplied |
| `packages/orch/src/shared/tiling.ts:41` | `planTilePlacement` | `(layout: BackendGroupLayout, policy: TileFirstSplit): TilePlacement` | pure |
| `packages/orch/src/shared/tiling.ts:50` | `openingPlacement` | `(policy: TileFirstSplit): TilePlacement` | pure |
| `packages/orch/src/shared/versions.ts:15` | `extractVersion` | `(output: string): string \| null` | pure |
| `packages/orch/src/shared/versions.ts:21` | `compareVersions` | `(left: string, right: string): number` | pure |
| `packages/orch/src/shared/versions.ts:49` | `versionInRange` | `(version: string, range: string): boolean` | pure |

| Module | Paired Go file | Parity script exists at matching path |
|---|---|---|
| `src/shared/prerequisites.ts` | `internal/shared/prerequisites.go` | yes — `packages/orch/scripts/parity/shared/prerequisites.ts` |
| `src/shared/shell-prompt.ts` | `internal/shared/shell-prompt.go` | yes — `packages/orch/scripts/parity/shared/shell-prompt.ts` |
| `src/shared/space.ts` | `internal/shared/space.go` | yes — `packages/orch/scripts/parity/shared/space.ts` |
| `src/shared/tiling.ts` | `internal/shared/tiling.go` | yes — `packages/orch/scripts/parity/shared/tiling.ts` |
| `src/shared/versions.ts` | `internal/shared/versions.go` | yes — `packages/orch/scripts/parity/shared/versions.ts` |
| `src/types/adapter.ts` | `internal/types/adapter.go` | no — `packages/orch/scripts/parity/types/adapter.ts` |
| `src/types/agent-place.ts` | `internal/types/agent-place.go` | no — `packages/orch/scripts/parity/types/agent-place.ts` |
| `src/types/agent-read.ts` | `internal/types/agent-read.go` | no — `packages/orch/scripts/parity/types/agent-read.ts` |
| `src/types/agent.ts` | `internal/types/agent.go` | no — `packages/orch/scripts/parity/types/agent.ts` |
| `src/types/backend.ts` | `internal/types/backend.go` | no — `packages/orch/scripts/parity/types/backend.ts` |

Not checked: none.
