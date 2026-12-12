import { describe, expect, test } from "bun:test";
import { z } from "zod";
import { isRpcMethod, RPC_PARAMS, type RpcMethod } from "../src/protocol/methods.ts";
import { pathParamNames, queryParams, routeMatcher, type Route, type RouteTable } from "../src/protocol/routes.ts";

function completeRouteTable(routes: Partial<RouteTable>): RouteTable {
  const completed: Partial<Record<RpcMethod, Route>> = { ...routes };
  for (const method of Object.keys(RPC_PARAMS)) {
    if (!isRpcMethod(method)) throw new Error(`not a method: ${method}`);
    completed[method] ??= { verb: "post", path: `/unused/${method}`, tag: "daemon", summary: "x" };
  }
  if (!Object.keys(RPC_PARAMS).every((method) => isRpcMethod(method) && completed[method] !== undefined)) {
    throw new Error("route table is incomplete");
  }
  return completed;
}

const route = (verb: Route["verb"], path: string): Route => ({ verb, path, tag: "agents", summary: "test route" });

describe("HTTP route matching", () => {
  test("reads path parameter names", () => {
    expect(pathParamNames("/agents/{target}/steer")).toEqual(["target"]);
    expect(pathParamNames("/agents")).toEqual([]);
  });

  test("decodes path params", () => {
    const method: RpcMethod = "status";
    const matcher = routeMatcher(completeRouteTable({ [method]: route("get", "/agents/{target}") }));
    expect(matcher("get", "/agents/a%20b")).toEqual({ method, pathParams: { target: "a b" } });
  });

  test("matches a literal route before a parameter route", () => {
    const parameterMethod: RpcMethod = "status";
    const literalMethod: RpcMethod = "reap-candidates";
    const matcher = routeMatcher(completeRouteTable({
      [parameterMethod]: route("get", "/agents/{target}"),
      [literalMethod]: route("get", "/agents/orphans"),
    }));
    expect(matcher("get", "/agents/orphans")).toEqual({ method: literalMethod, pathParams: {} });
  });

  test("distinguishes a wrong verb, an unknown path and malformed escaping", () => {
    const method: RpcMethod = "status";
    const matcher = routeMatcher(completeRouteTable({ [method]: route("get", "/agents/{target}") }));
    expect(matcher("post", "/agents/x")).toBe("no-verb");
    expect(matcher("get", "/nothing")).toBe("no-path");
    expect(matcher("get", "/agents/%E0")).toBe("no-path");
  });

  test("rejects duplicate verb and path routes", () => {
    const matcherTable = completeRouteTable({
      status: route("get", "/agents"),
      "reap-candidates": route("get", "/agents"),
    });
    expect(() => routeMatcher(matcherTable)).toThrow("two routes are get /agents");
  });
});

describe("HTTP query params", () => {
  test("converts scalar, repeated array and unknown query values", () => {
    expect(queryParams(
      z.object({ n: z.number().optional(), b: z.boolean(), tags: z.array(z.string()), s: z.string() }),
      new URLSearchParams("n=3&b=true&tags=a&tags=b&s=x&extra=1"),
    )).toEqual({ n: 3, b: true, tags: ["a", "b"], s: "x", extra: "1" });
  });
});
