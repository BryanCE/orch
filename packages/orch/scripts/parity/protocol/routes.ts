import { z } from "zod";
import { call, printCalls } from "../calls.ts";
import { isRpcMethod, RPC_PARAMS, type RpcMethod } from "../../../src/protocol/methods.ts";
import { pathParamNames, queryParams, routeMatcher, routeParams, ROUTE_TAGS, HTTP_VERBS, BODYLESS_VERBS } from "../../../src/protocol/routes.ts";
import { ROUTES } from "../../../src/protocol/route-table.ts";

interface Field { name: string; kind: string; array: boolean }
function unwrap(schema: z.core.$ZodType): z.core.$ZodType {
  let current = schema;
  while (current instanceof z.ZodOptional || current instanceof z.ZodDefault || current instanceof z.ZodNullable || current instanceof z.ZodReadonly) current = current.unwrap();
  return current;
}
function fieldsFor(method: RpcMethod): Field[] {
  const root = unwrap(RPC_PARAMS[method]);
  if (!(root instanceof z.ZodObject)) return [];
  const shape: unknown = root.shape;
  if (shape === null || typeof shape !== "object") return [];
  return Object.entries(shape).flatMap(([name, original]) => {
    if (!(original instanceof z.ZodType)) return [];
    const field = unwrap(original);
    const array = field instanceof z.ZodArray;
    const value = array ? unwrap(field.element) : field;
    return [{ name, kind: value instanceof z.ZodNumber ? "number" : value instanceof z.ZodBoolean ? "boolean" : "text", array }];
  });
}
function searchRecord(search: Record<string, string[]>): URLSearchParams {
  const params = new URLSearchParams();
  for (const [key, values] of Object.entries(search)) for (const value of values) params.append(key, value);
  return params;
}
const matchRoute = (table: typeof ROUTES, verb: "get" | "post", target: string) => routeMatcher(table)(verb, target);
const routeCalls = [
  ...["/agents", "/agents/abc%20def", "/agents/abc/", "/missing", "/%E0%A4%A"].map((path) => call("routeMatcher", matchRoute, ROUTES, "get", path)),
  call("routeMatcher", matchRoute, ROUTES, "post", "/agents"),
  call("pathParamNames", pathParamNames, "/agents/{target}/questions/{questionId}"),
  call("pathParamNames", pathParamNames, "/agents/literal"),
];
const methods = Object.keys(RPC_PARAMS).filter((method): method is RpcMethod => isRpcMethod(method));
const queryCalls = methods.flatMap((method) => {
  const fields = fieldsFor(method);
  if (fields.length === 0) return [];
  const search: Record<string, string[]> = { unknown: ["first", "second"] };
  for (const field of fields) search[field.name] = field.array ? ["3", "false", "text"] : [field.kind === "number" ? "3.5" : field.kind === "boolean" ? "true" : "value", "ignored"];
  return [
    call("queryParams", (_fields, methodName: RpcMethod, values) => queryParams(RPC_PARAMS[methodName], searchRecord(values)), fields, method, search),
    call("routeParams", (_declared, methodName: RpcMethod, values, body, pathParams, caller, callerPresent) => routeParams(methodName, { query: searchRecord(values), body, pathParams, caller: callerPresent ? caller : undefined }), fields, method, search, { overridden: "body", caller: "body" }, { target: "path", caller: "path" }, { kind: "worker", id: "caller" }, true),
    call("routeParams", (_declared, methodName: RpcMethod, values, body, pathParams, caller, callerPresent) => routeParams(methodName, { query: searchRecord(values), body, pathParams, caller: callerPresent ? caller : undefined }), fields, method, search, {}, {}, null, true),
  ];
});
printCalls([
  call("HTTP_VERBS", () => HTTP_VERBS),
  call("BODYLESS_VERBS", () => [...BODYLESS_VERBS].sort()),
  call("ROUTE_TAGS", () => ROUTE_TAGS),
  ...routeCalls,
  ...queryCalls,
]);
