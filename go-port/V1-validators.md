# go-port: request validation parity

`packages/orch-go/internal/schema` rejects what the TypeScript side's zod schemas reject, with zod's error text. Its API: `schema.Load(document []byte) (*Document, error)`, `(*Document).Params(method string, raw []byte) ([]byte, error)` and `(*Document).Result(...)` the same, where raw is the JSON of the params, or nil when the request carries none. A failure is a `*schema.Error` whose `Error()` is the text of zod's `error.message`. On success the bytes are the params as zod's parse outputs them. The rules at the top of go-port/W4.md apply.

Each section ends with these two lines:
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## V1 The parity corpus
Write `packages/orch/scripts/parity/protocol/validate.ts` and `packages/orch-go/internal/schema/parity_test.go`.

The script builds a corpus and records, for each case, `parseRequest(JSON.stringify({ id: 1, method, params }))` from `packages/orch/src/protocol/codec.ts` as a call named `parseRequest` with args `[method, params]`, using `call` and `printCalls` from `scripts/parity/calls.ts`. A case whose params are `undefined` builds its line as `JSON.stringify({ id: 1, method })` and records args `[method]`. The corpus has no randomness:
- For every method in `RPC_PARAMS` of `packages/orch/src/protocol/methods.ts`, in its key order: one valid params value, built by walking the JSON Schema that `z.toJSONSchema(RPC_PARAMS[method], { target: "draft-2020-12", io: "input", unrepresentable: "any" })` gives. A string is `"x"`, or the first `enum` value, or the `const`; a number is its lower bound plus one, or 1; a boolean is true; an array holds one item, or its `prefixItems`; an object holds its `required` properties only; a `oneOf` or `anyOf` takes its first option; a `$ref` is followed through `$defs`.
- Then, from that valid value, one case per mutation, for each property of the top-level object and each property one level down: the property removed; the property set to each of `null`, `7`, `"x"`, `true`, `[]` and `{}` that its schema does not accept as is; an extra key `zz_unknown` added beside it.
- For a string property: `""` and `"   "`. For a number property: `0`, `-1`, `1.5` and `9007199254740992`. For a property that is a `const` or an `enum`: `"zz_wrong"`.
- For every method: params `undefined`, `null`, `"x"` and `[]`.
The script obeys the typecheck rules: no `as`, no `any`; narrow JSON with type guards.

The Go test reads `../../../orch/protocol/openapi.json` with `os.ReadFile`, loads it with `schema.Load`, and skips with `t.Skip("the protocol document has no x-orch-methods yet")` when `Params` on the first recorded method reports no such method. For each recorded call: when the TypeScript result has `kind` equal to `"error"` and `error.code` equal to `"INVALID_PARAMS"`, `Params` must fail and its error text must equal `error.message` exactly; when the result has no `kind`, `Params` must succeed and its output, decoded, must equal the recorded result's `params` by `parity.Same`. Any other result fails the test with the call's method and args. Collect every mismatch with `t.Errorf`, naming the method and the args as JSON, and never stop at the first.
Verify: from packages/orch, the typecheck command in the W4 header prints nothing for the script; from packages/orch-go, `gofmt -l internal/schema` prints nothing and `go vet ./internal/schema/` is clean. A shell command that a hook rewrites into `orch lock -- '<command>'` is the same command behind a lock: issue the rewritten form.

## Open: zod schemas outside the protocol and the settings
Some modules validate what a tool printed with a zod schema of their own and put zod's wording in the error: the worktrunk reply in `worktrees/worktrunk.ts`, `backends/shared-cli.ts`, the herdr replies, the packument in `daemon/server/update.ts`. Their Go ports return an error with other text today and leave those cases out of parity. Each of these schemas is exported as JSON Schema beside the settings schemas, embedded by the generator, and checked with `internal/schema`, so the error text matches. Undecided: the file that carries them and the list of schemas.
