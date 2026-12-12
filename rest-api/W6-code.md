Read first: packages/orch/src/protocol/routes.ts, packages/orch/src/protocol/route-table.ts, packages/orch/src/protocol/http.ts, packages/orch/src/daemon/server/http-envelope.ts (readStartLine, readBody: the router this mirrors). Goal: every HTTP client of orchd calls the REST routes; the `/rpc` and `/next` line envelopes go. You work in the shared checkout: touch only the files your task names.

## T7 One builder for a REST request
Create packages/orch/src/protocol/rest-request.ts:
```ts
// The HTTP request that calls one method over REST: the inverse of the router in
// src/daemon/server/http-envelope.ts. A TypeScript client builds its calls here; another
// language generates the same from protocol/openapi.json.
import type { ParamsOf, RpcMethod } from "./methods.ts";
import { ROUTES } from "./route-table.ts";
import { BODYLESS_VERBS, type HttpVerb } from "./routes.ts";
import { CALLER_HEADER, CONTENT_TYPES } from "./http.ts";

export interface RestRequest {
  readonly verb: HttpVerb;
  /** The path with its params filled in, and the query for a bodyless verb. */
  readonly target: string;
  readonly headers: Readonly<Record<string, string>>;
  /** The JSON body, or undefined for a bodyless verb. */
  readonly body: string | undefined;
}

export function restRequest<M extends RpcMethod>(method: M, params: ParamsOf<M>): RestRequest
```
Body of `restRequest`: `route = ROUTES[method]`; `rest` is a copy of `params` as a record (`isRecord` from ../json.ts; a method with no params gives `{}`). Each `{name}` of the path is replaced by `encodeURIComponent(String(rest[name]))` and deleted from `rest`; a missing one throws `new Error(\`${method} needs ${name}\`)`. When `rest.caller !== undefined`, `headers[CALLER_HEADER] = JSON.stringify(rest.caller)` and it is deleted. For a verb in BODYLESS_VERBS: each remaining key with a defined value goes in a URLSearchParams (an array appends each item, anything else `String(value)`); a non-empty query is appended as `?<query>`; `body` is undefined. Otherwise `body = JSON.stringify(rest)` and `headers["content-type"] = CONTENT_TYPES.json`.
Create packages/orch/test/rest-request.test.ts: a round trip through the router's own pieces (`routeMatcher(ROUTES)` and `queryParams` from routes.ts, `RPC_PARAMS` from methods.ts): for each case, split `target` at "?", match the path, and rebuild params as the router does (`{ ...queryParams(RPC_PARAMS[method], search), ...JSON.parse(body ?? "{}"), ...pathParams, caller from the header }`); it equals the params sent. Cases: `steer` `{ target: "a b/c", text: "go" }` (the target survives encoding); `queue-list` `{ history: true }`; `agent-wait` with a target, a status and a timeoutMs; `daemon-status` with no params (target `/daemon/status`, no body); a method with a `caller` (use `questions` with a caller fixture built from test/helpers the way test/orchd-rpc-http.test.ts builds one). Plus: a missing path param throws. Reach that case without a cast: export from rest-request.ts a second function `restRequestFor(method: RpcMethod, params: unknown): RestRequest` that `restRequest` calls, and test it with `restRequestFor("steer", { text: "x" })`.
Verify: src/protocol/rest-request.ts test/rest-request.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T8 The Claude mod calls REST routes
This builds on packages/orch/src/protocol/rest-request.ts (another task writes it; it may land while you work): `restRequest<M extends RpcMethod>(method: M, params: ParamsOf<M>): { verb: HttpVerb; target: string; headers: Record<string, string>; body: string | undefined }`. Import it as `orch/core/protocol/rest-request.ts`, the way daemon.ts imports the other protocol modules.
Edit packages/orch/extensions/claude/daemon.ts:
- `post` becomes `send($, options, method, params, timeoutMs)`: `const request = restRequest(method, params)`; init `{ method: request.verb.toUpperCase(), headers: request.headers, ...(body), ...(timeoutMs) }`; fetch `http://orchd${request.target}` over the socket; the loopback fallback as now, with `authorization` added to `request.headers`.
- Add `class RefusedError extends Error` (orchd answered, with a non-2xx status: its message is `<code>: <message>` from the RPCError body when it parses, else `HTTP <status>`).
- `call<M extends RpcMethod>(..., method: M, params: ParamsOf<M>, timeoutMs): Promise<ResultOf<M>>`: `send`; a non-ok answer throws RefusedError; else `daemonResult(method, JSON.parse(response.text))`.
- `report(requests)`: `Promise.allSettled` of one `call` per request with `options.reportTimeoutMs`: all fulfilled → "accepted"; any RefusedError → "refused"; else "unreachable".
- `callerAgent`, `toolRuling`, `askedState`: one `call` each (`self`, `tool-gate`, `await-answer`), same results and same rejections as now.
- `nextPushes($, options, params: ParamsOf<"await-pushes">)`: one `call("await-pushes", params, HTTP_MAX_TIMEOUT_MS)`; return `{ place: result.place ?? undefined, deliveries: result.deliveries, monitor: result.monitor }`. Delete `watchPlace` and the "sent no pushes" throw: an empty answer is the long poll timing out, and the loop asks again.
- `Request` stays as the type `report` takes. Delete `exchange` and the imports it alone used (codec, lines, HTTP_PATHS, HttpPath).
- The L1-2 comment: the mod calls orchd's REST routes over its socket, else its loopback port.
Edit packages/orch/extensions/claude/mod.ts `followPushes`: build `params: ParamsOf<"await-pushes">` = `{ ...(caller === undefined ? {} : { watch: { caller, ...(place) } }), ...(agent === undefined ? {} : { attach: { key: agent.key } }), waitMs: HTTP_MAX_TIMEOUT_MS - session.daemon.reportTimeoutMs }` and pass it to `nextPushes`. The rest of the loop stays.
Edit packages/orch/test/claude-mod-daemon.test.ts (and any other test the change breaks among claude-mod*.test.ts): its fake orchd answers REST calls (verb and path from ROUTES, JSON body) in place of request lines.
Verify: extensions/claude/daemon.ts extensions/claude/mod.ts test/claude-mod-daemon.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
