// A route is how one RPC method is reached over HTTP: a verb and a resource path. The table of
// every method's route is ROUTES in route-table.ts; the router and the OpenAPI export both read it.
import { z } from "zod";
import { isRpcMethod, RPC_PARAMS, type RpcMethod } from "./methods.ts";

export const HTTP_VERBS = ["get", "post", "put", "patch", "delete"] as const;
export type HttpVerb = (typeof HTTP_VERBS)[number];

/** Verbs whose call carries no body: its params come from the path and the query. */
export const BODYLESS_VERBS: ReadonlySet<HttpVerb> = new Set(["get", "delete"]);

/** The groups the API's operations are listed under, each with the line that describes it. */
export const ROUTE_TAGS = {
  agents: "Spawn, drive, read and close agents.",
  screens: "Attach to an agent's terminal, send it input, and lay out its tab.",
  messages: "Mail between agents and orchestrators, and notifications to the human.",
  questions: "Questions agents ask, and their answers.",
  queue: "The durable task queue idle agents take work from.",
  councils: "Multi-model councils that score a subject round by round.",
  spaces: "Spaces: the groups agents and orchestrators work in.",
  grants: "Grants a human signs to let a gated command run, and command locks.",
  hosts: "Linked hosts orchd runs agents on, and paired orchestrators.",
  reviews: "Worktree reviews and runs.",
  settings: "Reading and writing settings.",
  setup: "Installing and checking orch, its harnesses and plexers.",
  daemon: "orchd itself: its status, reloads, updates and event streams.",
  peers: "Calls one orchd makes to another over a host link.",
  harness: "Calls a harness bridge makes to report what its agent does.",
} as const;
export type RouteTag = keyof typeof ROUTE_TAGS;

export interface Route {
  readonly verb: HttpVerb;
  /** The path, with `{name}` for each param it carries: `/agents/{target}/messages`. */
  readonly path: string;
  readonly tag: RouteTag;
  /** One line: what the call does. */
  readonly summary: string;
  /** Two sentences at most. The first says what the call does and changes; the second says what the caller must supply or what must hold first, when there is something to say. */
  readonly description: string;
  /** True for a call only orchd or a harness bridge makes. */
  readonly internal?: true;
}

/** Every method's route. A method without one fails the typecheck. */
export type RouteTable = Readonly<Record<RpcMethod, Route>>;

export interface RouteMatch {
  readonly method: RpcMethod;
  readonly pathParams: Readonly<Record<string, string>>;
}

/** What a request's verb and path reach: a route, a path no route has, or a path whose routes take other verbs. */
export type RouteLookup = RouteMatch | "no-path" | "no-verb";

const PARAM_SEGMENT = /^\{([A-Za-z][A-Za-z0-9]*)\}$/;

/** The names of a path's `{param}` segments, in order. */
export function pathParamNames(path: string): string[] {
  return path.split("/").flatMap((segment) => {
    const match = PARAM_SEGMENT.exec(segment);
    return match === null ? [] : [match[1]!];
  });
}

interface CompiledRoute {
  readonly method: RpcMethod;
  readonly route: Route;
  readonly segments: readonly string[];
}

function isParamSegment(segment: string): boolean {
  return PARAM_SEGMENT.test(segment);
}

function compareRoutes(left: CompiledRoute, right: CompiledRoute): number {
  const shared = Math.min(left.segments.length, right.segments.length);
  for (let index = 0; index < shared; index += 1) {
    const leftSegment = left.segments[index]!;
    const rightSegment = right.segments[index]!;
    const leftParam = isParamSegment(leftSegment);
    const rightParam = isParamSegment(rightSegment);
    if (leftParam !== rightParam) return leftParam ? 1 : -1;
    if (!leftParam && leftSegment !== rightSegment) return leftSegment.localeCompare(rightSegment);
  }
  return left.segments.length - right.segments.length;
}

