# Description inventory

## Existing source descriptions

Counts below treat named schemas as source-level `.meta({ id: ... })` calls and object fields as direct members of `z.object(...)` / `z.strictObject(...)` literals. “Documented” means a `/** ... */` comment attached immediately before that field; comments are not implied from other source locations.

| File | Named schemas | Object fields | `/** */` above field | No field comment |
|---|---:|---:|---:|---:|
| `packages/orch/src/protocol/bridge.ts` | 3 | 25 | 0 | 25 |
| `packages/orch/src/protocol/cli.ts` | 4 | 12 | 8 | 4 |
| `packages/orch/src/protocol/codec.ts` | 0 | 0 | 0 | 0 |
| `packages/orch/src/protocol/discovery.ts` | 3 | 11 | 0 | 11 |
| `packages/orch/src/protocol/enums.ts` | 36 | 0 | 0 | 0 |
| `packages/orch/src/protocol/event-log-place.ts` | 1 | 2 | 0 | 2 |
| `packages/orch/src/protocol/host-settings.ts` | 1 | 4 | 3 | 1 |
| `packages/orch/src/protocol/http.ts` | 0 | 0 | 0 | 0 |
| `packages/orch/src/protocol/lane.ts` | 0 | 0 | 0 | 0 |
| `packages/orch/src/protocol/lines.ts` | 13 | 24 | 0 | 24 |
| `packages/orch/src/protocol/methods.ts` | 2 | 379 | 2 | 377 |
| `packages/orch/src/protocol/notify.ts` | 0 | 27 | 1 | 26 |
| `packages/orch/src/protocol/screen.ts` | 0 | 6 | 0 | 6 |
| `packages/orch/src/protocol/token-totals.ts` | 2 | 4 | 0 | 4 |
| `packages/orch/src/protocol/shapes/caller.ts` | 11 | 36 | 4 | 32 |
| `packages/orch/src/protocol/shapes/council.ts` | 4 | 18 | 0 | 18 |
| `packages/orch/src/protocol/shapes/fleet.ts` | 22 | 165 | 0 | 165 |
| `packages/orch/src/protocol/shapes/grants.ts` | 4 | 12 | 0 | 12 |
| `packages/orch/src/protocol/shapes/host.ts` | 5 | 17 | 0 | 17 |
| `packages/orch/src/protocol/shapes/log.ts` | 1 | 8 | 0 | 8 |
| `packages/orch/src/protocol/shapes/machine.ts` | 6 | 39 | 0 | 39 |
| `packages/orch/src/protocol/shapes/pane.ts` | 15 | 74 | 0 | 74 |
| `packages/orch/src/protocol/shapes/queue.ts` | 6 | 25 | 0 | 25 |
| `packages/orch/src/protocol/shapes/reports.ts` | 5 | 32 | 0 | 32 |
| `packages/orch/src/protocol/shapes/session.ts` | 5 | 52 | 0 | 52 |
| `packages/orch/src/protocol/shapes/spawn.ts` | 12 | 81 | 0 | 81 |
| `packages/orch/src/protocol/shapes/text.ts` | 0 | 0 | 0 | 0 |
| `packages/orch/src/protocol/shapes/worktree.ts` | 5 | 15 | 0 | 15 |
| `packages/orch/src/settings/schema.ts` | 1 | 201 | 61 | 140 |

TypeScript comments are source-only; zod does not automatically read them. The zod metadata that JSON Schema exports comes from `.describe()` / `.meta()`, not field comments.

## Settings help registry

`HELP` in `packages/orch/src/settings/registry.ts` is a `Readonly<Record<string, string>>`, keyed by the full setting key (usually a dotted path); `SETTINGS_REGISTRY` is derived directly from its entries. It has 156 help entries. Every setting in `SETTINGS_DEFAULTS` has help at registry setting granularity; none are missing. `agents.env` is a record setting whose defaults contain `GIT_EDITOR`, `GIT_SEQUENCE_EDITOR`, and `GIT_TERMINAL_PROMPT`; those nested entries do not each have separate HELP keys, because the registry/help entry is the parent `agents.env`.

## Zod v4 behavior (installed version 4.6.7)

- **(a) `.describe("x")` after `.meta({ id })` drops the id; it does not register another schema under that id.** `describe` clones and adds only `{ description }` (`zod/src/v4/classic/schemas.ts:263-266`). The registry's inherited-metadata logic deletes the parent's `id` before merging the clone's metadata (`zod/src/v4/core/registries.ts:63-69`). Registry `add` indexes an id only when the metadata passed to that add has one (`zod/src/v4/core/registries.ts:37-41`).
- **(b) `.meta({ id, description })` emits `description` on the `$defs` component.** `toJSONSchema` copies registry metadata onto the converted schema (`zod/src/v4/core/to-json-schema.ts:273-275`); the id selects the `$defs` entry, and the exporter removes that zod-specific id from the component body while retaining other metadata (`.../to-json-schema.ts:710-721`). A direct runtime check with zod 4.6.7 emitted `$defs.C.description` for a schema declared with `{ id: "C", description: "component description" }`.
- **(c) `.describe()` on a field used by `$ref` emits `description` beside the `$ref`.** Metadata is copied onto the field's JSON Schema (`.../to-json-schema.ts:273-275`); when the referenced parent has been extracted, flattening propagates `$ref` to the field schema (`.../to-json-schema.ts:628-635`). Runtime output was `{ "description": "field description", "$ref": "#/$defs/A" }`.

The method implementation is `zod/src/v4/classic/schemas.ts`; registry behavior is `zod/src/v4/core/registries.ts`; emission/ref handling is `zod/src/v4/core/to-json-schema.ts`. Paths in citations are relative to `/home/bryan/orch/node_modules/`.
