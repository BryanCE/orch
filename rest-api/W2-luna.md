Read first: packages/orch/src/protocol/methods.ts (RPC_PARAMS, RpcMethod), packages/orch/src/protocol/http.ts, packages/orch/src/daemon/server/http-envelope.ts, rest-api/plan.md (its Design section). Goal: orchd's HTTP API is resource-oriented REST. Each RPC method has one route: a verb and a path with `{param}` segments. The router turns a call into the same request line `handleLine` already dispatches.

## R1 The route types and the matcher
Create packages/orch/src/protocol/routes.ts:
```ts
// A route is how one RPC method is reached over HTTP: a verb and a resource path. The table of
// every method's route is ROUTES in route-table.ts; the router and the OpenAPI export both read it.
import { z } from "zod";
import type { RpcMethod } from "./methods.ts";

export const HTTP_VERBS = ["get", "post", "put", "patch", "delete"] as const;
export type HttpVerb = (typeof HTTP_VERBS)[number];

/** Verbs whose call carries no body: its params come from the path and the query. */
export const BODYLESS_VERBS: ReadonlySet<HttpVerb> = new Set(["get", "delete"]);

/** The groups the API's operations are listed under, each with the line that describes it. */
export const ROUTE_TAGS = {
  agents: "Spawn, drive, read and close agents.",
  screens: "Attach to an agent's terminal, send it input, and lay out its tab.",
  messages: "Mail between agents and orchestrators, and notifications to the human.",
  questions: "Questions agents ask, and their answers.",
  queue: "The durable task queue idle agents take work from.",
  councils: "Multi-model councils that score a subject round by round.",
  spaces: "Spaces: the groups agents and orchestrators work in.",
  grants: "Grants a human signs to let a gated command run, and command locks.",
  hosts: "Linked hosts orchd runs agents on, and paired orchestrators.",
  reviews: "Worktree reviews and runs.",
  settings: "Reading and writing settings.",
  setup: "Installing and checking orch, its harnesses and plexers.",
  daemon: "orchd itself: its status, reloads, updates and event streams.",
  peers: "Calls one orchd makes to another over a host link.",
  harness: "Calls a harness bridge makes to report what its agent does.",
} as const;
export type RouteTag = keyof typeof ROUTE_TAGS;

export interface Route {
  readonly verb: HttpVerb;
  /** The path, with `{name}` for each param it carries: `/agents/{target}/steer`. */
  readonly path: string;
  readonly tag: RouteTag;
  /** One line: what the call does. */
  readonly summary: string;
  /** True for a call only orchd or a harness bridge makes. */
  readonly internal?: true;
}

/** Every method's route. A method without one fails the typecheck. */
export type RouteTable = { readonly [M in RpcMethod]: Route };

export interface RouteMatch {
  readonly method: RpcMethod;
  readonly pathParams: Readonly<Record<string, string>>;
}

/** What a request's verb and path reach: a route, a path no route has, or a path whose routes take other verbs. */
export type RouteLookup = RouteMatch | "no-path" | "no-verb";

const PARAM_SEGMENT = /^\{([A-Za-z][A-Za-z0-9]*)\}$/;

/** The names of a path's `{param}` segments, in order. */
export function pathParamNames(path: string): string[] { ... }
```
Then implement, in the same file:
- `pathParamNames`: split the path on "/", keep each segment PARAM_SEGMENT matches, return its group 1.
- `export function routeMatcher(table: RouteTable): (verb: HttpVerb, path: string) => RouteLookup`. At build: for each `[method, route]` of `Object.entries(table)` (narrow `method` with `isRpcMethod` from ./methods.ts, throwing `new Error(\`not a method: ${method}\`)` otherwise), split `route.path` into segments; throw `new Error(\`two routes are ${route.verb} ${route.path}\`)` when a verb and path repeat. Sort the compiled routes so that, segment by segment, a literal segment comes before a `{param}` one. The returned function splits `path` (strip one trailing "/" unless the path is "/"), decodes each segment with `decodeURIComponent` (a segment that throws makes the lookup "no-path"), and walks the sorted routes: a route matches when every literal segment is equal and the counts are equal; each `{name}` takes the decoded segment. The first match whose verb equals `verb` is the answer. When some route matched the path but none had the verb, the answer is "no-verb"; when none matched, "no-path".
- `export function queryParams(schema: z.ZodType, search: URLSearchParams): Record<string, unknown>`. When `schema` is not a `z.ZodObject`, return `{}`. Otherwise, for each key of `search` (once per key): look up `schema.shape[key]`, unwrap `z.ZodOptional`, `z.ZodDefault` and `z.ZodNullable` (each has `.unwrap()`), then read: `z.ZodArray` → `search.getAll(key)` (each value through the array element's own rule below); `z.ZodNumber` → `Number(value)` when the text is a finite number, else the text; `z.ZodBoolean` → `true` for "true", `false` for "false", else the text; anything else, and a key the shape does not name → the text. The schema's own parse refuses a value that does not fit; this function never throws.
Create packages/orch/test/routes.test.ts:
1. `pathParamNames("/agents/{target}/steer")` is `["target"]`; `pathParamNames("/agents")` is `[]`.
2. A matcher over a small table (build it as a `Partial` and pass it through a helper that fills every other method with a route `{ verb: "post", path: "/unused/<method>", tag: "daemon", summary: "x" }`, so the type stays `RouteTable` with no cast): `GET /agents/a%20b` against `{ verb: "get", path: "/agents/{target}" }` gives `{ method, pathParams: { target: "a b" } }`.
3. A literal beats a param: with routes `GET /agents/{target}` and `GET /agents/orphans`, `GET /agents/orphans` reaches the second.
4. `POST /agents/x` where only `GET /agents/{target}` exists is "no-verb"; `GET /nothing` is "no-path"; `GET /agents/%E0` is "no-path".
5. Two routes with one verb and path make `routeMatcher` throw.
6. `queryParams(z.object({ n: z.number().optional(), b: z.boolean(), tags: z.array(z.string()), s: z.string() }), new URLSearchParams("n=3&b=true&tags=a&tags=b&s=x&extra=1"))` is `{ n: 3, b: true, tags: ["a", "b"], s: "x", extra: "1" }`.
Verify: src/protocol/routes.ts test/routes.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## R2 The envelope routes REST calls
This builds on packages/orch/src/protocol/routes.ts (another task writes it) with: `type HttpVerb = "get" | "post" | "put" | "patch" | "delete"`, `BODYLESS_VERBS: ReadonlySet<HttpVerb>`, `HTTP_VERBS`, `type RouteMatch = { method: RpcMethod; pathParams: Record<string, string> }`, `routeMatcher(table: RouteTable): (verb, path) => RouteMatch | "no-path" | "no-verb"`, `queryParams(schema: z.ZodType, search: URLSearchParams): Record<string, unknown>`; and on packages/orch/src/protocol/route-table.ts, which exports `ROUTES: RouteTable`.
Edit packages/orch/src/protocol/http.ts: add
```ts
/** The HTTP status a REST call answers each error code with. */
export const STATUS_BY_CODE = {
  INVALID_REQUEST: 400,
  INVALID_PARAMS: 400,
  METHOD_NOT_FOUND: 404,
  UNKNOWN_AGENT: 404,
  IDENTITY_REQUIRED: 403,
  MONITOR_ARMED: 409,
  IDENTITY_UNAVAILABLE: 503,
  HANDLER_ERROR: 500,
  RPC_ERROR: 500,
} as const satisfies Record<RpcErrorCode, number>;

/** The header a REST call carries its caller credential in, as JSON. */
export const CALLER_HEADER = "orch-caller";
```
with `import type { RpcErrorCode } from "./enums.ts";`.
Edit packages/orch/src/daemon/server/http-envelope.ts:
- Delete the local `STATUS_BY_CODE`. `callAnswer` writes `${status} ${STATUS_CODES[status]}` where `status` is 200 for a reply and `STATUS_BY_CODE[response.error.code]` for an error; `STATUS_CODES` from `node:http`.
- `Head` becomes `{ ends: ExchangeEnd | "called"; call: RestCall | undefined; length: number | undefined; bearer: string | undefined; caller: string | undefined }` with
  ```ts
  /** A REST call's route and the params its path and query carry. */
  interface RestCall {
    readonly match: RouteMatch;
    readonly verb: HttpVerb;
    readonly query: URLSearchParams;
  }
  ```
  `CallExchange` gets `readonly call: RestCall` in place of `method` (keep a `method` getter out: callers read `exchange.call.match.method`).
- Add `const MATCH_ROUTE = routeMatcher(ROUTES);` and a guard `isHttpVerb(value: string): value is HttpVerb` (`HTTP_VERBS` includes it).
- `readStartLine`: split the target at the first "?" into `path` and `search`. When `END_BY_PATH` has the path: refuse "405 Method Not Allowed" unless the verb is POST, else the line head as now. Otherwise the verb lowercased must pass `isHttpVerb` (else "405 Method Not Allowed"); `MATCH_ROUTE(verb, path)`: "no-path" → "404 Not Found", "no-verb" → "405 Method Not Allowed", a match → `{ ends: "called", call: { match, verb, query: new URLSearchParams(search) }, ... }`. The `/rpc/<method>` branch goes: there is no such path any more.
- `withHeader`: the header named `CALLER_HEADER` sets `caller` to its text.
- `openExchange`: a called head with no length and a bodyless verb opens with length 0; every other missing length is "411 Length Required" as now.
- `readBody` for a call: `const schema = RPC_PARAMS[call.match.method]`. Body params: for a bodyless verb, `{}`; else the body text parsed as JSON when it is not blank, and it must be a record (`isRecord` from ../../json.ts), else "400 Bad Request". Caller: when `head.caller` was sent, `JSON.parse` it (a throw is "400 Bad Request") and set it as `caller`. Then `params = { ...queryParams(schema, call.query), ...body, ...call.match.pathParams, ...(caller === undefined ? {} : { caller }) }`. When `schema instanceof z.ZodUndefined` and `params` has no keys, the request line carries no params. Stream methods write ACCEPTED as now. The request line is `{ id: CALL_ID, method: call.match.method, params? }` as now. Carry `caller` from the head into the exchange (add `readonly caller: string | undefined` to `RestCall`, filled in openExchange) so readBody sees it.
- The L1-2 comment: `/rpc` and `/next` carry request lines for bridges; every other path is a REST call routed by ROUTES.
Edit packages/orch/src/daemon/server/rpc.ts: where it reads `exchange.method`, read `exchange.call.match.method`.
Edit packages/orch/test/orchd-rpc-http.test.ts: add `function get(path: string, headers: readonly string[] = []): string` that builds `GET <path> HTTP/1.1` with `Host: orchd`, the headers, and no Content-Length. Change the four `/rpc/<method>` tests to REST: `POST /rpc/ack` → `POST /deliveries/{id}/ack` with the id in the path and an empty JSON body `{}`; `/rpc/no-such-method` → `GET /no/such/path`, status 404; add `POST /daemon/status` → status 405; `/rpc/self` with bad params → `GET /self` with header `Orch-Caller: 42`, status 400 with code INVALID_PARAMS; `/rpc/watch` → `GET /monitor` with header `Orch-Caller: <the JSON of caller>`. These paths are the routes route-table.ts gives `ack` (POST /deliveries/{id}/ack), `daemon-status` (GET /daemon/status), `self` (GET /self) and `watch` (GET /monitor).
Verify: src/protocol/http.ts src/daemon/server/http-envelope.ts src/daemon/server/rpc.ts test/orchd-rpc-http.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## R3 The OpenAPI document comes from the routes
This builds on packages/orch/src/protocol/routes.ts (another task writes it): `ROUTE_TAGS: Record<RouteTag, string>`, `BODYLESS_VERBS`, `pathParamNames(path): string[]`, `type Route = { verb, path, tag, summary, internal?: true }`; on packages/orch/src/protocol/route-table.ts exporting `ROUTES: RouteTable` (every RpcMethod to a Route); and on packages/orch/src/protocol/http.ts exporting `STATUS_BY_CODE: Record<RpcErrorCode, number>` and `CALLER_HEADER = "orch-caller"`.
Edit packages/orch/scripts/protocol/openapi.ts:
- `ProtocolSchemas` gains `readonly routes: Readonly<Record<string, Route>>`.
- `methodOperation(method, entry, pushed, components)` builds one operation for `route = schemas.routes[method]` (throw when there is none):
  - `operationId: method`, `summary: route.summary`, `tags: [route.tag]`, and `"x-internal": true` when `route.internal`.
  - The params schema is `properties.params` (as now). Its properties, when it has any, are split: each name in `pathParamNames(route.path)` is a path parameter (`in: "path"`, `required: true`, its property schema); `caller` is a header parameter (`in: "header"`, `name: "Orch-Caller"`, `required` when `caller` is in the params' `required`, `content: { "application/json": { schema: <caller's property schema> } }`); `actor`, `actorSpace` and `actorIsOperator` are left out (orchd stamps them). For a verb in `BODYLESS_VERBS`, every other property is a query parameter (`in: "query"`, `required` from the params' `required`, its schema; an array gets `style: "form", explode: true`). For any other verb, the other properties make the request body: one object schema named `${typeName(method)}Body` in the components (through `named`) with those properties and the matching subset of `required`, `required: true` on the requestBody when that subset is not empty. A method that takes no params has no parameters and no body.
  - Responses: "200" as now; then one response per distinct value of `STATUS_BY_CODE`, keyed by the status as a string, with `description` naming the codes that answer it (`"INVALID_REQUEST or INVALID_PARAMS"`) and the RPCError content as now. No `default` response.
  - The operation sits under its verb: return `{ [route.verb]: operation }`.
- `openApiDocument`: paths come from the routes: `paths[route.path] = { ...paths[route.path], ...methodOperation(...) }`, so two verbs on one path share it. `linePaths()` stays and both its operations get `"x-internal": true`. Add top-level `tags: Object.entries(ROUTE_TAGS).map(([name, description]) => ({ name, description }))`.
Edit packages/orch/scripts/protocol/export.ts:
- Pass `routes: ROUTES` into `openApiDocument`.
- Add to `problems`, for each method: every path param name that is not a property of its params schema (`a route of <method> names {<p>}, which <method>'s params do not have`); for a bodyless verb, every query property whose schema is not a string, number, boolean, enum or array of those (`<method> is <verb> but its param <p> cannot travel in a query`). Read these from the probe JSON Schema of `methods.<method>.params`.
Verify: scripts/protocol/openapi.ts scripts/protocol/export.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
