Goal: the orch package typechecks. Run `bunx tsc --noEmit -p packages/orch` once at the end and fix only the errors in the files your task names. Rule 13 binds: no `as` casts, no `any`, no `as unknown as`. A wrong shape gets a type guard; a wrong signature gets fixed. You work in the shared checkout: touch only the files your task names.

## F1 zod's core type where classic is asked for
Errors: packages/orch/src/protocol/routes.ts L142 and L168, packages/orch/scripts/protocol/export.ts L58, packages/orch/test/route-table.test.ts L17, L22, L78: `$ZodType` is not assignable to `ZodType`. Fix: the functions take `z.core.$ZodType` (what a shape's field, `.unwrap()` and `RPC_PARAMS[method]` give), and narrow with `instanceof` on the classic classes (`z.ZodObject`, `z.ZodOptional`, ...) where they need classic members.
Error: packages/orch/test/routes.test.ts L15: a `Partial<Record<RpcMethod, Route>>` is passed where `RouteTable` is asked for. Build the full table without a cast: `Object.fromEntries` over `Object.keys(RPC_PARAMS).filter(isRpcMethod)` gives no type, so instead write `function fullTable(routes: Partial<Record<RpcMethod, Route>>): RouteTable` that maps every method of a typed list to `routes[method] ?? unusedRoute(method)` with a mapped-type loop the compiler can check (for example by reducing over a `readonly RpcMethod[]` into a `Record<RpcMethod, Route>` built key by key from `ROUTES` as the template: `{ ...ROUTES, ...routes }` is a `RouteTable` already).
Verify: src/protocol/routes.ts scripts/protocol/export.ts test/route-table.test.ts test/routes.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## F2 JSON values are checked where they are made
`JSON_VALUE` (packages/orch/src/protocol/shapes/json.ts) is now the type of tool input, task results, run results and read payloads. Add to that file:
```ts
export type JsonValue = z.infer<typeof JSON_VALUE>;

/** Whether a value is JSON: what JSON_VALUE admits. */
export function isJsonValue(value: unknown): value is JsonValue {
  return JSON_VALUE.safeParse(value).success;
}
```
Then fix each error with it (check with `isJsonValue`, or type the value as `JsonValue` where it is built; a value that is not JSON is refused or left out, never cast):
- packages/orch/extensions/claude/tool-gate.ts L30: `ToolCallInput` → JSONType.
- packages/orch/src/agent/tools.ts L313: `JsonRecord` → JSONType.
- packages/orch/src/agent/read.ts L194: `ResultLookup`'s payload is `unknown`; type its payload as `JsonValue` where ResultLookup is declared and fix what that changes in read.ts.
- packages/orch/src/queue.ts L46: a stored value parsed as `unknown`.
- packages/orch/test/claude-tool-gate.test.ts L20: the fixture's input.
- packages/orch/src/daemon/server/handlers/table.ts L267: `requested` defaults to `{}`, which `{ model: string }` no longer admits: keep it `undefined` when the call sent none, and let the code that stores it take `undefined` (read packages/orch/src/daemon/server/control-outcomes.ts).
Verify: every file you edited.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
