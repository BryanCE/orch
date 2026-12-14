# garm protocol

orch asks garm for every grant decision. garm holds the signer, the pending requests and the approvals. orch asks garm whether an action passes, records a request for an action that does not pass, approves or denies a request, reads the signer garm holds, and changes that signer. orch reaches garm only through garm's command line and its JSON protocol: one JSON call on stdin to `garm call`, and one JSON answer on stdout. orch never reads or writes garm's files and never uses garm's source.

## Finding garm

orch runs one garm binary. It picks the first of these that applies:

1. The path in `ORCH_GARM_BINARY`, when that variable is set and not empty.
2. `dist/garm/garm-<platform>-<arch>` under the orch package root. `<platform>` and `<arch>` are the runtime's names for the operating system and the processor, such as `linux` and `x64`. On Windows the name ends in `.exe`. The shipped binaries are `garm-linux-x64` and `garm-win32-x64.exe`.

When the file is missing and the human has not chosen garm to approve grants, orch treats garm as holding no signer and makes no call. When the human has chosen garm, a missing binary is an error.

## Environment

orch sets one variable on every garm run: `GARM_DIR` is `<orch dir>/garm`, where garm keeps its history. It replaces any inherited `GARM_DIR`. orch sets no other variable. Inherited variables reach garm unchanged. garm also reads `GARM_KEEP`, `GARM_KEY_NAME`, `GARM_APPROVAL_TTL_MS` and `GARM_CHALLENGE_TTL_MS`. Without `GARM_KEEP`, garm uses its own default keep folder. orch sends the key name and the time to live in each call or verb that takes them.

## Commands

orch runs `garm call` for every grant operation. It runs `garm enroll`, `garm sign` and `garm forget` on the human's terminal, described under the PIN prompt.

### garm call

Argv: `garm call`, with no other argument.

Stdin: one compact JSON object. Its `op` field is a required string that names the operation. The other fields are those of that operation, listed below. orch omits any field the operation does not list.

Stdout: one JSON object, either `{"ok": <result>}` or `{"refused": {"code": <string>, "message": <string>}}`.

Exit codes:

- `0` with `ok`: orch parses `result` with the operation's shape and returns it.
- `0` with `refused`: orch raises a refusal with the code and message. See Refusals.
- Any other exit code, or garm cannot start, or the call runs past the call timeout: orch raises an error. Exit 1 means garm could not answer.
- Stdout is not JSON, is neither envelope, or its result does not match the operation's shape: orch raises an error.

Shared shapes:

| Shape | Fields |
|---|---|
| Action | `kind` string. `params` object from string to string. |
| Request | `id` string. `action` Action. `by` string or null. `at` number, epoch milliseconds. |
| Key | `signer` string. `algorithm` string, `rsa-pkcs1-sha256` or `ecdsa-p256-sha256`. `public_key` string, base64 SubjectPublicKeyInfo DER. `always_verified` boolean. |
| Signing | `state` string, `off` or `signer`. When `signer`: `signer` string, one of `tpm`, `pin`, `hello`. `key_name` string. `key` Key. |

Component: `components.schemas.EnrolledKey` defines Key, and its `algorithm` is `components.schemas.KeyAlgorithm`. No other shape and no operation below has a component. `components.schemas.GrantRequest` is orch's own view of a request and does not match Request.

