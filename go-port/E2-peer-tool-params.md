# E2: the peer tools take one flag name each

The peer tools take a camelCase `allSpaces` beside their snake_case flag, a second name for the same switch. orch keeps one shape (CLAUDE.md Rule 8): `orch_agents` takes `all_spaces`, `orch_send` and `orch_read` take `cross_spaces`, and `allSpaces` goes from all three, on both sides.

The daemon's `peer-view` request also has a field named `allSpaces` (`src/protocol/methods.ts` L38, `peerViewParams` in Go): that is the protocol's own field, not a tool flag. Leave it and every `allSpaces` function parameter in `src/agent/peers.ts` and `internal/agent/peers.go` alone.

TypeScript paths are under `packages/orch/`, Go paths under `packages/orch-go/`.

Verify a TypeScript file with `bunx oxlint <files>` from the repo root, a Go file with `gofmt -l <files>` printing nothing. Do not run `tsc`, `go vet`, `go test` or any other go command, and not `bun check` or `bun test`: the lead runs them.

## T1 one flag name per peer tool
Edit `src/agent/peers.ts`:
- `OrchSendParams`, `OrchReadParams`, `OrchAgentsParams` (L240 to L256): delete each `allSpaces?: boolean;`.
- `orch_agents` (L302): delete the `allSpaces` parameter line; the call reads `params.all_spaces === true`.
- `orch_send` (L328) and `orch_read` (L349): delete the `allSpaces` parameter line; `crossSpace` is `params.cross_spaces === true`.
Edit `internal/agent/peer-tools.go`:
- `peerToolOptions` (L39): delete `AllSpacesAlt`.
- `peerToolEnabled` (L47) takes one `*bool` and is `flag != nil && *flag`; its three callers (L125, L139, L152) pass `options.AllSpaces`, `options.CrossSpaces`, `options.CrossSpaces`.
- The three JSON schemas (L120, L138, L147): delete the `"allSpaces":{…}` property from each.
Then grep `allSpaces` in `test/` and in `internal/agent/*_test.go`: a test that sends the tool flag `allSpaces` to one of these three tools changes to `all_spaces` or `cross_spaces`. A test of the `peer-view` field stays.
Verify: src/agent/peers.ts internal/agent/peer-tools.go, and each test file you changed
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
