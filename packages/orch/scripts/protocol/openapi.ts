// The OpenAPI document orchd's protocol is published as. The zod schemas in src/protocol/ are the
// source; scripts/protocol/export.ts turns them into JSON Schema and this module lays that out as
// OpenAPI, so every other language reads one standard document.
import { isRecord } from "../../src/json.ts";
import { CONTENT_TYPES, HTTP_PATHS } from "../../src/protocol/http.ts";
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

/** Name a method's params or result in the components, and refer to it there. A schema that is
 *  already a reference keeps the name it has. */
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

/** The `POST /rpc/<method>` operation: its params as the body, its result (or its stream) as the 200 answer. */
function methodOperation(method: string, entry: unknown, pushed: unknown, components: Record<string, unknown>): Record<string, unknown> {
  const properties = isRecord(entry) && isRecord(entry.properties) ? entry.properties : {};
  const body = takesNoParams(properties.params)
    ? {}
    : { requestBody: { required: true, content: { [CONTENT_TYPES.json]: { schema: named(components, `${typeName(method)}Params`, properties.params) } } } };
  const result = named(components, `${typeName(method)}Result`, properties.result);
  const answer = pushed === undefined
    ? { description: `What ${method} answers.`, content: { [CONTENT_TYPES.json]: { schema: result } } }
    : streamAnswer(method, pushed);
  return {
    post: {
      operationId: method,
      ...body,
      responses: {
        "200": answer,
        default: { description: "orchd refused the call or failed it.", content: { [CONTENT_TYPES.json]: { schema: componentRef("RPCError") } } },
      },
    },
  };
}

/** The line envelope: request lines in, server lines out, one JSON message per line. */
function linePaths(): Record<string, unknown> {
  const lines = (description: string): Record<string, unknown> => ({
    post: {
      description,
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
  const methodPaths = Object.fromEntries(Object.entries(schemas.methods)
    .map(([method, entry]) => [`${HTTP_PATHS.rpc}/${method}`, methodOperation(method, entry, schemas.streams[method], components)]));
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
    paths: { ...linePaths(), ...methodPaths },
    components: {
      schemas: components,
      securitySchemes: { [TOKEN_SCHEME]: { type: "http", scheme: "bearer", description: "The token in the orch dir's orchd.token. orchd asks for it over TCP; the unix socket proves the caller by its permissions." } },
    },
    ...schemas.extensions,
  });
}
