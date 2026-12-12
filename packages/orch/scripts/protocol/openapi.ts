// The OpenAPI document orchd's protocol is published as. The zod schemas in src/protocol/ are the
// source; scripts/protocol/export.ts turns them into JSON Schema and this module lays that out as
// OpenAPI, so every other language reads one standard document.
import { isRecord } from "../../src/json.ts";
import { BODYLESS_VERBS, pathParamNames, ROUTE_TAGS, type Route } from "../../src/protocol/routes.ts";
import { CONTENT_TYPES, HTTP_PATHS, STATUS_BY_CODE } from "../../src/protocol/http.ts";
import { LOOPBACK_HOST } from "../../src/protocol/discovery.ts";

/** The OpenAPI release the document follows: the newest published one. */
export const OPENAPI_VERSION = "3.2.1";

/** The JSON Schema dialect every schema in the document is written in. */
const SCHEMA_DIALECT = "https://json-schema.org/draft/2020-12/schema";

const DEFS_REF = "#/$defs/";
const COMPONENTS_REF = "#/components/schemas/";

/** The security scheme every path names: the token in orchd.token, sent as a bearer token. */
const TOKEN_SCHEME = "orchdToken";

/** What the export hands this module: JSON Schema sections keyed by name, and the shared `$defs`. */
export interface ProtocolSchemas {
  readonly methods: Record<string, unknown>;
  /** Each stream method's pushed lines, by method. */
  readonly streams: Record<string, unknown>;
  readonly defs: Record<string, unknown>;
  readonly routes: Readonly<Record<string, Route>>;
  readonly version: string;
  readonly tcpPort: number;
  readonly extensions: Record<string, unknown>;
}

/** `value` with every `$ref` into `$defs` pointed at `components.schemas`. */
function componentRefs(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(componentRefs);
  if (!isRecord(value)) return value;
  return Object.fromEntries(Object.entries(value).map(([key, child]) => [
    key,
    key === "$ref" && typeof child === "string" && child.startsWith(DEFS_REF) ? `${COMPONENTS_REF}${child.slice(DEFS_REF.length)}` : componentRefs(child),
  ]));
}

function componentRef(name: string): Record<string, string> {
  return { $ref: `${COMPONENTS_REF}${name}` };
}

/** Whether a method's params schema says it takes none. */
function takesNoParams(params: unknown): boolean {
  return isRecord(params) && params.type === "null";
}

/** `daemon-status` as a type name: `DaemonStatus`. */
function typeName(method: string): string {
  return method.split(/[^a-zA-Z0-9]+/).filter(Boolean).map((word) => word[0]!.toUpperCase() + word.slice(1)).join("");
}

/** Name a method's request, result or body schema, and refer to it there. */
function named(components: Record<string, unknown>, name: string, schema: unknown): unknown {
  if (isRecord(schema) && typeof schema.$ref === "string") return schema;
  if (Object.hasOwn(components, name)) throw new Error(`openapi: ${name} is already a component`);
  components[name] = schema;
  return componentRef(name);
}

/** A stream method's 200 answer: its reply or error line, then each line it pushes, one per line. */
function streamAnswer(method: string, pushed: unknown): Record<string, unknown> {
  const itemSchema = { oneOf: [componentRef("ReplyLine"), componentRef("ErrorLine"), pushed] };
  return { description: `The ${method} reply, then every line it pushes until the stream ends.`, content: { [CONTENT_TYPES.lines]: { itemSchema } } };
}

function requiredProperties(schema: Record<string, unknown>): Set<string> {
  return new Set(Array.isArray(schema.required) ? schema.required.filter((item): item is string => typeof item === "string") : []);
}

function resolveSchema(schema: unknown, components: Record<string, unknown>, seen = new Set<string>()): unknown {
  if (!isRecord(schema) || typeof schema.$ref !== "string" || !schema.$ref.startsWith(DEFS_REF)) return schema;
  const name = schema.$ref.slice(DEFS_REF.length);
  if (seen.has(name) || components[name] === undefined) return schema;
  return resolveSchema(components[name], components, new Set([...seen, name]));
}

function isArraySchema(schema: unknown, components: Record<string, unknown>, seen = new Set<string>()): boolean {
  if (!isRecord(schema)) return false;
  if (schema.type === "array") return true;
  if (typeof schema.$ref !== "string" || !schema.$ref.startsWith(DEFS_REF)) return false;
  const name = schema.$ref.slice(DEFS_REF.length);
  if (seen.has(name)) return false;
  return isArraySchema(components[name], components, new Set([...seen, name]));
}

