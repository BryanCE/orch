// The OpenAPI document orchd's protocol is published as. The zod schemas in src/protocol/ are the
// source; scripts/protocol/export.ts turns them into JSON Schema and this module lays that out as
// OpenAPI, so every other language reads one standard document.
import { STATUS_CODES } from "node:http";
import { isRecord } from "../../src/json.ts";
import { isUnknownArray } from "../../src/util.ts";
import { BODYLESS_VERBS, pathParamNames, ROUTE_TAGS, type Route } from "../../src/protocol/routes.ts";
import { CONTENT_TYPES, METHOD_ERROR_CODES, STATUS_BY_CODE } from "../../src/protocol/http.ts";
import { LOOPBACK_HOST } from "../../src/protocol/discovery.ts";

/** The OpenAPI release the document follows: the newest published one. */
export const OPENAPI_VERSION = "3.2.1";

/** The JSON Schema dialect every schema in the document is written in. */
const SCHEMA_DIALECT = "https://json-schema.org/draft/2020-12/schema";

const DEFS_REF = "#/$defs/";
const COMPONENTS_REF = "#/components/schemas/";
const RESPONSES_REF = "#/components/responses/";

/** One error response: its status, its component name, and the error codes that answer with it. */
interface ErrorResponse { readonly status: number; readonly name: string; readonly codes: readonly string[] }

/** One error response per distinct status, in first-seen order, named by its `node:http` status text. */
function errorResponses(): readonly ErrorResponse[] {
  const codesByStatus = new Map<number, string[]>();
  for (const [code, status] of Object.entries(STATUS_BY_CODE)) {
    codesByStatus.set(status, [...(codesByStatus.get(status) ?? []), code]);
  }
  return [...codesByStatus].map(([status, codes]) => {
    const text = STATUS_CODES[status];
    if (text === undefined) throw new Error(`openapi: node:http has no status text for ${status}`);
    return { status, name: text.replaceAll(" ", ""), codes };
  });
}

const ERROR_RESPONSES = errorResponses();

/** The codes that only some methods answer, by code. A code absent here is answered by every method. */
const ONLY_METHODS: Partial<Record<string, readonly string[]>> = METHOD_ERROR_CODES;

/** Whether a method may answer a code: any method may, unless the code names the methods that do. */
function answersCode(code: string, method: string): boolean {
  const onlyMethods = ONLY_METHODS[code];
  return onlyMethods === undefined || onlyMethods.includes(method);
}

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

/** Add an OpenAPI discriminator to each union whose variants are all named components that share a required
 *  property with a different const in each. A union with an inline variant gets none: OpenAPI does not allow it. */
function addDiscriminators(document: unknown): void {
  if (!isRecord(document) || !isRecord(document.components) || !isRecord(document.components.schemas)) return;
  const components = document.components.schemas;

  function variantSchema(variant: unknown): Record<string, unknown> | undefined {
    if (!isRecord(variant)) return undefined;
    if (typeof variant.$ref !== "string") return variant;
    if (!variant.$ref.startsWith(COMPONENTS_REF)) return undefined;
    const target = components[variant.$ref.slice(COMPONENTS_REF.length)];
    return isRecord(target) ? target : undefined;
  }

  /** Every value an arm's tag can hold: one for a literal, several when the tag is an enum. */
  function tagValues(schema: unknown): readonly string[] | undefined {
    const tag = variantSchema(schema);
    if (tag === undefined) return undefined;
    if (typeof tag.const === "string") return [tag.const];
    if (isUnknownArray(tag.enum) && tag.enum.length > 0) {
      const values = tag.enum.filter((value) => typeof value === "string");
      return values.length === tag.enum.length ? values : undefined;
    }
    return undefined;
  }

  function discriminator(variants: readonly unknown[]): Record<string, unknown> | undefined {
    const [first] = variants.map(variantSchema);
    if (first === undefined || !isRecord(first.properties)) return undefined;
    for (const property of Object.keys(first.properties)) {
      if (!requiredProperties(first).has(property)) continue;
      const mapping = tagMapping(variants, property);
      if (mapping !== undefined) return { propertyName: property, mapping };
    }
    return undefined;
  }

  /** Each value of `property` mapped to the arm that holds it, when every arm is a named
   *  component and no two arms share a value. OpenAPI allows a discriminator only over named arms. */
  function tagMapping(variants: readonly unknown[], property: string): Record<string, string> | undefined {
    const mapping: Record<string, string> = {};
    for (const variant of variants) {
      const arm = variantSchema(variant);
      if (arm === undefined || !isRecord(arm.properties) || !isRecord(variant) || typeof variant.$ref !== "string") return undefined;
      const values = tagValues(arm.properties[property]);
      if (values === undefined) return undefined;
      for (const value of values) {
        if (Object.hasOwn(mapping, value)) return undefined;
        mapping[value] = variant.$ref;
      }
    }
    return mapping;
  }

  function visit(value: unknown): void {
    if (Array.isArray(value)) {
      for (const child of value) visit(child);
      return;
    }
    if (!isRecord(value)) return;
    if (Array.isArray(value.oneOf)) {
      const found = discriminator(value.oneOf);
      if (found !== undefined) value.discriminator = found;
    }
    for (const child of Object.values(value)) visit(child);
  }

  visit(document);
}

