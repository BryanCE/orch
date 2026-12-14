# G1: garm protocol as orch uses it

`garm call` is the shared JSON protocol. Both orch implementations send one JSON object on stdin and read stdout as an `{ok: ...}` or `{refused: {code, message}}` envelope. TS launches `["call"]` at `packages/orch/src/grants/garm/index.ts:47`; Go launches `[]string{"call"}` at `packages/orch-go/internal/grants/garm/index.go:175`. The TS/Go envelope readers are respectively `index.ts:24-27` and `index.go:101-109`; garm writes it at `packages/garm/src/main.rs:267-275`.

## Requests and replies

Every request below has the `op` discriminator. The input call types are read by Rust `Call`, which derives `Deserialize` (`packages/garm/src/call.rs:14-27`). `Action` derives both `Serialize` and `Deserialize` (`packages/garm/src/grants.rs:24-28`); `Choice` does too (`grants.rs:45-48`); `EnrolledKey` does too (`packages/garm/src/keys.rs:21-29`). Orch request construction sites are shown per implementation. Go wire reply structs are in `packages/orch-go/internal/grants/garm/index.go`.

| Operation | JSON orch sends | Reply fields orch reads | Rust request / reply type and serialization |
|---|---|---|---|
| state | `{op}` — TS `index.ts:83`, Go `index.go:239` | `signing` — TS schema `index.ts:29`, Go `stateReply` `index.go:112-114` | `Call::State` `call.rs:17`; `Answer::State { signing }` `call.rs:52`, `Answer` Serialize |
| pending | `{op}` — TS `index.ts:86`, Go `index.go:248` | `requests[]` with `id, action{kind,params}, by, at` — TS `index.ts:18-19,31`, Go `pendingReply`/`wireRequest` `index.go:63-76,116-118` | `Call::Pending` `call.rs:18`; `Answer::Pending { requests }` and `RequestView` `call.rs:43-44,53`, Serialize |
| request | `{op, action{kind,params}, by, reuse}` — TS `index.ts:78`, Go `index.go:264` | `request` (same request fields) and `new` — TS `index.ts:31`, Go `requestReply` `index.go:120-123` | `Call::Request` `call.rs:19`; `Answer::Asked` `call.rs:54`, Serialize |
| admit | `{op, action{kind,params}}` — TS `index.ts:88`, Go `index.go:280` | `granted` — TS `index.ts:35`, Go `admitReply` `index.go:125-127` | `Call::Admit` `call.rs:24`; `Answer::Admitted` `call.rs:58`, Serialize |
| spend | `{op, action{kind,params}, by}` — TS `index.ts:89`, Go `index.go:296` | `spent` — TS `index.ts:36`, Go `spendReply` `index.go:129-131` | `Call::Spend` `call.rs:25`; `Answer::Spent` `call.rs:59`, Serialize |
| approve | `{op, id, ttl_ms}` — TS `index.ts:90`, Go `index.go:306` | `id, expires` — TS `index.ts:32`, Go `decidedReply` `index.go:133-136` | `Call::Approve` `call.rs:20`; `Answer::Decided` `call.rs:55`, Serialize |
| deny | `{op, id}` — TS `index.ts:92`, Go `index.go:315` | `id` — TS `index.ts:33`, Go `deniedReply` `index.go:138-140` | `Call::Deny` `call.rs:21`; `Answer::Denied` `call.rs:56`, Serialize |
| challenge | `{op, id, ttl_ms}` — TS `index.ts:95`, Go `index.go:322` | `id, nonce, action{kind,params}, expires, signer{signer,key_name}` — TS `index.ts:34`, Go `challengeReply`/`wireSignerRef` `index.go:86-90,142-149` | `Call::Challenge` `call.rs:22`; `Answer::Challenged` and `SignerView` `call.rs:46,57`, Serialize |
| approve-signed | `{op, id, nonce, signature, ttl_ms}` — TS `index.ts:98`, Go `index.go:337` | `id, expires` — TS `index.ts:32`, Go `decidedReply` `index.go:133-136` | `Call::ApproveSigned` `call.rs:23`; `Answer::Decided` `call.rs:55`, Serialize. Rust decodes nonce and signature as hex (`call.rs:23`). |
| set-signing | `{op, to, key_name, key}` — TS `index.ts:100`, Go `index.go:347` | `state` plus `id` for needs-approval, `key_name` for ready, or `signing` for set — TS `index.ts:37-41`, Go `wireStep` `index.go:93-99` | `Call::SetSigning` `call.rs:26`; `SigningStep` `call.rs:64-66`, Serialize |

TS protocol request schemas are declared in `packages/orch/src/grants/garm/index.ts:18-41`; Go JSON field names for its wire structs are declared at `packages/orch-go/internal/grants/garm/index.go:63-149`. Rust serializes reply `Answer` as an untagged enum (`call.rs:49-66`); garm wraps it in `ok`, or emits refusal `code` and `message` (`main.rs:270-271`). Signing reply data derives `Serialize` and `Deserialize` as `Signing` (`grants.rs:93-96`) and its nested `Keyed` (`grants.rs:85-91`).

## Other garm CLI requests

The terminal runner invokes `[verb, "--signer", kind, "--key-name", keyName]`, passes input on stdin, and inherits garm's stderr: TS `packages/orch/src/grants/garm/terminal.ts:22-29`; Go `packages/orch-go/internal/grants/garm/terminal/terminal.go:19-29`. Its permitted TS verbs are `enroll`, `sign`, and `forget`. `sign` stdin is JSON `{nonce, action}` at `packages/orch/src/commands/signer.ts:35` and Rust reads that as `SignRequest`, deriving `Deserialize` (`packages/garm/src/main.rs:280-285`). `enroll` prints a serialized `EnrolledKey` (`main.rs:313`); `sign` prints a hex signature (`main.rs:316`).

## Fields named on only one side

- Rust includes optional `id` in `Answer::Spent` and serializes it when present (`packages/garm/src/call.rs:59,108-110`). TS `SPEND` and Go `spendReply` read only `spent` (`packages/orch/src/grants/garm/index.ts:36`; `packages/orch-go/internal/grants/garm/index.go:129-131`). The successful Rust spend includes `id`; the unsuccessful form omits it. Neither orch client reads this field.
- No request fields differ between the TS and Go clients and Rust `Call` variants. Rust's signing variant fields are tagged `state`/`signer` as expected by both clients; no additional client-read reply fields were found.

## Schema tooling

No `schemars` or `schema` matches exist under `packages/garm/`; it has no schema file or schema command today.

RESULT: done
FILES: /home/bryan/orch/go-port/audit/G1-garm-protocol.md
PARITY ROWS: none
NEEDS: none
OPEN: none
