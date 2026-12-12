# rest-api
orchd's HTTP API becomes resource-oriented REST: each method gets a resource path and its proper verb, described by a professional OpenAPI document. zod in `packages/orch/src/protocol/` stays the one source. The spec, the server router and every generated client come from it.

## Design
- **Route table.** `src/protocol/routes.ts` holds `ROUTES`, one route for every `RpcMethod`, typed as an exhaustive record so a new method without a route fails `tsc`. A route has a verb, a path with `{param}` segments, a tag, a summary and an internal flag.
- **Params.** Path params are top-level string params of the method. GET and DELETE take the rest as typed query params, and only scalars and string arrays fit there; the export refuses anything else. POST, PUT and PATCH take a JSON body.
- **Identity.** `caller` travels in the `Orch-Caller` header, not in params. orchd stamps the actor fields, and a client never sends them.
- **One dispatcher.** The router in `src/daemon/server/http-envelope.ts` matches the verb and path, builds params, and hands one request line to `handleLine`. The `/rpc` and `/next` line envelopes stay for bridges and are marked `x-internal`.
- **Errors.** `STATUS_BY_CODE` moves to `src/protocol/http.ts`. The spec lists each status with `RPCError`.
- **Docs.** Descriptions live in zod: `.meta({ id, description })` on named schemas and `.describe()` on fields. A JSDoc comment that describes a wire field moves there, and a comment about code stays a comment. The export fails on any schema, field or route without one.
- **Go.** It reads only the generated `internal/orchd`, dialed by `internal/daemon`. `internal/protocol`, `internal/client` and `rpc.schema.json` go.

## Lanes
| Lane | Work | Agents |
|---|---|---|
| luna | design-sensitive code: router, routes, export, Go, typed fields | 4 |
| haiku | per-file description passes, route rows, tests | 4 |

## Start
orch queue load rest-api/W0-luna.md --lane luna
orch queue load rest-api/W0-haiku.md --lane haiku
orch spawn luna-1 luna-2 luna-3 luna-4 --lane luna --tab rest-luna --harness pi --model openai-codex/gpt-6-luna --worktree
orch spawn haiku-1 haiku-2 haiku-3 haiku-4 --lane haiku --tab rest-haiku --harness claude --model haiku --worktree
orch queue load rest-api/W1-luna.md --lane luna

## Checkpoint 0, after the lookups
read: rest-api/findings/*.md. Then write W2 from them: the route table, the router, descriptions per file, typed fields.