/** Whether a method's params schema says it takes none. */
export function takesNoParams(params: unknown): boolean {
  return isRecord(params) && params.type === "null";
}

/** `daemon-status` as a type name: `DaemonStatus`. */
export function typeName(method: string): string {
  return method.split(/[^a-zA-Z0-9]+/).filter(Boolean).map((word) => word[0]!.toUpperCase() + word.slice(1)).join("");
}

/** Name a method's request, result or body schema, and refer to it there. */
function named(components: Record<string, unknown>, name: string, schema: unknown, description: string): unknown {
  if (isRecord(schema) && typeof schema.$ref === "string") return schema;
  if (Object.hasOwn(components, name)) throw new Error(`openapi: ${name} is already a component`);
  components[name] = isRecord(schema) && typeof schema.description !== "string" ? { description, ...schema } : schema;
  return componentRef(name);
}

/** Compare schemas without documentation text, which describes a use rather than its shape. */
function withoutDescriptions(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(withoutDescriptions);
  if (!isRecord(value)) return value;
  return Object.fromEntries(Object.entries(value)
    .filter(([key]) => key !== "description")
    .map(([key, child]) => [key, withoutDescriptions(child)]));
}

/** Reuse a named component when a method body has the same structural schema. */
function namedBody(components: Record<string, unknown>, name: string, schema: unknown, description: string): unknown {
  const shape = JSON.stringify(withoutDescriptions(schema));
  for (const [componentName, component] of Object.entries(components)) {
    if (JSON.stringify(withoutDescriptions(component)) === shape) return componentRef(componentName);
  }
  return named(components, name, schema, description);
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

/** The named component that holds a method's whole params: the one its source names, or the one the
 *  export registered for it, `<Method>MethodRequest` where `<Method>Request` names another shape.
 *  Undefined when the params have no named component. */
function requestRef(method: string, paramsSchema: unknown, components: Record<string, unknown>): unknown {
  if (isRecord(paramsSchema) && typeof paramsSchema.$ref === "string") return componentRefs(paramsSchema);
  const name = [`${typeName(method)}MethodRequest`, `${typeName(method)}Request`].find((candidate) => Object.hasOwn(components, candidate));
  return name === undefined ? undefined : componentRef(name);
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

  const allParamsAreBody = Object.keys(bodyProperties).length === Object.keys(paramProperties).length
    && Object.keys(paramProperties).every((name) => Object.hasOwn(bodyProperties, name));
  const bodySchema = (allParamsAreBody ? requestRef(method, paramsSchema, components) : undefined) ?? namedBody(components, `${typeName(method)}Body`, {
      type: "object",
      properties: bodyProperties,
      ...(bodyRequired.length === 0 ? {} : { required: bodyRequired }),
    }, `The request body of ${method}. ${route.summary}`);
  const body = Object.keys(bodyProperties).length === 0 ? {} : {
    requestBody: {
      required: bodyRequired.length > 0,
      content: { [CONTENT_TYPES.json]: { schema: bodySchema } },
    },
  };
  const result = named(components, `${typeName(method)}Result`, methodProperties.result, `The result of ${method}. ${route.summary}`);
  const answer = pushed === undefined
    ? { description: `The result of ${method}.`, content: { [CONTENT_TYPES.json]: { schema: result } } }
    : streamAnswer(method, pushed);
  const responses: Record<string, unknown> = { "200": answer };
  for (const { status, name, codes } of ERROR_RESPONSES) {
    if (codes.some((code) => answersCode(code, method))) responses[String(status)] = { $ref: `${RESPONSES_REF}${name}` };
  }

  return {
    operationId: method,
    summary: route.summary,
    description: route.description,
    tags: [route.tag],
    ...(route.internal === true ? { "x-internal": true } : {}),
    ...(parameters.length === 0 ? {} : { parameters }),
    ...body,
    responses,
  };
}

/** The whole OpenAPI document. */
export function openApiDocument(schemas: ProtocolSchemas): unknown {
  const components: Record<string, unknown> = { ...schemas.defs };
  for (const [method, entry] of Object.entries(schemas.methods)) {
    const properties = isRecord(entry) && isRecord(entry.properties) ? entry.properties : {};
    const params = properties.params;
    const requestName = `${typeName(method)}Request`;
    if (!isRecord(params) || typeof params.$ref !== "string") {
      if (!Object.hasOwn(components, requestName)) named(components, requestName, params, `The params of ${method}.`);
    }
  }
  const paths: Record<string, unknown> = {};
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
  const responses = Object.fromEntries(ERROR_RESPONSES.map(({ name, codes }) => [name, {
    description: codes.join(" or "),
    content: { [CONTENT_TYPES.json]: { schema: componentRef("RPCError") } },
  }]));
  const document = componentRefs({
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
      responses,
      securitySchemes: { [TOKEN_SCHEME]: { type: "http", scheme: "bearer", description: "The token in the orch dir's orchd.token. orchd asks for it over TCP; the unix socket proves the caller by its permissions." } },
    },
    ...schemas.extensions,
  });
  addDiscriminators(document);
  return document;
}