/** Build a matcher for a complete route table. */
export function routeMatcher(table: RouteTable): (verb: HttpVerb, path: string) => RouteLookup {
  const seen = new Set<string>();
  const compiled: CompiledRoute[] = [];
  for (const [method, route] of Object.entries(table)) {
    if (!isRpcMethod(method)) throw new Error(`not a method: ${method}`);
    const key = `${route.verb} ${route.path}`;
    if (seen.has(key)) throw new Error(`two routes are ${route.verb} ${route.path}`);
    seen.add(key);
    compiled.push({ method, route, segments: route.path.split("/") });
  }
  compiled.sort(compareRoutes);

  return (verb, path) => {
    const normalizedPath = path !== "/" && path.endsWith("/") ? path.slice(0, -1) : path;
    let segments: string[];
    try {
      segments = normalizedPath.split("/").map((segment) => decodeURIComponent(segment));
    } catch {
      return "no-path";
    }
    let pathMatched = false;
    for (const candidate of compiled) {
      if (candidate.segments.length !== segments.length) continue;
      const pathParams: Record<string, string> = {};
      let matches = true;
      for (let index = 0; index < segments.length; index += 1) {
        const routeSegment = candidate.segments[index]!;
        const value = segments[index]!;
        const param = PARAM_SEGMENT.exec(routeSegment);
        if (param !== null) {
          pathParams[param[1]!] = value;
        } else if (routeSegment !== value) {
          matches = false;
          break;
        }
      }
      if (!matches) continue;
      pathMatched = true;
      if (candidate.route.verb === verb) return { method: candidate.method, pathParams };
    }
    return pathMatched ? "no-verb" : "no-path";
  };
}

function querySchemaField(schema: z.ZodObject, key: string): z.core.$ZodType | undefined {
  const shape: unknown = schema.shape;
  if (shape === null || typeof shape !== "object" || !Object.hasOwn(shape, key)) return undefined;
  const field: unknown = Reflect.get(shape, key);
  return field instanceof z.ZodType ? field : undefined;
}

function unwrapQuerySchema(schema: z.core.$ZodType): z.core.$ZodType {
  let current = schema;
  while (current instanceof z.ZodOptional || current instanceof z.ZodDefault || current instanceof z.ZodNullable || current instanceof z.ZodReadonly) {
    current = current.unwrap();
  }
  return current;
}

function queryValue(schema: z.core.$ZodType, value: string): unknown {
  const unwrapped = unwrapQuerySchema(schema);
  if (unwrapped instanceof z.ZodNumber) {
    const number = Number(value);
    return Number.isFinite(number) ? number : value;
  }
  if (unwrapped instanceof z.ZodBoolean) {
    if (value === "true") return true;
    if (value === "false") return false;
  }
  return value;
}

/** The object a method's params schema declares, through optional, default, nullable and readonly
 *  wrappers; undefined when its params are not an object. */
export function paramsObject(schema: z.core.$ZodType): z.ZodObject | undefined {
  const unwrapped = unwrapQuerySchema(schema);
  return unwrapped instanceof z.ZodObject ? unwrapped : undefined;
}

/** Convert query values according to the fields declared by a method's params schema. */
export function queryParams(declared: z.core.$ZodType, search: URLSearchParams): Record<string, unknown> {
  const schema = paramsObject(declared);
  if (schema === undefined) return {};
  const params: Record<string, unknown> = {};
  for (const key of new Set(search.keys())) {
    const field = querySchemaField(schema, key);
    const unwrapped = field === undefined ? undefined : unwrapQuerySchema(field);
    if (unwrapped instanceof z.ZodArray) {
      params[key] = search.getAll(key).map((value) => queryValue(unwrapped.element, value));
    } else if (field === undefined) {
      params[key] = search.get(key) ?? "";
    } else {
      params[key] = queryValue(field, search.get(key) ?? "");
    }
  }
  return params;
}

/** The parts of one REST request that carry a method's params. */
export interface RouteParts {
  readonly query: URLSearchParams;
  /** The JSON body's fields; empty for a bodyless verb. */
  readonly body: Readonly<Record<string, unknown>>;
  readonly pathParams: Readonly<Record<string, string>>;
  /** The parsed caller header, or undefined when the request sent none. */
  readonly caller: unknown;
}

/** A method's params from its REST request: the query, then the body, the path params and the caller. */
export function routeParams(method: RpcMethod, parts: RouteParts): Record<string, unknown> {
  return {
    ...queryParams(RPC_PARAMS[method], parts.query),
    ...parts.body,
    ...parts.pathParams,
    ...(parts.caller === undefined ? {} : { caller: parts.caller }),
  };
}