| Op | Direction | Field | Type | Required | Meaning |
|---|---|---|---|---|---|
| `state` | in | `op` | string | yes | `"state"` |
| `state` | out | `signing` | Signing or null | yes | garm's signing state. null when nothing is chosen. |
| `pending` | in | `op` | string | yes | `"pending"` |
| `pending` | out | `requests` | array of Request | yes | Every request garm holds, in garm's order. orch keeps those whose action kind it knows. |
| `request` | in | `op` | string | yes | `"request"` |
| `request` | in | `action` | Action | yes | The action to ask for. |
| `request` | in | `by` | string or null | yes | The agent that asked, or null. |
| `request` | in | `reuse` | boolean | yes | When true, garm answers with the request already pending for this exact action. |
| `request` | out | `request` | Request | yes | The recorded or reused request. |
| `request` | out | `new` | boolean | yes | True when garm recorded a new request. |
| `admit` | in | `op` | string | yes | `"admit"` |
| `admit` | in | `action` | Action | yes | The action to check. |
| `admit` | out | `granted` | boolean | yes | True when an unspent, unexpired approval of exactly this action exists. Spends nothing. |
| `spend` | in | `op` | string | yes | `"spend"` |
| `spend` | in | `action` | Action | yes | The action whose approval is used. |
| `spend` | in | `by` | string or null | yes | The agent that asked, or null. |
| `spend` | out | `spent` | boolean | yes | True when garm used one approval for this action. |
| `spend` | out | `id` | string | no | Sent by garm. orch does not read it. |
| `approve` | in | `op` | string | yes | `"approve"` |
| `approve` | in | `id` | string | yes | The request to approve. |
| `approve` | in | `ttl_ms` | number | yes | Lifetime of the approval, from orch's approval time setting. |
| `approve` | out | `id` | string | yes | The approved request. |
| `approve` | out | `expires` | number | yes | Epoch milliseconds when the approval ends. |
| `deny` | in | `op` | string | yes | `"deny"` |
| `deny` | in | `id` | string | yes | The request to deny. |
| `deny` | out | `id` | string | yes | The denied request. |
| `challenge` | in | `op` | string | yes | `"challenge"` |
| `challenge` | in | `id` | string | yes | The request to challenge. |
| `challenge` | in | `ttl_ms` | number | yes | Lifetime of the challenge, from orch's challenge time setting. |
| `challenge` | out | `id` | string | yes | The request challenged. |
| `challenge` | out | `nonce` | string, hex | yes | The value the signer signs. |
| `challenge` | out | `action` | Action | yes | The exact action the signer signs. |
| `challenge` | out | `expires` | number | yes | Epoch milliseconds when the challenge ends. |
| `challenge` | out | `signer` | object | yes | `signer` string, one of `tpm`, `pin`, `hello`. `key_name` string. The signer that signs the nonce. |
| `approve-signed` | in | `op` | string | yes | `"approve-signed"` |
| `approve-signed` | in | `id` | string | yes | The request to approve. |
| `approve-signed` | in | `nonce` | string, hex | yes | The nonce from the challenge. |
| `approve-signed` | in | `signature` | string, hex | yes | The output of `sign` for that challenge. |
| `approve-signed` | in | `ttl_ms` | number | yes | Lifetime of the approval, from orch's approval time setting. |
| `approve-signed` | out | `id` | string | yes | The approved request. |
| `approve-signed` | out | `expires` | number | yes | Epoch milliseconds when the approval ends. |
| `set-signing` | in | `op` | string | yes | `"set-signing"` |
| `set-signing` | in | `to` | string | yes | `off`, `tpm`, `pin` or `hello`. |
| `set-signing` | in | `key_name` | string | yes | The key name from orch's grant settings. |
| `set-signing` | in | `key` | Key or null | yes | The enrolled key. null when orch has none. |
| `set-signing` | out | `state` | string | yes | `needs-approval`, `ready` or `set`. It decides which fields below apply. |
| `set-signing` | out | `id` | string | when `needs-approval` | The request the human approves first, with the signer already set. |
| `set-signing` | out | `key_name` | string | when `ready` | The name to enroll the key under. |
| `set-signing` | out | `signing` | Signing | when `set` | The signing garm now holds. |

## Human PIN prompt

The orch CLI starts garm for three verbs. orchd never starts them. The verbs run on the human's terminal, so garm can ask for the PIN there.

Argv: `garm <verb> --signer <kind> --key-name <name>`. `<verb>` is `enroll`, `sign` or `forget`. `<kind>` is `tpm`, `pin` or `hello`. `<name>` is the key name.

Standard input and standard output carry orch's data. Standard error goes to the human's terminal, where garm shows the action and asks for the PIN.

| Verb | When orch runs it | Stdin | Stdout orch reads |
|---|---|---|---|
| `enroll` | After `set-signing` answers `ready`. | Empty. | The new key as JSON, parsed as Key. Trimmed. |
| `sign` | To approve a grant with the signer. | JSON object: `nonce` string, hex, and `action` Action. | The signature, hex. Trimmed. |
| `forget` | When the signer or its key name changes, for the old key. | Empty. | Not read. |

Exit codes:

- `0`: success. orch uses stdout.
- `3`: the human did not sign. orch raises an error that says so.
- Any other nonzero code: garm refused, and its reason is on the terminal. orch raises an error. garm cannot start: orch raises an error.
- A failed `forget` is logged as a warning, and the signer change goes on.

