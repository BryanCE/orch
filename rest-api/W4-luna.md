Read first: rest-api/plan.md (Design). Goal: orchd's HTTP API is resource-oriented REST with a self-describing OpenAPI document. Every agent works in the one shared checkout; touch only the files your task names.

## T1 The route table
Create packages/orch/src/protocol/route-table.ts from rest-api/routes.tsv. Each line is `method<TAB>verb<TAB>path<TAB>tag<TAB>summary<TAB>internal`, the last column `internal` or empty. The file:
```ts
// Every RPC method's REST route: the router (src/daemon/server/http-envelope.ts) and the OpenAPI
// export (scripts/protocol/openapi.ts) both read this table.
import type { RouteTable } from "./routes.ts";

export const ROUTES: RouteTable = {
  spawn: { verb: "post", path: "/agents", tag: "agents", summary: "Launch named agents in the caller's plexer, headless, or on a linked host." },
  // ... one entry per line, in file order; `internal: true` on the lines whose last column is `internal`
};
```
Quote a key that is not a plain identifier (`"agent-status"`). Every summary exactly as the file has it.
Edit packages/orch/test/orchd-rpc-http.test.ts: the watch test sends to `/monitor` with GET; send `POST /monitor` with the `Orch-Caller` header it already sends and body `{}` (use the file's `post` helper with that header).
Verify: src/protocol/route-table.ts test/orchd-rpc-http.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 methods.ts: settings-read, tool-gate and control-outcome params
This builds on packages/orch/src/protocol/shapes/json.ts (another task writes it) exporting `JSON_VALUE`, a zod schema of any JSON value.
Edit packages/orch/src/protocol/methods.ts:
- `"settings-read"` params (L79): `host` and `project` become `.optional()` in place of `.nullable()`: absent means this machine, and no project file.
- `"tool-gate"` params: `input: z.unknown()` becomes `input: JSON_VALUE` (import it from ./shapes/json.ts).
- `"control-outcome"` params: `requested: z.record(z.string(), z.unknown()).optional()` becomes `requested: z.strictObject({ model: z.string() }).optional()`.
Then fix every reader and writer of settings-read's `host` and `project` (grep `"settings-read"` and the handler in packages/orch/src/daemon/server/handlers/settings.ts): a writer that sends `null` leaves the key out; a reader that checks `=== null` checks `=== undefined`. Fix every writer of control-outcome's `requested` that no longer fits (rest-api/findings/untyped.md lists them: they send `{ model }`, which fits).
Verify: every file you edited.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 One JSON value schema; the untyped fields use it
Create packages/orch/src/protocol/shapes/json.ts:
```ts
import { z } from "zod";

/** Any JSON value: null, a boolean, a number, a string, a list of JSON values, or an object of them. */
export const JSON_VALUE = z.json().meta({ id: "JsonValue", description: "Any JSON value: null, a boolean, a number, a string, a list of JSON values, or an object of them." });
```
Edit, using it (rest-api/findings/untyped.md has the file:line of each):
- packages/orch/src/protocol/shapes/queue.ts: `TASK_ATTEMPT_REC.result` becomes `JSON_VALUE`; `TASK_OPTIONS` keeps its known fields and becomes `z.object({...}).catchall(JSON_VALUE)` in place of `z.looseObject`; `constraints` becomes `z.record(z.string(), JSON_VALUE).optional()`.
- packages/orch/src/protocol/shapes/fleet.ts: `RUN_RECORD.result` becomes `JSON_VALUE.optional()`.
- packages/orch/src/protocol/shapes/session.ts: the found result's `payload` becomes `JSON_VALUE`.
- packages/orch/src/protocol/lines.ts: delete `data` from `RPC_ERROR`: no server writes it. Then remove `data` from the client's `RpcError` in packages/orch/src/daemon/client/wire.ts and from anything that reads it (grep `\.data` near RpcError).
Fix every TypeScript error these cause in the code that writes those fields: a value typed `unknown` that now must be JSON is checked or typed as JSON where it is made, never cast.
Verify: every file you edited.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 Settings describe themselves; the export refuses an undescribed schema
Edit packages/orch/scripts/protocol/export.ts:
- `tunedSettings`: give each field of the tuned object the help line of its setting key: import `SETTINGS_REGISTRY` from ../../src/settings/registry.ts (each entry has `key` and `help`; read src/types/settings.ts `SettingSpec` for the field names), build a `Map` key → help once, and when a field's dotted key (its path joined with ".") has a help line, `.describe(help)` it. Pass the path down the recursion. A nested object setting whose own key has help gets it on the object.
- Add to `problems`, read from the final `schema` (the inline one): every component in `schema.$defs` with no `description` (`<Name> has no description: give it .meta({ id, description })`), and every property of an object anywhere in the document that has no `description` and no `$ref` (`<path> has no description: .describe() it`). Leave out the objects scripts/protocol/openapi.ts builds itself (method Params, Result and Body objects): their properties are checked, they are not.
Verify: scripts/protocol/export.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T5 A test that holds the route table to its methods
This builds on packages/orch/src/protocol/route-table.ts (another task writes it now) exporting `ROUTES: RouteTable`, and on packages/orch/src/protocol/routes.ts (`pathParamNames`, `routeMatcher`, `BODYLESS_VERBS`, `ROUTE_TAGS`).
Create packages/orch/test/route-table.test.ts (bun:test):
1. `routeMatcher(ROUTES)` does not throw: no two routes share a verb and path.
2. For every method, each name in `pathParamNames(ROUTES[method].path)` is a key of `RPC_PARAMS[method]`'s shape (`RPC_PARAMS[method] instanceof z.ZodObject`), and that field, unwrapped from optional, is a string schema (`z.ZodString`). Report failures as one list of `method: {name}` so one run shows them all.
3. For every method whose verb is in `BODYLESS_VERBS`, every other field of its params (skip `caller`, `actor`, `actorSpace`, `actorIsOperator`), unwrapped from `ZodOptional` and `ZodDefault`, is a `ZodString`, `ZodNumber`, `ZodBoolean`, `ZodEnum`, `ZodLiteral`, or a `ZodArray` of those. One list of failures.
4. Every route's `tag` is a key of `ROUTE_TAGS`, and every `ROUTE_TAGS` key has at least one route.
5. Every route's `summary` is one line that ends with a period.
6. A few lookups give the method the table says: `GET /agents` → status, `GET /agents/a1` → agent-status, `GET /agents/orphans` → orphans, `POST /agents/a1/steer` → steer with `{ target: "a1" }`, `DELETE /tasks/t1` → queue-reap, `PUT /agents/a1/name` → rename, `POST /agents/a1` → "no-verb".
Verify: test/route-table.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
