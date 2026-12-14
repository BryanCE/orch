# S3: Host link

## Format

- **Transport/framing:** orchd starts `ssh ... orch host serve` on the configured destination. SSH stdin/stdout carry a bidirectional daemon RPC stream; `host serve` connects to that host's local orchd (starting it if needed) and pipes bytes both ways. Each message is one UTF-8 JSON object followed by `\n`; requests and replies share the connection, with stream lines interleaved. The far side's forced `authorized_keys` command pins the link to `orch host serve --origin <HostId>` and `restrict` disables forwarding, agent forwarding and pty (`packages/orch/src/hosts/ssh.ts:83-89`; `packages/orch/src/hosts/link.ts:59-65`; `packages/orch/src/daemon/client/serve.ts:32-38`; `packages/orch/src/protocol/codec.ts:19-21,44-46`).
- **Authentication/identity:** orch's dedicated Ed25519 key is authorized on the destination only for the forced command; SSH checks the saved host key strictly and uses only orch's key (`packages/orch/src/hosts/ssh.ts:24-42,83-89`). On the destination, `host serve` reads its own orchd token and sends `peer-hello` with `origin` (the forced-command HostId) and `token` (nonempty string). The local orchd compares the token with its daemon token; mismatch returns `IDENTITY_REQUIRED`. Success binds the connection to `origin` as its peer and replies with the host greeting (`packages/orch/src/daemon/client/serve.ts:34-35`; `packages/orch/src/daemon/server/rpc.ts:100-110`; `packages/orch/src/protocol/methods.ts:324`). The greeting contains `host: HostIdentity { id: HostId, name: string, os }`, `commit: string | null`, and `version: string` (`packages/orch/src/protocol/shapes/host.ts:8,14-18`; `packages/orch/src/hosts/greeting.ts:8-9`). The host id is a hash of the OS machine id; the raw id does not leave the host (`packages/orch/src/hosts/identity.ts:39-45,57-62`).
- **RPC and forwarding:** after hello (id `0`), each side sends regular daemon RPC request lines with increasing numeric ids, `method`, `params`, and optional `once`; the response id matches, with either a reply result or an error. A host-link request that is made once may carry `once` for retry deduplication (`packages/orch/src/hosts/link.ts:61-65,285-300`; `packages/orch/src/protocol/lines.ts:10-17`). The receiving orchd puts the authenticated `peer` on request context. A request to act on a remote agent is sent over `HostLink.call`/`deliver`; handlers that forward a host-targeted request use that host's link and refuse a request from a linked peer from chaining onward (`packages/orch/src/daemon/server/handlers/chained.ts:6-14`; `packages/orch/src/daemon/server/handlers/host.ts:75-80`).

## Example

The test fixture demonstrates the exchange: `peer-hello` with id `0` receives `{kind: "reply", id: 0, result: GREETING}`; `GREETING` has host identity, commit, and version (`packages/orch/test/hosts-serve.test.ts:22,72-76`). The live request includes `{origin, token}` from the forced command and destination token file (`packages/orch/src/daemon/client/serve.ts:34-35`). A successful reply has result `{host:{id,name,os},commit,version}` (`packages/orch/src/daemon/server/rpc.ts:107-110`; `packages/orch/src/hosts/greeting.ts:8-9`).

## Writers and readers

| File:line | Language | Direction / role |
|---|---|---|
| `packages/orch/src/hosts/ssh.ts:24-42,79-89` | TypeScript | Writes SSH argv and the restricted forced-command authorized_keys line. |
| `packages/orch/src/hosts/link.ts:285-300,469-470` | TypeScript | Writes RPC requests to the SSH child's stdin and starts `host serve`; reads/decodes its stdout lines and resolves replies (`packages/orch/src/hosts/link.ts:489-501`). |
| `packages/orch/src/daemon/client/serve.ts:32-38` | TypeScript | Reads local orchd token; writes `peer-hello`; pipes SSH input to orchd and orchd output to SSH stdout. |
| `packages/orch/src/daemon/server/rpc.ts:100-110,366-385` | TypeScript | Reads and validates hello, authenticates/binds the peer, writes greeting reply; dispatches subsequent request lines. |
| `packages/orch/src/daemon/server/handlers/chained.ts:6-14` | TypeScript | Forwards an eligible host-targeted RPC through `HostLinks`; refuses chained forwarding. |
| `packages/orch-go/internal/hosts/link/link.go:498-521` | Go | Writes RPC requests to SSH stdin; its line reader handles replies/events. |
| `packages/orch-go/internal/daemon/client/serve.go:34-63` | Go | Reads local orchd token, writes `peer-hello`, pipes both directions. |
| `packages/orch-go/internal/daemon/server/rpc.go:475-503` | Go | Reads/authenticates hello, binds peer identity, writes greeting reply. |
| `packages/orch-go/internal/daemon/server/handlers/chained.go:13-30` | Go | Forwards eligible requests through the host link; refuses chained forwarding. |

## Existing schemas

- `HOST_IDENTITY` and `HOST_GREETING` zod schemas: `packages/orch/src/protocol/shapes/host.ts:6-18`; OpenAPI component `HostIdentity` and `HostGreeting` (`packages/orch/protocol/openapi.json:16625-16654` for `HostGreeting`; `HostIdentity` immediately precedes it).
- `peer-hello` params and result zod schemas: `packages/orch/src/protocol/methods.ts:324,543`; OpenAPI component `PeerHelloBody` at `packages/orch/protocol/openapi.json:27681-27700`, and result references `HostGreeting` at `packages/orch/protocol/openapi.json:13380-13391`.
- Generic request/reply/error line schemas: `packages/orch/src/protocol/lines.ts:10-31`; request encoding and newline framing: `packages/orch/src/protocol/codec.ts:19-21,44-46`. The OpenAPI `PeerHelloBody` component specifies the hello payload, not the newline transport framing.

## TypeScript/Go comparison

No difference found in the link's SSH/forced-command model, `peer-hello` fields and token check, greeting fields, newline-delimited JSON RPC framing, or host-targeted forwarding/refusal. Go writes the same hello request and pipes the same bidirectional stream (`packages/orch-go/internal/daemon/client/serve.go:48-63`); its server binds the peer only after matching the daemon token (`packages/orch-go/internal/daemon/server/rpc.go:475-503`).

Not checked: none.
