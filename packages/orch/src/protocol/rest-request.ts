// The HTTP request that calls one method over REST: the inverse of the router in
// src/daemon/server/http-envelope.ts. A TypeScript client builds its calls here; another
// language generates the same from protocol/openapi.json.
import type { ParamsOf, RpcMethod } from "./methods.ts";
import { ROUTES } from "./route-table.ts";
import { BODYLESS_VERBS, type HttpVerb } from "./routes.ts";
import { CALLER_HEADER, CONTENT_TYPES } from "./http.ts";
import { isRecord } from "../json.ts";

export interface RestRequest {
  readonly verb: HttpVerb;
  /** The path with its params filled in, and the query for a bodyless verb. */
  readonly target: string;
  readonly headers: Readonly<Record<string, string>>;
  /** The JSON body, or undefined for a bodyless verb. */
  readonly body: string | undefined;
}

export function restRequest<M extends RpcMethod>(method: M, params: ParamsOf<M>): RestRequest {
  return restRequestFor(method, params);
}

function queryValueText(value: unknown): string {
  if (value === null) return "null";
  if (typeof value === "undefined") return "undefined";
  if (typeof value === "object") {
    return Array.isArray(value) ? value.map(queryValueText).join(",") : "[object Object]";
  }
  if (typeof value === "function") return "[object Function]";
  if (typeof value === "string") return value;
  if (typeof value === "number" || typeof value === "bigint" || typeof value === "symbol") return value.toString();
  if (typeof value === "boolean") return value ? "true" : "false";
  return "";
}

export function restRequestFor(method: RpcMethod, params: unknown): RestRequest {
  const route = ROUTES[method];
  let rest: Record<string, unknown>;
  if (params === undefined) rest = {};
  else if (isRecord(params)) rest = { ...params };
  else throw new Error(`${method} params must be an object`);
  const headers: Record<string, string> = {};
  const path = route.path.replace(/\{([^{}]+)\}/g, (_placeholder, name: string) => {
    const value = rest[name];
    if (value === undefined) throw new Error(`${method} needs ${name}`);
    delete rest[name];
    return encodeURIComponent(queryValueText(value));
  });

  if (rest.caller !== undefined) {
    const caller = JSON.stringify(rest.caller);
    if (caller !== undefined) headers[CALLER_HEADER] = caller;
    delete rest.caller;
  }

  if (BODYLESS_VERBS.has(route.verb)) {
    const query = new URLSearchParams();
    for (const [key, value] of Object.entries(rest)) {
      if (value === undefined) continue;
      if (Array.isArray(value)) {
        for (const item of value) query.append(key, queryValueText(item));
      } else {
        query.append(key, queryValueText(value));
      }
    }
    const search = query.toString();
    return { verb: route.verb, target: search === "" ? path : `${path}?${search}`, headers, body: undefined };
  }

  headers["content-type"] = CONTENT_TYPES.json;
  return { verb: route.verb, target: path, headers, body: JSON.stringify(rest) };
}