Component: `components.schemas.EnrolledKey` for the output of `enroll`. `sign` has no component.

## Refusals

| `code` | Meaning |
|---|---|
| `unknown` | No request has that id. |
| `duplicate` | A request or challenge with that id or nonce exists already. |
| `decided` | The request is no longer pending. A request is decided once. |
| `not-chosen` | Nothing is chosen, so nothing is approved. |
| `signature-required` | A signer is set, so only its signature approves. |
| `signing-off` | Signing is off, so there is no signer to challenge or sign. |
| `consent` | The signature is not the human's consent to this request. |
| `not-approved` | No unexpired approval passes for this request. |
| `signing-locked` | A signer is set, so changing how grants are approved needs an approval it signed first. |

A refusal reaches orch's caller as follows:

- A code outside this table, the set `components.schemas.GuardRefusalCode`, is an error, not a refusal.
- `approve` with `signature-required` becomes an error that tells the human to approve in their own terminal.
- `approve`, `challenge` and `approve-signed` with `not-chosen` become an error for that grant. With `signing-off` they become an error that tells the human to approve with orch's own grant. With any other code they become an error reading `grant <id> is not approved: <garm message>.`

## Examples

```
garm call
stdin:  {"op":"request","action":{"kind":"command.run","params":{"command":"git push"}},"by":null,"reuse":true}
stdout: {"ok":{"request":{"id":"<request id>","action":{"kind":"command.run","params":{"command":"git push"}},"by":null,"at":1765584000000},"new":true}}
```

```
garm enroll --signer tpm --key-name <key name>
stdin:  none
stdout: {"signer":"<signer name>","algorithm":"ecdsa-p256-sha256","public_key":"<public key, base64 SubjectPublicKeyInfo DER>","always_verified":true}
```

```
garm sign --signer pin --key-name <key name>
stdin:  {"nonce":"<nonce, hex>","action":{"kind":"command.run","params":{"command":"git push"}}}
stdout: <signature, hex>
```

```
garm forget --signer pin --key-name <key name>
stdin:  none
stdout: not read by orch
```

## Not yet specified

- Action, Request, Signing, Signer, the call envelope and the per-operation answers have no OpenAPI component. Decoders: `packages/orch/src/grants/garm/index.ts:18-41`. Go: `packages/orch-go/internal/grants/garm/index.go:62-148`.
- `spend` answers with `id`, which orch never reads. `packages/orch/src/grants/garm/index.ts:36`. `packages/orch-go/internal/grants/garm/index.go:129-131`.
- The sign input `{nonce, action}`, and the sign and forget outputs, have no component. `packages/orch/src/grants/garm/terminal.ts:22-28`. `packages/orch-go/internal/grants/garm/terminal/terminal.go:19-41`.
- Defect to fix: the Go binary name uses Go's platform and architecture names, which give `garm-linux-amd64` and `garm-windows-amd64.exe`. The shipped names are `garm-linux-x64` and `garm-win32-x64.exe`. Go: `packages/orch-go/internal/grants/garm/terminal/binary.go:9-18` and `packages/orch-go/internal/commands/signer.go:83`. TypeScript: `packages/orch/src/grants/garm/binary.ts:9-17`. Shipped names: `packages/orch/scripts/build-garm.ts:14-15`.
- Defect to fix: a `signer` state with no `key` is an error in TypeScript and is accepted in Go. Go also accepts any state other than `off` as a signer. Go: `packages/orch-go/internal/grants/garm/index.go:76-83,203-209`. TypeScript: `packages/orch/src/grants/garm/index.ts:20-23`.
- Defect to fix: after a successful `enroll` or `sign`, TypeScript shows garm's standard error on the terminal, and Go discards it. Go: `packages/orch-go/internal/grants/garm/terminal/terminal.go:19-27` and `packages/orch-go/internal/run/run.go:37`. TypeScript: `packages/orch/src/grants/garm/terminal.ts:24`.
- Unconfirmed: refusal handling for `request`, `admit`, `spend`, `deny` and `set-signing`. Start from `packages/orch/src/daemon/server/handlers/grant.ts`.
- Unconfirmed: the folder the garm binary is found under. TypeScript uses the package root, `packages/orch/src/grants/garm/binary.ts:17`. Go uses the root above the running executable, `packages/orch-go/internal/commands/signer.go:77-83`.
