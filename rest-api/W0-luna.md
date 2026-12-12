Read first: packages/orch/scripts/protocol/export.ts, packages/orch/scripts/protocol/openapi.ts, packages/orch/protocol/openapi.json (its shape, not every line). Goal: orchd's HTTP API becomes resource-oriented REST (GET /agents, POST /agents/{name}/steer, DELETE /agents/{name}, ...) with a professional OpenAPI document: descriptions, tags, per-status errors, no untyped values. This lookup gathers the facts the lead designs from. Read only. Edit no source file.

## L5 How orchd serves HTTP today
Question: how does an HTTP request reach a handler, and what must a REST router change?
Answer, with file:line for each:
1. Every listener orchd opens (unix socket, TCP), where, and how a connection is told apart as HTTP or bare lines.
2. packages/orch/src/daemon/server/http-envelope.ts: the start-line parse, the path table, the verb check, the headers read (authorization, content-length, content-type), every refuse() status, how `/rpc/<method>` becomes a request line, and how `callAnswer` and stream answers are written.
3. packages/orch/src/daemon/server/rpc.ts: `answer`, `handleLine`, the dispatch from method to handler, and where identity (caller) and governance are checked.
4. Every test that drives HTTP on orchd (test/orchd-rpc-http.test.ts, test/await-pushes.test.ts, any other): the helper it uses and what it asserts.
5. What stays bare lines and never becomes REST: the peer link, harness bridges, anything else.
Write the answer to /home/bryan/orch/rest-api/findings/server.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/server.md" or "blocked: <exact error>".

## L6 Every HTTP client of orchd
Question: what speaks HTTP to orchd, with which path, verb, body and headers?
Look in packages/orch/src (daemon/client/, agent/, commands/, hosts/), packages/orch/extensions (claude, pi, codex), packages/web/src, packages/orch-go. For each client, one line: `file:line | path | verb | body content type | which methods it sends | how it reads the answer (lines, JSON, stream)`. Then one line per client on how it dials (unix socket path, TCP port, token).
Write the answer to /home/bryan/orch/rest-api/findings/clients.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/clients.md" or "blocked: <exact error>".

## L7 The untyped values in the document
These nodes of packages/orch/protocol/openapi.json are `{}`, so a generated client reads them as any:
components.schemas TaskAttempt.properties.result, RunRecord.properties.result, AgentReading.oneOf[0].properties.lookup.oneOf[0].properties.payload, RPCError.properties.data, ToolGateParams.properties.input, TaskOptions.additionalProperties, TaskOptions.properties.constraints.additionalProperties, ControlOutcomeParams.properties.requested.additionalProperties.
For each: the zod declaration (file:line, under packages/orch/src/protocol/), every place that writes a value into it (file:line), the shapes those writers put there (as TypeScript types or schema names), and a proposed zod schema that admits exactly those shapes, using schemas that already exist where one fits (name them).
Write the answer to /home/bryan/orch/rest-api/findings/untyped.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/untyped.md" or "blocked: <exact error>".

## L8 Where the descriptions come from
Question: what text exists today to describe every schema and field, and how does zod carry it into JSON Schema?
1. For each file in packages/orch/src/protocol/ and packages/orch/src/protocol/shapes/, and packages/orch/src/settings/schema.ts: the number of named schemas (`.meta({ id })`), of object fields, of fields with a `/** */` comment above them, and of fields with none. One line per file.
2. packages/orch/src/settings/registry.ts: how `HELP` is keyed, and whether every key of SETTINGS_DEFAULTS has a help line (list any that have none).
3. Read zod's own source in node_modules (zod v4: `describe`, `meta`, the global registry, and toJSONSchema's handling of `description` and `id`). Answer: (a) does `.describe("x")` on a schema that has `.meta({ id })` keep the id, drop it, or register a second schema with the same id; (b) does `.meta({ id, description })` emit `description` on the component; (c) does `.describe()` on a field emit `description` beside a `$ref`. Quote the zod lines (file:line) that decide each.
Write the answer to /home/bryan/orch/rest-api/findings/descriptions.md (an absolute path: write it there even when you run in a worktree). Edit no other file.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: rest-api/findings/descriptions.md" or "blocked: <exact error>".
