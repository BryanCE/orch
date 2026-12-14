import { describe, expect, test } from "bun:test";
import { z } from "zod";
import type { RpcMethod } from "../src/protocol/methods.ts";
import { pathParamNames, queryParams, routeMatcher, type Route, type RouteTable } from "../src/protocol/routes.ts";
import { ROUTES } from "../src/protocol/route-table.ts";

function completeRouteTable(routes: Partial<Record<RpcMethod, Route>>): RouteTable {
  return { ...ROUTES, ...routes };
}

const route = (verb: Route["verb"], path: string): Route => ({ verb, path, tag: "agents", summary: "test route", description: "A route the matcher test reaches. It changes nothing." });

describe("HTTP route matching", () => {
  test("reads path parameter names", () => {
    expect(pathParamNames("/agents/{target}/messages")).toEqual(["target"]);
    expect(pathParamNames("/agents")).toEqual([]);
  });

  test("decodes path params", () => {
    const method: RpcMethod = "status";
    const matcher = routeMatcher(completeRouteTable({ [method]: route("get", "/probe/{target}") }));
    expect(matcher("get", "/probe/a%20b")).toEqual({ method, pathParams: { target: "a b" } });
  });

  test("matches a literal route before a parameter route", () => {
    const parameterMethod: RpcMethod = "status";
    const literalMethod: RpcMethod = "reap-candidates";
    const matcher = routeMatcher(completeRouteTable({
      [parameterMethod]: route("get", "/probe/{target}"),
      [literalMethod]: route("get", "/probe/orphans"),
    }));
    expect(matcher("get", "/probe/orphans")).toEqual({ method: literalMethod, pathParams: {} });
  });

  test("distinguishes a wrong verb, an unknown path and malformed escaping", () => {
    const method: RpcMethod = "status";
    const matcher = routeMatcher(completeRouteTable({ [method]: route("get", "/probe/{target}") }));
    expect(matcher("post", "/probe/x")).toBe("no-verb");
    expect(matcher("get", "/nothing")).toBe("no-path");
    expect(matcher("get", "/probe/%E0")).toBe("no-path");
  });

  test("rejects duplicate verb and path routes", () => {
    const matcherTable = completeRouteTable({
      status: route("get", "/probe"),
      "reap-candidates": route("get", "/probe"),
    });
    expect(() => routeMatcher(matcherTable)).toThrow("two routes are get /probe");
  });
});

describe("HTTP query params", () => {
  test("reads the query of params wrapped in optional or readonly", () => {
    const search = new URLSearchParams("n=3");
    expect(queryParams(z.object({ n: z.number() }).optional(), search)).toEqual({ n: 3 });
    expect(queryParams(z.object({ n: z.number() }).readonly(), search)).toEqual({ n: 3 });
  });

  test("converts scalar, repeated array and unknown query values", () => {
    expect(queryParams(
      z.object({ n: z.number().optional(), b: z.boolean(), tags: z.array(z.string()), s: z.string() }),
      new URLSearchParams("n=3&b=true&tags=a&tags=b&s=x&extra=1"),
    )).toEqual({ n: 3, b: true, tags: ["a", "b"], s: "x", extra: "1" });
  });
});