/** Build one REST operation from a method's params/result schemas and its single route. */
function methodOperation(method: string, entry: unknown, pushed: unknown, components: Record<string, unknown>, route: Route): Record<string, unknown> {
  const methodProperties = isRecord(entry) && isRecord(entry.properties) ? entry.properties : {};
  const paramsSchema = methodProperties.params;
  const hasNoParams = takesNoParams(paramsSchema);
  const resolvedParams: unknown = resolveSchema(paramsSchema, components);
  const paramsObject = !hasNoParams && isRecord(resolvedParams) ? resolvedParams : {};
  const paramProperties = isRecord(paramsObject.properties) ? paramsObject.properties : {};
  const required = requiredProperties(paramsObject);
  const pathNames = new Set(pathParamNames(route.path));
  const parameters: Record<string, unknown>[] = [];
  const bodyProperties: Record<string, unknown> = {};
  const bodyRequired: string[] = [];

  if (!hasNoParams) {
    for (const [name, schema] of Object.entries(paramProperties)) {
      if (pathNames.has(name)) {
        parameters.push({ name, in: "path", required: true, schema });
      } else if (name === "caller") {
        parameters.push({
          name: "Orch-Caller",
          in: "header",
          required: required.has(name),
          content: { [CONTENT_TYPES.json]: { schema } },
        });
      } else if (name === "actor" || name === "actorSpace" || name === "actorIsOperator") {
        continue;
      } else if (BODYLESS_VERBS.has(route.verb)) {
        parameters.push({
          name,
          in: "query",
          required: required.has(name),
          schema,
          ...(isArraySchema(schema, components) ? { style: "form", explode: true } : {}),
        });
      } else {
        bodyProperties[name] = schema;
        if (required.has(name)) bodyRequired.push(name);
      }
    }
  }

  const body = Object.keys(bodyProperties).length === 0 ? {} : {
    requestBody: {
      required: bodyRequired.length > 0,
      content: { [CONTENT_TYPES.json]: { schema: named(components, `${typeName(method)}Body`, {
        type: "object",
        properties: bodyProperties,
        ...(bodyRequired.length === 0 ? {} : { required: bodyRequired }),
      }) } },
    },
  };
  const result = named(components, `${typeName(method)}Result`, methodProperties.result);
  const answer = pushed === undefined
    ? { description: `What ${method} answers.`, content: { [CONTENT_TYPES.json]: { schema: result } } }
    : streamAnswer(method, pushed);
  const responses: Record<string, unknown> = { "200": answer };
  const codesByStatus = new Map<number, string[]>();
  for (const [code, status] of Object.entries(STATUS_BY_CODE)) {
    codesByStatus.set(status, [...(codesByStatus.get(status) ?? []), code]);
  }
  for (const [status, codes] of codesByStatus) {
    responses[String(status)] = {
      description: codes.join(" or "),
      content: { [CONTENT_TYPES.json]: { schema: componentRef("RPCError") } },
    };
  }

  return {
    operationId: method,
    summary: route.summary,
    tags: [route.tag],
    ...(route.internal === true ? { "x-internal": true } : {}),
    ...(parameters.length === 0 ? {} : { parameters }),
    ...body,
    responses,
  };
}

/** The line envelope: request lines in, server lines out, one JSON message per line. */
function linePaths(): Record<string, unknown> {
  const lines = (description: string): Record<string, unknown> => ({
    post: {
      description,
      "x-internal": true,
      requestBody: { required: true, content: { [CONTENT_TYPES.lines]: { itemSchema: componentRef("RequestLine") } } },
      responses: { "200": { description: "One server line per message.", content: { [CONTENT_TYPES.lines]: { itemSchema: componentRef("ServerLine") } } } },
    },
  });
  return {
    [HTTP_PATHS.rpc]: lines("Every request line, answered in one response that ends when each has its reply or error."),
    [HTTP_PATHS.next]: lines("The same request lines, answered in a response that ends at the first delivery or monitor line an attach or watch pushes."),
  };
}

/** The whole OpenAPI document. */
export function openApiDocument(schemas: ProtocolSchemas): unknown {
  const components: Record<string, unknown> = { ...schemas.defs };
  const paths: Record<string, unknown> = linePaths();
  for (const [method, entry] of Object.entries(schemas.methods)) {
    const route = schemas.routes[method];
    if (route === undefined) throw new Error(`openapi: no route for ${method}`);
    const path = paths[route.path];
    const existing = isRecord(path) ? path : {};
    paths[route.path] = {
      ...existing,
      [route.verb]: methodOperation(method, entry, schemas.streams[method], components, route),
    };
  }
  return componentRefs({
    openapi: OPENAPI_VERSION,
    info: {
      title: "orchd",
      version: schemas.version,
      description: "Written by scripts/protocol/export.ts from the zod schemas in src/protocol/. Do not edit.",
    },
    jsonSchemaDialect: SCHEMA_DIALECT,
    servers: [{ url: `http://${LOOPBACK_HOST}:{port}`, variables: { port: { default: String(schemas.tcpPort) } } }],
    security: [{ [TOKEN_SCHEME]: [] }],
    tags: Object.entries(ROUTE_TAGS).map(([name, description]) => ({ name, description })),
    paths,
    components: {
      schemas: components,
      securitySchemes: { [TOKEN_SCHEME]: { type: "http", scheme: "bearer", description: "The token in the orch dir's orchd.token. orchd asks for it over TCP; the unix socket proves the caller by its permissions." } },
    },
    ...schemas.extensions,
  });
}
