Read first: rest-api/plan.md (Design), packages/orch/src/protocol/routes.ts, packages/orch/src/protocol/http.ts, packages/orch/src/daemon/server/http-envelope.ts, packages/orch/scripts/protocol/openapi.ts. Goal: orchd's REST API is documented for a programmer in another language. You work in the shared checkout: touch only the file your task names.

## T6 The API's README
Create packages/orch/protocol/README.md, for a programmer writing a client in any language. Plain sentences, no marketing. Sections:
1. What it is: orchd's REST API, described by openapi.json beside this file (OpenAPI 3.2.1), generated from the zod schemas in src/protocol/ by `bun run protocol`; never edit the JSON by hand.
2. Reaching orchd: the unix socket `orchd.sock` in the orch dir (`$ORCH_DIR`, else `~/.orch`), or loopback TCP on the port in `orchd.port` with `Authorization: Bearer <orchd.token>`. Take the file names from DAEMON_FILES in src/protocol/discovery.ts.
3. Calls: each operation's verb and path; path params; GET and DELETE params in the query (arrays as repeated keys); other verbs take a JSON object body. The caller credential travels as JSON in the `Orch-Caller` header (CALLER_HEADER); orchd stamps the actor fields itself.
4. Answers: 200 with the JSON result; an error answers the status in STATUS_BY_CODE with an `RPCError` body `{ code, message }` (list each code and its status as a table). A stream operation answers `application/x-ndjson`: its reply line, then each pushed line.
5. Generating a client: point any OpenAPI 3.x generator at openapi.json; packages/orch-go does it with oapi-codegen (`go run ./cmd/apigen`). Operations tagged `peers` or `harness`, and the `/rpc` and `/next` line envelopes, are `x-internal`: orchd and harness bridges call them, a client does not.
6. Example: `curl --unix-socket ~/.orch/orchd.sock http://orchd/daemon/status`.
Verify: none (a Markdown file).
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>" or "blocked: <exact error>".
