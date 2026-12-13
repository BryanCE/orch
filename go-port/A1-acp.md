# go-port wave A1: the ACP client as its own Go module

Goal: `packages/acp-go`, a standalone Go module that speaks the client side of the Agent Client Protocol, standard library only, wire-compatible with the TypeScript SDK the project uses today.

The spec is go-port/findings/ACP-spec.md. Each task names the sections it implements. Read those sections whole before writing: they hold the wire shapes, the SDK's quoted behaviour and the Go signatures. Where a section gives a Go signature, use it as written.

Rules for every task:
- The module is `github.com/BryanCE/orch/packages/acp-go`, in the directory packages/acp-go, package `acp` at its root, with the Go version of packages/orch-go/go.mod.
- Standard library only. No dependency in go.mod.
- The module knows the Agent Client Protocol and nothing else. No file in it names orch, a harness, a plexer, or any path, setting or word of this repository. Its doc comments are written for a stranger who found the package on its own.
- Every exported name has a doc comment. Every wire shape matches schema 1.31.0, the version in spec section 1.
- Only the stable methods of spec section 3. The unstable ones are left out.
- Tests use the standard `testing` package, an in-memory pipe (`io.Pipe` or `net.Pipe`) and a scripted fake agent, as spec section 8.9 lays out. No test starts a real agent.
- Never run `go build`, `go test`, `go run`, `go generate` or any `orch` command. Verify: from packages/acp-go, `gofmt -l .` prints nothing and `go vet ./...` passes. A vet error in a file another task of this wave owns is that task's: report "pending" and name it.
- Each section ends with these two lines:
  Do only this. If something does not fit, report it in one line and stop.
  Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

Decisions on the spec's open questions, section 9. They are settled: implement them.
1. An unknown `sessionUpdate` variant reaches the handler as `UnknownSessionUpdate`, carrying the raw JSON.
2. The read goroutine dispatches in arrival order. A response is delivered after every notification that arrived before it has been handled.
3. Concurrent prompts on one session are allowed: the package holds no per-session lock.
4. A `null` request id is accepted on read and never written.
5. The line limit is `Options.MaxMessageBytes`, defaulting to `DefaultMaxMessageBytes`.
6. Line endings, and 7. replies to a bad line, are exactly what the SDK does, as section 2 quotes.
8. A field is decoded leniently only where the schema annotates it so.
9. `CodeUnsupportedProtocol = -32022` is declared, with a comment that the SDK defines it and the schema does not.
10. `rawOutput` is a `Nullable`: null and absent stay distinct.
11. The schema is pinned at 1.31.0.
12. A `tool_call_update` for a tool call never announced is delivered as it is.
13. When the `context.Context` of a request ends, the package sends `$/cancel_request` for that id and returns `ctx.Err()`. `session/cancel` is sent only by an explicit call.

## T1 The module, the versions, the method names and the JSON-RPC core
Spec sections 1, 2, 8.1 and 8.2.
New files in packages/acp-go: `go.mod`, `doc.go`, `version.go`, `methods.go`, `jsonrpc.go`, `jsonrpc_test.go`, `README.md`, and `schema/schema.json` with `schema/meta.json`, copied byte for byte from the stable schema files the installed SDK bundles: find them under node_modules with `find . -path '*@agentclientprotocol/sdk*' -name 'schema*.json'`, and take the stable one, not `schema.unstable.json`. Add `schema/NOTICE` naming the upstream repository `agentclientprotocol/agent-client-protocol`, the tag `schema-v1.31.0` and its licence, read from the SDK's own LICENSE file.
`jsonrpc_test.go`: an id of `7` and of `"7"` stay distinct through a round trip; an envelope with no `id` key and one with `"id": null` classify differently; no `result` key and `"result": null` classify differently; every error code constant has the value in section 2.
`README.md`: what the package is, the protocol and schema version, a twenty-line example that starts an agent and sends one prompt, and what is not covered yet. No mention of this repository.

## T2 Framing and the connection
Spec sections 2, 5, 8.3 and 8.4. Builds on T1's `ID`, `Error` and `message`.
New files: `framing.go`, `framing_test.go`, `conn.go`, `conn_test.go`.
One read goroutine. Each incoming request is handled in its own goroutine so a slow handler never blocks the reader, while notifications are handled in arrival order. Every call takes a `context.Context`. Closing the connection fails every pending call with an error for which `errors.Is(err, ErrClosed)` holds.
Tests, from section 8.9: the framing table of section 2 line by line; a response matched to its call when responses arrive out of order; a hundred concurrent calls from a hundred goroutines each get their own answer; a cancelled context sends `$/cancel_request` and returns `ctx.Err()`; close fails pending calls; an oversized line closes with `*MessageTooLargeError`; a request for an unknown method is answered with `-32601`.

## T3 The type generator and the generated types
Spec sections 4, 8.1 and 8.5.
New files: `internal/gen/main.go` with its helpers and `internal/gen/gen_test.go`. The generator reads `schema/schema.json` and writes `types_gen.go` and `zz_codec_gen.go` at the module root, as section 8.5 describes: every object type, every enum, `Meta` and unknown-field passthrough, and the schema's decode annotations. It takes `-check`, which writes nothing and exits non-zero when a generated file differs. Add `//go:generate go run ./internal/gen` to `doc.go`'s neighbour `generate.go`.
You do not run the generator. `gen_test.go` covers it over small schema documents passed as bytes: an object with a required and an optional field; an enum; a field with each decode annotation; `_meta`; an unknown field kept through a round trip.
Report "pending: types_gen.go, zz_codec_gen.go" when the generator and its tests are written: the lead has it run.

## T4 Meta, optional values and the unions
Spec sections 4, 8.5 and 8.6. Builds on T3's generated types.
New files: `meta.go`, `optional.go`, `unions.go`, with their tests. Every union of section 4 is a Go interface with a kind method, one type per variant, and a decoder that reads the discriminating field. Tests take one JSON example per variant from the spec and require decode then encode to give back equal JSON.

## T5 The typed client and the process helper
Spec sections 3, 5, 7, 8.7, 8.8 and 8.9. Builds on T2 and T4.
New files: `client.go`, `process.go`, `client_test.go`, `process_test.go`, and `testdata/` with the example lines of section 3.
`ClientConn` has one method per client-to-agent call of section 3, and the handler interfaces for every agent-to-client request and notification. A handler the caller leaves out answers a request with `-32601`.
Tests: the fifteen cases of section 8.9 against a scripted fake agent, including the full lifecycle of section 5: initialize, new session, a prompt with updates of every variant, a permission request answered, cancel with a pending permission request, and load with replay.

## T4a Finish the unions
`unions.go` holds some of the unions of spec section 4.1. Write the rest: list every union section 4.1 names, find which ones `unions.go` lacks, and add each with its interface, its variant types, its `unmarshal<Union>` and `marshal<Union>`, and a round-trip test per variant from the spec's examples. The generated files do not exist yet: write against the names the generator in `internal/gen` gives. Report which unions you added, and "pending" if vet fails only on generated names.
