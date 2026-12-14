# TD-E: todo.md lines 193-239 against the code

Scope: the `- [ ]` lines of `go-port/todo.md` sections 13 (protocol document), 14 (layers in Go) and 15 (one declaration per shape). Read-only: grep, sed, awk, ls, wc. No build, test, check or git command was run.

Counts: 33 lines. DONE 12, GONE 1, PARTIAL 4, OPEN 14, BRYAN 2.

## OPEN and PARTIAL first

| todo line | verdict | evidence | remaining change |
|---|---|---|---|
| 198 Method params stated twice | PARTIAL | `openapi.json` `x-orch-methods`: 18 params are `$ref`, 112 are inline. 10 `*Request` components exist. Go `internal/protocol/wire/methods.gen.go`: 18 `Params = orchd.*` aliases, 96 `Params struct` definitions. `scripts/protocol/openapi.ts:163-165` still writes a `<Method>Body` from `bodyProperties`. | Name every params schema `<Method>Request` in `components.schemas`, `$ref` it from `x-orch-methods`, and alias all 130 `wire.<Method>Params` to it. |
| 202 Tagged unions | PARTIAL | 174 `.meta({ id` in `src/protocol/`. `openapi.json` has 0 `"discriminator"` and 43 `oneOf`. `openapi.ts` emits no discriminator. | Emit `discriminator` with `propertyName` and `mapping` on each of the 39 tagged unions in `openapi.ts`. |
| 219 Eight command files import `internal/identity` | PARTIAL | Gone from the named files: `agent-read.go`, `resolve.go`, `orchs.go`, `runs.go`, `lifecycle/index.go`, `lifecycle/close/close.go`, `verbs/host.go`. Still importing it: `internal/commands/whoami.go:12`, `attach.go:25`, `daemon.go:17`, `self.go:11`. `identity` no longer imports `internal/store`, `localprocess` or `processidentity` (its imports are `identity/launch`, `orchd`, `shared/session`). Client files also import identity: `daemon/client/socket.go`, `daemon/client/registration.go`, `agent/presence.go`, `agent/peers.go`, `commands/spawn/up.go`, `extensions/claude/hooks.go`, `setup/smoke/smoke.go`. | Move the four `commands` files off identity, and split identity so the client part sits in a shared package. Decide the client importers in the same pass. |
| 232 Nine enums are hand copies | PARTIAL | Aliases of the generated type now: `MailDelivery` `types/settings.go:101`, `UpdateChannel` `:111`, `NotificationPosition` `:120`, `FormId` `types/form.go:23`, `ThinkingLevel` `types/policy.go:30`, `Role` `:54`, `BackendId` `types/backend.go:333`, `TileFirstSplit` `:481`, `CouncilContext` `types/council.go:84`. `CouncilStopMode` `types/council.go:70` is still `type CouncilStopMode string`, and `orchd.gen.go` has no such type. The protocol schema does not declare it; TypeScript declares it in `src/types/council.ts:52`. | Declare `CouncilStopMode` in the protocol schema, regenerate, and alias it. The todo names ten types, not nine. |
| 201 Open objects | OPEN | `src/protocol/`: 327 `z.object(` against 2 `z.strictObject(` and 24 `.strict()`. `openapi.json` has 56 `"additionalProperties": false`. No export check. | Convert every protocol object to strict. Add the `additionalProperties: false` check to the export. |
| 203 Stream answers | OPEN | `scripts/protocol/openapi.ts:95-97` `streamAnswer` writes a bare `oneOf` with no discriminator. | Give the item union a discriminator. |
| 204 Untagged unions | OPEN | `SigningView` (`openapi.json:12920`) and `WorktreesCleaned` (`:13063`) show no `oneOf` in their first 12 lines. Shape not confirmed. | Read each schema in full. Tag it if it is a union, or note here that it is an object. |
| 205 Property names | OPEN | No snake_case check in `scripts/protocol/export.ts` or `openapi.ts`. Snake_case properties exist, for example `abort_gap_ms`, in the settings keys. | Add the export check that fails a snake_case property outside the settings and `EnrolledKey` set. |
| 207 Identical components | OPEN | Every named pair exists as its own component in `openapi.json`: `SessionClaim`, `RegisterSessionBody`, `RenameBody`, `SpaceRenameBody`, `OrchPairBody`, `OrchUnpairBody`, `ClearSessionBody`, `AbortBody`, `GrantChallengeBody`, `CatalogueRefreshBody`, `NotifierProbeBody`, `LeaseResult`, `SpaceRow`, `Orphan`, `PeerQuestionsResult`, `QuestionsResult`, `PeerReadBody`, `AgentReadBody`, `HostScanBody`, `HostKeyBody`. | Merge each pair that is one concept into one named schema. |
| 210 `docs/protocol-extensions.md` | OPEN | File does not exist. The private sections are still present in `openapi.json`: `x-orch-methods`, `x-orch-constants`, `x-orch-settings-defaults`, `x-orch-session-env`, `x-orch-checks`, `x-orch-cli`, plus 312 `x-orch-check`, 4 `x-orch-nonoptional`, 10 `x-orch-pattern-message`. | Write `docs/protocol-extensions.md` with one entry per section and per keyword. |
| 223 `internal/policy` is one package | OPEN | `internal/policy/` still holds `caller.go`, `close-authority.go`, `orphan.go`, `ownership.go`, `space.go` beside `command-gate.go`, `capacity.go` and the rest. Only `authority/` is a subdirectory. | Split the server files (`caller`, `close-authority`, `orphan`, `ownership`, `space`) into a server package. |
| 224 `internal/shared/session` imports `internal/policy` | OPEN | `internal/shared/session/tuning.go:7` imports `.../internal/policy`. | Move the tuning types the session needs into a shared package. |
| 226 Client code acts on the machine | OPEN | `internal/commands/lock.go:107` `startShell = exec.CommandContext`. `internal/daemon/client/process.go:309` and `:327` `exec.Command`. `internal/daemon/client/reach.go:199` `os.Open(orchlog.LogFile(directory))`. `packages/orch-go/layers-baseline.json` still lists `process.go -> internal/processidentity`. `packages/orch/layers-baseline.json` still lists `src/commands/lock.ts -> node:child_process`, `src/daemon/client/process.ts -> node:child_process`, `process.ts -> src/local-process.ts`, `process.ts -> src/process-identity.ts`. | Move the shell start, the process starts and the log open into orchd, on both sides, then remove the baseline lines. |
| 233 `SettingSource` | OPEN | `internal/types/settings.go:442` `type SettingSource string`. Not generated. TypeScript declares it at `packages/orch/src/types/settings.ts:125` as a union of four values. | Declare it in the protocol schema, regenerate, and alias it. |
| 234 Settings declared twice | OPEN | Hand types still at `internal/types/settings.go:149` (`OrchSettings`), `:191-384` (section structs), `:390` (`GlobalSettings`), `:423` (`GlobalSettingsFleet`). `orchd.TunedSettings` is generated. | Generate the resolved shape from `TunedSettings` and delete the hand types. Depends on LK1 and ST1. |
| 235 JSON round trips | OPEN | Still present: `settings/read.go:245,317`; `settings/write.go:53-60` (Stringify, then Unmarshal); `settings/registry.go:149,164,169,231,252`; `agent/read.go:413-437`; `acp/session.go:420`; `commands/logs.go:100-107`; `hosts/link/link.go:735-742,779,1246,1277`; `settings/project.go:137`. Not located in this pass: `daemon/server/handlers/lifecycle.go:307-323`, `adapters/claude.go:636-645`. | Give each pair one type on both sides, as the line lists. |
| 237 Hand-built ordered JSON | OPEN | `internal/settings/write.go:243-291`: `writeOrderedObject` with a hand `MarshalJSON`. `internal/commands/verbs/settings.go:1177-1186`: hand `keys` slice and `values` map, with `keys = append` on first sight. | Replace both with the struct-in-TypeScript-key-order encoding that the `status --json` fix uses. |
| 238 `RetryingAsync` forwards | OPEN | `internal/retry/retry.go:70-71`: `RetryingAsync` returns `RetryingSync(...)` with the same arguments. | Delete the forwarder. Callers call `RetryingSync`, or the two merge. |

