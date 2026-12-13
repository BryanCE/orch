import { describe, expect, test } from "bun:test";
import { z } from "zod";
import { isRpcMethod, RPC_PARAMS } from "../src/protocol/methods.ts";
import { BODYLESS_VERBS, paramsObject, pathParamNames, routeMatcher, ROUTE_TAGS } from "../src/protocol/routes.ts";
import { ROUTES } from "../src/protocol/route-table.ts";

const IDENTITY_FIELDS = new Set(["caller", "actor", "actorSpace", "actorIsOperator"]);

function objectField(schema: z.ZodObject, name: string): z.core.$ZodType | undefined {
  const shape: unknown = schema.shape;
  if (shape === null || typeof shape !== "object" || !Object.hasOwn(shape, name)) return undefined;
  const field: unknown = Reflect.get(shape, name);
  return field instanceof z.ZodType ? field : undefined;
}

function unwrapOptional(schema: z.core.$ZodType): z.core.$ZodType {
  return schema instanceof z.ZodOptional ? schema.unwrap() : schema;
}

function unwrapOptionalAndDefault(schema: z.core.$ZodType): z.core.$ZodType {
  let current = schema;
  while (current instanceof z.ZodOptional || current instanceof z.ZodDefault) current = current.unwrap();
  return current;
}

function isQueryScalar(schema: z.core.$ZodType): boolean {
  return schema instanceof z.ZodString || schema instanceof z.ZodNumber || schema instanceof z.ZodBoolean ||
    schema instanceof z.ZodEnum || schema instanceof z.ZodLiteral;
}

describe("REST route table", () => {
  test("has no duplicate verb and path pairs", () => {
    expect(() => routeMatcher(ROUTES)).not.toThrow();
  });

  test("path parameters are string fields in the method params", () => {
    const failures: string[] = [];
    for (const [method, route] of Object.entries(ROUTES)) {
      if (!isRpcMethod(method)) {
        failures.push(`${method}: invalid method`);
        continue;
      }
      const params = paramsObject(RPC_PARAMS[method]);
      if (params === undefined) {
        for (const name of pathParamNames(route.path)) failures.push(`${method}: {${name}}`);
        continue;
      }
      for (const name of pathParamNames(route.path)) {
        const field = objectField(params, name);
        if (field === undefined || !(unwrapOptional(field) instanceof z.ZodString)) failures.push(`${method}: {${name}}`);
      }
    }
    expect(failures).toEqual([]);
  });

  test("bodyless params are query-compatible scalars or scalar arrays", () => {
    const failures: string[] = [];
    for (const [method, route] of Object.entries(ROUTES)) {
      if (!BODYLESS_VERBS.has(route.verb)) continue;
      if (!isRpcMethod(method)) {
        failures.push(`${method}: invalid method`);
        continue;
      }
      const params = paramsObject(RPC_PARAMS[method]);
      if (params === undefined) continue;
      const pathParams = new Set(pathParamNames(route.path));
      const shape: unknown = params.shape;
      if (shape === null || typeof shape !== "object") continue;
      for (const name of Object.keys(shape)) {
        if (pathParams.has(name) || IDENTITY_FIELDS.has(name)) continue;
        const field = objectField(params, name);
        if (field === undefined) {
          failures.push(`${method}: ${name}`);
          continue;
        }
        const unwrapped = unwrapOptionalAndDefault(field);
        const valid = isQueryScalar(unwrapped) ||
          (unwrapped instanceof z.ZodArray && isQueryScalar(unwrapOptionalAndDefault(unwrapped.element)));
        if (!valid) failures.push(`${method}: ${name}`);
      }
    }
    expect(failures).toEqual([]);
  });

  test("every route tag is declared and every declared tag is used", () => {
    const routeTags = new Set(Object.values(ROUTES).map((route) => route.tag));
    const unknownTags = [...routeTags].filter((tag) => !Object.hasOwn(ROUTE_TAGS, tag));
    const usedTags = new Set<string>(routeTags);
    const unusedTags = Object.keys(ROUTE_TAGS).filter((tag) => !usedTags.has(tag));
    expect({ unknownTags, unusedTags }).toEqual({ unknownTags: [], unusedTags: [] });
  });

  test("summaries are one line and end with a period", () => {
    const failures = Object.entries(ROUTES)
      .filter(([, route]) => !route.summary.endsWith(".") || /[\r\n]/.test(route.summary))
      .map(([method]) => method);
    expect(failures).toEqual([]);
  });

  test("looks up representative routes", () => {
    const match = routeMatcher(ROUTES);
    expect(match("get", "/agents")).toEqual({ method: "status", pathParams: {} });
    expect(match("get", "/agents/a1")).toEqual({ method: "agent-status", pathParams: { target: "a1" } });
    expect(match("get", "/agents/orphans")).toEqual({ method: "orphans", pathParams: {} });
    expect(match("post", "/agents/a1/messages")).toEqual({ method: "message", pathParams: { target: "a1" } });
    expect(match("delete", "/tasks/t1")).toEqual({ method: "queue-reap", pathParams: { target: "t1" } });
    expect(match("put", "/agents/a1/name")).toEqual({ method: "rename", pathParams: { target: "a1" } });
    expect(match("post", "/agents/a1")).toBe("no-verb");
  });
});
