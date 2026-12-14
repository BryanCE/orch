# S4: garm protocol

## Format

- **Process selection/environment:** orch runs the configured `ORCH_GARM_BINARY`, or its shipped platform binary, with `GARM_DIR=<orchDir>/garm` (`packages/orch/src/grants/garm/binary.ts:14-17,21-27`; Go equivalent `packages/orch-go/internal/grants/garm/binary.go:13-25`).
- **JSON call framing:** one compact JSON object is written to stdin; stdout is one JSON answer. `garm call` exits 0 for either an `ok` answer or a structured refusal; exit 1 means it could not answer. Orch starts argv `call`, writes `JSON.stringify(body)`, parses stdout JSON, then parses `ok` against the operation's result schema (`packages/orch/src/grants/garm/index.ts:43-52`; specification `packages/garm/PROTOCOL.md:3-8`). Go does the same with `json.Marshal`, argv `call`, and unmarshalling (`packages/orch-go/internal/grants/garm/index.go:152-185`).
- **Call envelope:** request is an object with required string `op` plus that operation's fields; answer is exactly one of `{"ok": <operation answer>}` or `{"refused":{"code":string,"message":string}}`. Refusal codes are `unknown`, `duplicate`, `decided`, `not-chosen`, `signature-required`, `signing-off`, `consent`, `not-approved`, `signing-locked` (`packages/garm/PROTOCOL.md:3-6,42-54`; TypeScript envelope validation `packages/orch/src/grants/garm/index.ts:24-27`). A refusal becomes `GuardRefusal`; malformed output or nonzero exit is an error (`packages/orch/src/grants/garm/index.ts:48-52`).
- **Shared values:** Action `{kind:string, params:Record<string,string>}`; Request `{id:string, action:Action, by:string|null, at:number}`; Signing is `{state:"off"}` or `{state:"signer", signer:"tpm"|"pin"|"hello", key_name:string, key:Key}`; Key is `{signer:string, algorithm:"rsa-pkcs1-sha256"|"ecdsa-p256-sha256", public_key:string (SPKI DER base64), always_verified:boolean}`. Times are epoch milliseconds; nonce and signature are hex (`packages/garm/PROTOCOL.md:12-20`; TS decoders `packages/orch/src/grants/garm/index.ts:18-23`, key decoder `packages/orch/src/protocol/shapes/grants.ts:13-18`).
- **Operation fields and answers** (`packages/garm/PROTOCOL.md:22-35`; orch constructs these requests in `packages/orch/src/grants/garm/index.ts:63-101,111-114`):

| `op` | Request fields after `op` | `ok` value |
|---|---|---|
| `state` | none | `{signing: Signing|null}` |
| `pending` | none | `{requests: Request[]}` |
| `request` | `action:Action`, `by:string|null`, `reuse:boolean` | `{request:Request,new:boolean}` |
| `admit` | `action:Action` | `{granted:boolean}` |
| `spend` | `action:Action`, `by:string|null` | `{spent:boolean,id:string}` (orch currently validates `spent`) |
| `approve` | `id:string`, `ttl_ms:number` | `{id:string,expires:number}` |
| `deny` | `id:string` | `{id:string}` |
| `challenge` | `id:string`, `ttl_ms:number` | `{id:string,nonce:string,action:Action,expires:number,signer:{signer:string,key_name:string}}` |
| `approve-signed` | `id:string`, `nonce:string`, `signature:string`, `ttl_ms:number` | `{id:string,expires:number}` |
| `set-signing` | `to:"off"|"tpm"|"pin"|"hello"`, `key_name:string`, `key:Key|null` | `{state:"needs-approval",id:string}` or `{state:"ready",key_name:string}` or `{state:"set",signing:Signing}` |

  Fields not listed for an operation are omitted. In `request`, `by` is explicitly nullable (not optional); in `set-signing`, `key` is sent as null when absent. Protocol descriptions of the operation semantics are in `packages/garm/PROTOCOL.md:26-35`; actual TS request construction and validators are in `packages/orch/src/grants/garm/index.ts:29-40,63-101`.
