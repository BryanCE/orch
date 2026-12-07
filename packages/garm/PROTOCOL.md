# garm's protocol

`garm call` reads one JSON call on stdin and prints one JSON answer on stdout, then exits 0. Any
program can be a client. A call garm takes prints `{"ok": <answer>}`; a call it refuses prints
`{"refused": {"code": "<code>", "message": "<why, for a person>"}}`. Exit 1 means garm could not
answer at all (unreadable history, bad JSON), and the client must treat the action as refused.

Version: 1. A change to any shape below is a new version.

## Shapes

- **Action**: `{"kind": "<string>", "params": {"<name>": "<value>", ...}}`. garm reads neither; the
  person's signature covers the action's canonical bytes: the JSON array `[kind, [[name, value],
  ...]]` with params sorted by name, compact, and its SHA-256 digest.
- **Request**: `{"id": "<id>", "action": Action, "by": "<who asked>" | null, "at": <ms>}`.
- **Signing**: `{"state": "off"}`, or `{"state": "signer", "signer": "tpm" | "pin" | "hello",
  "key_name": "<name>", "key": Key}`. `null` means nothing is chosen, and nothing is approved.
- **Key**: `{"signer": "<name>", "algorithm": "rsa-pkcs1-sha256" | "ecdsa-p256-sha256",
  "public_key": "<SubjectPublicKeyInfo DER, base64>", "always_verified": <bool>}`.
- Times are milliseconds since the epoch. Nonces and signatures are hex.

## Calls

| `op` | Fields | Answer |
|---|---|---|
| `state` | | `{"signing": Signing \| null}` |
| `pending` | | `{"requests": [Request, ...]}` |
| `request` | `action`, `by`, `reuse` | `{"request": Request, "new": <bool>}`. With `reuse`, a request already pending for exactly this action is the answer. |
| `admit` | `action` | `{"granted": <bool>}`: an unspent, unexpired approval of exactly this action exists. Spends nothing. |
| `spend` | `action`, `by` | `{"spent": <bool>, "id": "<id>"}`: uses that approval once. |
| `approve` | `id`, `ttl_ms` | `{"id", "expires"}`. Only with signing off: the person's answer is the approval. |
| `deny` | `id` | `{"id"}` |
| `challenge` | `id`, `ttl_ms` | `{"id", "nonce", "action", "expires", "signer": {"signer", "key_name"}}`: what the signer must sign. |
| `approve-signed` | `id`, `nonce`, `signature`, `ttl_ms` | `{"id", "expires"}` once garm checks the signature against the set key. |
| `set-signing` | `to` (`off` \| `tpm` \| `pin` \| `hello`), `key_name`, `key` | `{"state": "needs-approval", "id"}`: a signer is set, so the person approves request `id` with it first. `{"state": "ready", "key_name"}`: enroll a key under that name and call again with `key`. `{"state": "set", "signing": Signing}`. |

Approving is never only a call: with a signer set, an approval carries the person's signature over
`"garm consent\0" ‖ nonce ‖ digest`, made with their key. `garm sign --signer <kind> --key-name
<name>` reads `{"nonce", "action"}` on stdin, shows the action, asks for the PIN on the terminal and
prints the signature. `garm enroll` and `garm forget` take the same flags and make or delete the key.

## Refusals

| `code` | Meaning |
|---|---|
| `unknown` | No request has that id. |
| `duplicate` | A request or challenge with that id or nonce exists already. |
| `decided` | The request is no longer pending: a request is decided once. |
| `not-chosen` | Nothing is chosen, so nothing is approved. |
| `signature-required` | A signer is set, so only its signature approves. |
| `signing-off` | Signing is off: there is no signer to challenge or sign. |
| `consent` | The signature is not the person's consent to this request: replayed, expired, for another action, from another key, or unverified. |
| `not-approved` | No unexpired approval passes for this request. |
| `signing-locked` | A signer is set: changing how grants are approved spends an approval it signed first. |

## The command line, for tools that do not speak JSON

`garm gate <kind> [name=value ...] [--by <who>]` is `spend`, then `request` with `reuse`: exit 0
prints `allowed <id>` (approved and spent), exit 2 prints `asked <id>` (waiting on the person),
exit 1 is an error. Exit 3 from `sign` means the person did not sign.
