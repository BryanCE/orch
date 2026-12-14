import { describe, expect, test } from "bun:test";
import { RPC_PARAMS } from "../src/protocol/methods.ts";
import { CALLER_HEADER } from "../src/protocol/http.ts";
import { restRequest, restRequestFor } from "../src/protocol/rest-request.ts";
import { queryParams, routeMatcher } from "../src/protocol/routes.ts";
import { ROUTES } from "../src/protocol/route-table.ts";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { CALLER, type CallerCredential } from "../src/protocol/shapes/caller.ts";
import { z } from "zod";
import type { ParamsOf, RpcMethod } from "../src/protocol/methods.ts";

const matchRoute = routeMatcher(ROUTES);

function rebuild(method: RpcMethod, request: ReturnType<typeof restRequestFor>): Record<string, unknown> {
  const [path, search = ""] = request.target.split("?");
  const match = matchRoute(request.verb, path ?? "");
  if (typeof match === "string") throw new Error(`route did not match: ${match}`);
  const body = z.record(z.string(), z.unknown()).parse(JSON.parse(request.body ?? "{}"));
  const callerHeader = request.headers[CALLER_HEADER];
  const caller = callerHeader === undefined ? undefined : CALLER.parse(JSON.parse(callerHeader));
  return {
    ...queryParams(RPC_PARAMS[method], new URLSearchParams(search)),
    ...body,
    ...match.pathParams,
    ...(caller === undefined ? {} : { caller }),
  };
}

describe("REST request builder", () => {
  test("fills and encodes a path param while preserving its decoded value", () => {
    const params = { target: "a b/c", text: "go" };
    const request = restRequest("message", params);
    expect(request.target).toBe("/agents/a%20b%2Fc/messages");
    expect(rebuild("message", request)).toEqual(params);
  });

  test("encodes bodyless params in the query", () => {
    const params = { history: true };
    const request = restRequest("queue-list", params);
    expect(request.target).toBe("/tasks?history=true");
    expect(request.body).toBeUndefined();
    expect(rebuild("queue-list", request)).toEqual(params);
  });

  test("round trips a path and typed query params", () => {
    const params: ParamsOf<"agent-wait"> = { caller: { launch: mintAgentId(), session: null, pid: process.pid }, target: "agent-a", until: { kind: "state", status: "done" }, timeoutMs: 2500 };
    const request = restRequest("agent-wait", params);
    expect(rebuild("agent-wait", request)).toEqual(params);
  });

  test("builds a bodyless request for a method with no params", () => {
    const request = restRequest("daemon-status", undefined);
    expect(request.target).toBe("/daemon/status");
    expect(request.body).toBeUndefined();
    expect(rebuild("daemon-status", request)).toEqual({});
  });

  test("moves caller credentials into the caller header", () => {
    const caller: CallerCredential = { launch: mintAgentId(), session: null, pid: process.pid };
    const params = { caller };
    const request = restRequest("questions", params);
    expect(request.headers[CALLER_HEADER]).toBe(JSON.stringify(caller));
    expect(rebuild("questions", request)).toEqual(params);
  });

  test("reports a missing path param", () => {
    expect(() => restRequestFor("message", { text: "x" })).toThrow("message needs target");
  });
});