- **Human-terminal signer argv/data:** orch runs `garm <verb> --signer <kind> --key-name <name>` for `enroll`, `sign`, or `forget`; stdin is the supplied text, stdout is trimmed and returned, and stderr is inherited for the human (`packages/orch/src/grants/garm/terminal.ts:19-28`). For `sign`, stdin is JSON `{"nonce":string,"action":Action}` and stdout is the signature; garm displays the action and asks for the PIN on the terminal. `enroll` and `forget` use the same flags and create/delete the key (`packages/garm/PROTOCOL.md:37-40`). Exit 3 from sign means cancelled (`packages/garm/PROTOCOL.md:58-60`; orch handling `packages/orch/src/grants/garm/terminal.ts:10,24-27`).

## Example

A real request body formed by orch's `request` path is `{"op":"request","action":{"kind":"command.run","params":{"command":"git push"}},"by":null,"reuse":true}`. The exact wire construction is the `ask({op:"request", action, by, reuse}, ASKED)` call at `packages/orch/src/grants/garm/index.ts:63-66`; its answer is `{"ok":{"request":{"id":"<id>","action":{"kind":"command.run","params":{"command":"git push"}},"by":null,"at":<epoch-ms>},"new":true}}`, using the Request and request-answer shapes in `packages/garm/PROTOCOL.md:15,28`. Values shown in angle brackets are placeholders, not literal JSON values.

## Writers and readers

| `file:line` | Language | Direction | Wire data |
|---|---|---|---|
| `packages/orch/src/grants/garm/index.ts:45-52,63-101` | TypeScript | writes and reads | All `call` operation requests; JSON stdin and envelope/result stdout. Operation calls: `63-64` request, `68-71` state, `73` pending, `75` admit, `76` spend, `77` approve, `79` deny, `82` challenge, `85` approve-signed, `88` set-signing. |
| `packages/orch/src/grants/garm/terminal.ts:22-28` | TypeScript | writes and reads | CLI `enroll`/`sign`/`forget` argv and stdin; reads stdout text/signature. |
| `packages/orch-go/internal/grants/garm/index.go:153-185` | Go | writes and reads | All `call` operation JSON and envelope/result; operation call sites: `221-223,235,245,256,271,283,291,307,324,340`. |
| `packages/orch-go/internal/grants/garm/terminal.go:16-42` | Go | writes and reads | CLI verb argv and stdin; reads stdout text/signature. |

## Existing schemas

- Garm's protocol document specifies its complete wire shapes and operations (`packages/garm/PROTOCOL.md:10-40`); it has no OpenAPI component because it is garm's subprocess protocol, not orch's HTTP API.
- Orch's internal Zod decoders cover Action, Request, Signing, outer answer and operation answers (`packages/orch/src/grants/garm/index.ts:18-41`). These local schemas have no OpenAPI component.
- The enrolled-key Zod schema is `ENROLLED_KEY` (`packages/orch/src/protocol/shapes/grants.ts:13-18`), represented by OpenAPI component `EnrolledKey` (`packages/orch/protocol/openapi.json:18591-18616`). It describes the key fields shared with garm.
- `GUARD_REFUSAL_CODE` (`packages/orch/src/protocol/enums.ts:60`) is OpenAPI component `GuardRefusalCode` (`packages/orch/protocol/openapi.json:22729`); it validates refusal codes at the orch boundary.

## TypeScript/Go differences

- No difference found in operation names, JSON request fields, or argv for `call` and terminal verbs: TS construction/argv `packages/orch/src/grants/garm/index.ts:63-101`, `packages/orch/src/grants/garm/terminal.ts:22-24`; Go construction/argv `packages/orch-go/internal/grants/garm/index.go:221-340`, `packages/orch-go/internal/grants/garm/terminal.go:16-26`.
- Go's `wireAnswer` uses `json.RawMessage` and rejects an answer with neither populated arm (`packages/orch-go/internal/grants/garm/index.go:103-108,176-185`); TypeScript validates a union of `{ok:unknown}` and `{refused:...}` (`packages/orch/src/grants/garm/index.ts:24-27,50-52`).
- TypeScript's `SPEND` schema only requires `spent` (`packages/orch/src/grants/garm/index.ts:35-36`), whereas the documented answer includes `id` and Go's `spendReply` only decodes `spent` (`packages/garm/PROTOCOL.md:30`; `packages/orch-go/internal/grants/garm/index.go:81-83`). Neither orch implementation uses the response `id`.