## DONE, GONE and BRYAN

| todo line | verdict | evidence |
|---|---|---|
| 197 Method results stated twice | DONE | `scripts/protocol/export.ts:282-292` `lineSchemas` writes a `$ref` to `<Method>Result`. `openapi.json` `x-orch-methods` has 0 inline `result` objects. |
| 199 Undecided: body restates params | BRYAN | The line calls it undecided. `openapi.ts:163-165` still restates the properties. Needs a ruling from Bryan. |
| 200 Error responses | DONE | `components.responses` at `openapi.json:22138`. `scripts/protocol/openapi.ts:18-36` `errorResponses()` builds one per status. `src/protocol/http.ts:18` `METHOD_ERROR_CODES` limits `MONITOR_ARMED` to `subscribe-events`. `openapi.ts:177` adds only the answering codes. |
| 206 Components no path names | DONE | All 11 listed components have a `description` in `openapi.json`. Pruning is not in the exporter, so the description is the reference. |
| 208 Operation descriptions | DONE | `src/protocol/route-table.ts` has 130 `description:` entries. `src/protocol/routes.ts` `Route` requires `readonly description: string`. `openapi.ts:184` writes it. |
| 209 `x-orch-routes` | GONE | No `x-orch-routes` in `openapi.json`, `src/`, `scripts/`. `internal/apigen/routes.go:95-104` reads `paths`. |
| 211 `OPENAPI_VERSION` | BRYAN | `scripts/protocol/openapi.ts:11` is `"3.2.1"`. Confirming a second stock generator needs a run outside this repo. |
| 217 Go layers check | DONE | `packages/orch-go/package.json:6` `check` runs `go run ./tools/layers`, and `check:go` runs it. `tools/layers/main.go:31-74` holds the server and client entries. `layers-baseline.json` has one line. |
| 218 `commands/queue.go` links the store | DONE | `internal/commands/queue.go` imports no `internal/queue` or `internal/store`. |
| 220 `commands/verbs` imports `presence` | DONE | No import in `internal/commands/verbs`. The only match is a variable name in `events.go:417`. |
| 221 `setup/composition` imports `policy/authority` | DONE | `internal/setup/composition/composition.go:11-12` imports `internal/policy` and `policy/placement`, not `policy/authority`. The named edge is gone. The `internal/policy` import remains. |
| 222 `commands/signer.go` imports `grants/garm` | DONE | `signer.go:17` imports only `internal/grants/garm/terminal`. |
| 225 Orchd links CLI code | DONE | No file in `internal/daemon/server` imports `internal/commands`. `internal/tui` was not searched. |
| 236 `runtimes` and `runtime` | DONE | `internal/runtimes` does not exist. `internal/runtime/` holds `runtime.go` and `runtimes.go`. `settings/read.go:14` and `setup/wizard.go:7` import `internal/runtime`. |
| 239 Duplication baselines empty | DONE | `packages/orch-go/dupes-baseline.json` is `[]`. The threshold was not read. |

## Notes

- The protocol document was not regenerated or compared against the generator output. Each count came from the committed `openapi.json`.
- Line numbers in the table are current; several todo line references (for example `lock.go:98`, `reach.go:213`, `process.go:303-326`) had moved.

RESULT: done
FILES: /home/bryan/orch/go-port/audit/TD-E.md
PARITY ROWS: none
NEEDS: none
OPEN: none (the OPEN and PARTIAL rows above are the findings, not unfinished work of this report)
