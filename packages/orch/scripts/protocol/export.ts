#!/usr/bin/env bun
/**
 * Writes orchd's protocol to protocol/openapi.json, an OpenAPI document (scripts/protocol/openapi.ts)
 * made from the zod schemas in src/protocol/. zod stays the one source; the OpenAPI document is
 * the contract another language generates its types and client from (packages/orch-go reads it).
 *
 * `bun run protocol` writes the file. `bun run check:protocol` fails when the file is not what
 * the schemas say now.
 *
 * Every method gets `params` and `result`. `params` is null for a method that takes none. A
 * schema with `.meta({ id })` lands in `components.schemas` under that name. A schema used at two
 * places must carry `.meta({ id })`. A `z.custom` states its JSON shape in its meta, or the export fails.
 */
import { readdirSync } from "node:fs";
import { join, resolve } from "node:path";
import { z } from "zod";
import { RPC_PARAMS, RPC_RESULTS, isRpcMethod } from "../../src/protocol/methods.ts";
import { isRecord } from "../../src/json.ts";
import { ERROR_LINE, REPLY_LINE, REQUEST_LINE, RPC_STREAMS, SERVER_LINE, SOCKET_FRAMING } from "../../src/protocol/lines.ts";
import { HOST_GREETING, HOST_LINK } from "../../src/protocol/shapes/host.ts";
import { COMMAND_SPEC, EXIT_CODES, FLAG_SPEC } from "../../src/protocol/cli.ts";
import { GUARD_REFUSAL_CODE, HOST_LINK_STATE, SETTING_SOURCE } from "../../src/protocol/enums.ts";
import { CLI_OUTPUTS } from "../../src/protocol/output/index.ts";
import { SCHEMA_CHECKS } from "../../src/protocol/shapes/text.ts";
import { COMMANDS, GLOBAL_FLAGS } from "../../src/commands/registry.ts";
import { DAEMON_FILES, DAEMON_PORT, DAEMON_REGISTRATION, LOCK_RECORD, LOOPBACK_HOST, ORCH_HOME, STORE_FILE } from "../../src/protocol/discovery.ts";
import { SETTINGS_DEFAULTS, SETTINGS_FILE, SETTINGS_FILE_SCHEMA } from "../../src/settings/schema.ts";
import { SETTINGS_REGISTRY } from "../../src/settings/registry.ts";
import { CALLER_HEADER, CONTENT_TYPES, METHOD_ERROR_CODES, STATUS_BY_CODE } from "../../src/protocol/http.ts";
import { LAUNCH_ENV } from "../../src/identity/launch.ts";
import { WORKER_ENV } from "../../src/policy/workers.ts";
import { HELD_LOCKS_ENV } from "../../src/policy/command-gate.ts";
import { OUT_DIR_ENV, READ_ONLY_ENV } from "../../src/policy/read-only.ts";
import { WRITABLE_SETTINGS_KEY } from "../../src/policy/agent-settings.ts";
import { APPEND_SYSTEM_KEY } from "../../src/settings/append-system.ts";
import { GRANT_SIGNER_KEY } from "../../src/settings/shell/signer-row.ts";
import { AGENT_ID_PATTERN } from "../../src/shared/agent-id.ts";
import { PRESENCE_HISTORY_LINE, PRESENCE_RECORD } from "../../src/protocol/shapes/presence.ts";
import { OUTCOMES_FILE, PRESENCE_SCHEMA, RESULTS_FILE, SCORES_FILE, STATUS_LOG_FILE } from "../../src/presence/schema.ts";
import { harnessSessionEnvs } from "../../src/shared/session-env.ts";
import { BODYLESS_VERBS, pathParamNames } from "../../src/protocol/routes.ts";
import { ROUTES } from "../../src/protocol/route-table.ts";
import { openApiDocument, takesNoParams, typeName } from "./openapi.ts";
import { emit, type Exported } from "./emit.ts";
import packageJson from "../../package.json" with { type: "json" };

/** The schema number stamped into an agent's presence record. It is built here because the number is
 *  orchd's own constant, and a protocol shape, which the client loads too, never imports orchd's code. */
const PRESENCE_STAMP = z.literal(PRESENCE_SCHEMA).meta({
  id: "PresenceStamp",
  description: "The current schema number stamped into an agent's presence record.",
});

const packageRoot = resolve(import.meta.dirname, "..", "..");
const target = join(packageRoot, "protocol", "openapi.json");

/** Top-level commands without a standalone help file. */
const COMMANDS_WITHOUT_HELP = new Set<string>([]);

function cliCommands(): unknown[] {
  const helpFiles = new Set(readdirSync(join(packageRoot, "help")));
  return z.array(COMMAND_SPEC).parse(COMMANDS).map((command) => {
    const help = `help/${command.name}.md`;
    if (!helpFiles.has(`${command.name}.md`)) {
      if (!COMMANDS_WITHOUT_HELP.has(command.name)) throw new Error(`CLI command ${command.name} has no help file: ${help}`);
      return command;
    }
    return { ...command, help };
  });
}

/** Every method's params, null when it takes none, and its result, as one zod object, so the
 *  export shares one `$defs` across them. */
function methodsSchema(): z.ZodObject {
  const shape: Record<string, z.core.$ZodType> = {};
  for (const method of Object.keys(RPC_PARAMS)) {
    if (!isRpcMethod(method)) throw new Error(`not a method: ${method}`);
    const params: z.core.$ZodType = RPC_PARAMS[method];
    const result: z.core.$ZodType = RPC_RESULTS[method];
    shape[method] = params instanceof z.ZodUndefined ? z.object({ params: z.null(), result }) : z.object({ params, result });
  }
  return z.object(shape);
}

/** `schema` without its optional and default wrappers: the value a setting holds once read. */
function settingValue(schema: z.core.$ZodType): z.core.$ZodType {
  if (schema instanceof z.ZodOptional) return settingValue(schema.unwrap());
  if (schema instanceof z.ZodDefault) return settingValue(schema.unwrap());
  return schema;
}

/** The settings every read holds, as another language reads them: each key of `SETTINGS_DEFAULTS`,
 *  required, with its type from `SETTINGS_FILE_SCHEMA`. A record default stays a record. */
function tunedSettings(schema: z.core.$ZodType, defaults: unknown, named: Map<z.core.$ZodType, z.ZodType>, path: string, helpByKey: Map<string, string>): z.ZodType {
  const value = settingValue(schema);
  if (!(value instanceof z.ZodType)) throw new Error(`setting ${path || "root"} is not a zod schema`);
  if (!(value instanceof z.ZodObject) || !isRecord(defaults)) return value;
  const known = named.get(value);
  if (known !== undefined) return known;
  const shape: Record<string, z.core.$ZodType> = {};
  for (const [key, inner] of Object.entries(defaults)) {
    const field: unknown = value.shape[key];
    if (!(field instanceof z.core.$ZodType)) throw new Error(`SETTINGS_DEFAULTS.${key} has no entry in SETTINGS_FILE_SCHEMA`);
    const fieldPath = path === "" ? key : `${path}.${key}`;
    const tuned = tunedSettings(field, inner, named, fieldPath, helpByKey);
    const fieldValue = settingValue(field);
    const help = helpByKey.get(fieldPath) ?? (field instanceof z.ZodType ? field.description : undefined) ?? (fieldValue instanceof z.ZodType ? fieldValue.description : undefined);
    // A named tuned shape keeps its id: `.describe()` would drop it, so it carries no help line.
    shape[key] = help === undefined || z.globalRegistry.get(tuned)?.id !== undefined ? tuned : tuned.describe(help);
  }
  // A named shape gets one tuned copy, named for it, that every use shares.
  const id = z.globalRegistry.get(value)?.id;
  if (id === undefined) return z.strictObject(shape);
  const description = z.globalRegistry.get(value)?.description;
  const tuned = z.strictObject(shape).meta({ id: `Tuned${id}`, ...(description === undefined ? {} : { description }) });
  named.set(value, tuned);
  return tuned;
}

/** TunedSettings: the settings every read holds, named for the export. */
function tunedSettingsSchema(): z.ZodObject {
  const helpByKey = new Map(SETTINGS_REGISTRY.map(({ key, help }) => [key, help]));
  const tuned = tunedSettings(SETTINGS_FILE_SCHEMA, SETTINGS_DEFAULTS, new Map<z.core.$ZodType, z.ZodType>(), "", helpByKey);
  if (!(tuned instanceof z.ZodObject)) throw new Error("SETTINGS_FILE_SCHEMA is not an object");
  return tuned.meta({ id: "TunedSettings", description: "Every setting as a read holds it: each key of settings.json, with its default where the file leaves it out." });
}

/** Assemble the shared protocol root once for validation and export. */
function protocolRoot(): z.ZodObject {
  return z.object({
    methods: methodsSchema(),
    lines: z.object({ reply: REPLY_LINE, error: ERROR_LINE, request: REQUEST_LINE, server: SERVER_LINE }),
    discovery: z.object({ registration: DAEMON_REGISTRATION, lock: LOCK_RECORD, port: DAEMON_PORT }),
    settings: z.object({ tuned: tunedSettingsSchema(), source: SETTING_SOURCE }),
    streams: z.object(RPC_STREAMS),
    cli: z.object({ commands: z.array(COMMAND_SPEC), globalFlags: z.array(FLAG_SPEC) }),
    grants: z.object({ refusal: GUARD_REFUSAL_CODE }),
    presence: z.object({ record: PRESENCE_RECORD, stamp: PRESENCE_STAMP, history: PRESENCE_HISTORY_LINE }),
    hosts: z.object({ greeting: HOST_GREETING, linkState: HOST_LINK_STATE }),
    outputs: z.object(CLI_OUTPUTS),
  });
}

/** Whether another language declares a type for this schema: an object, an enum, a union, or a
 *  list or nullable that holds one. A primitive or a `$ref` is not. */
function isUnknownArray(value: unknown): value is unknown[] {
  return Array.isArray(value);
}

function isShape(schema: unknown): boolean {
  if (!isRecord(schema)) return false;
  if (isRecord(schema.properties) && Object.keys(schema.properties).length > 0) return true;
  if (Array.isArray(schema.enum) && schema.enum.length >= 2) return true;
  if (isShape(schema.items)) return true;
  const oneOf = isUnknownArray(schema.oneOf) ? schema.oneOf : [];
  const anyOf = isUnknownArray(schema.anyOf) ? schema.anyOf : [];
  const members = [...oneOf, ...anyOf]
    .filter((member) => !(isRecord(member) && member.type === "null"));
  return members.length >= 2 || members.some(isShape);
}

/** Visit every object node of a JSON Schema with its JSON Pointer path. */
function visitNodes(value: unknown, visit: (node: Record<string, unknown>, path: string) => void, path = ""): void {
  if (Array.isArray(value)) {
    value.forEach((item, index) => visitNodes(item, visit, `${path}/${index}`));
    return;
  }
  if (!isRecord(value)) return;
  visit(value, path || "/");
  for (const [key, child] of Object.entries(value)) {
    visitNodes(child, visit, `${path}/${key.replaceAll("~", "~0").replaceAll("/", "~1")}`);
  }
}

/** Every key whose nodes sit at two or more paths, with those paths. */
function repeatedKeys(probe: unknown, keyOf: (node: Record<string, unknown>, path: string) => string | null): string[][] {
  const pathsByKey = new Map<string, string[]>();
  visitNodes(probe, (node, path) => {
    const key = keyOf(node, path);
    if (key !== null) pathsByKey.set(key, [...(pathsByKey.get(key) ?? []), path]);
  });
  return [...pathsByKey.values()].filter((paths) => paths.length >= 2).map((paths) => paths.slice(0, 4));
}

/** The paths of the objects protocolRoot() builds around the schemas: not shapes the source declares. */
const EXPORT_WRAPPER = /^(\/|\/properties\/[^/]+|\/properties\/methods\/properties\/[^/]+)$/;

/** A field whose value is a named schema, alone or as the one non-null member of a union: the
 *  named schema carries the description. */
function isNamedReference(property: Record<string, unknown>): boolean {
  if (typeof property.$ref === "string") return true;
  const members = isUnknownArray(property.anyOf) ? property.anyOf : isUnknownArray(property.oneOf) ? property.oneOf : [];
  const values = members.filter((member) => !(isRecord(member) && member.type === "null"));
  return values.length === 1 && isRecord(values[0]) && typeof values[0].$ref === "string";
}

/** The names a client generator gives each operation's own types (oapi-codegen: `<Operation>Params`
 *  for its parameters, `<Operation>Response`, `<Operation>JSONBody`, `<Operation>JSONRequestBody`). */
const GENERATED_SUFFIXES = ["Params", "Response", "JSONBody", "JSONRequestBody"] as const;

const SNAKE_CASE_PROPERTY_COMPONENTS = new Set([
  "TunedSettings", // Settings keys retain their settings.json spelling.
  "TunedCommandRule", // Settings keys retain their settings.json spelling.
  "Host", // The orch_dir key is a settings key.
  "EnrolledKey", // garm enroll prints these property names.
]);

/** Component schemas may use snake_case only for settings keys and garm's enrollment output. */
export function snakeCasePropertyProblems(document: unknown): string[] {
  if (!isRecord(document) || !isRecord(document.components) || !isRecord(document.components.schemas)) return [];
  const problems: string[] = [];
  for (const [component, schema] of Object.entries(document.components.schemas)) {
    if (SNAKE_CASE_PROPERTY_COMPONENTS.has(component)) continue;
    visitNodes(schema, (node) => {
      if (!isRecord(node.properties)) return;
      for (const property of Object.keys(node.properties)) {
        if (property.includes("_")) problems.push(`component ${component} property ${property}: wire properties are camelCase`);
      }
    });
  }
  return problems;
}

/** Every component whose name a generator also gives an operation's own type: two types, one name. */
function generatedNameClashes(schema: unknown): string[] {
  if (!isRecord(schema) || !isRecord(schema.$defs)) return [];
  const names = new Set(Object.keys(schema.$defs));
  return Object.keys(RPC_PARAMS).flatMap((method) => GENERATED_SUFFIXES
    .map((suffix) => `${typeName(method)}${suffix}`)
    .filter((name) => names.has(name))
    .map((name) => `${name} is also the name a client generator gives ${method}'s own type: rename its .meta({ id })`));
}

function descriptionProblems(schema: unknown): string[] {
  const problems: string[] = [];
  if (!isRecord(schema)) return problems;
  if (isRecord(schema.$defs)) {
    for (const [name, definition] of Object.entries(schema.$defs)) {
      if (isRecord(definition) && typeof definition.description !== "string") {
        problems.push(`${name} has no description: give it .meta({ id, description })`);
      }
    }
  }
  visitNodes(schema, (node, path) => {
    // The root, its sections and each method's `{ params, result }` are the export's own wrappers.
    if (EXPORT_WRAPPER.test(path) || !isRecord(node.properties)) return;
    for (const [name, property] of Object.entries(node.properties)) {
      if (isRecord(property) && typeof property.description !== "string" && !isNamedReference(property)) {
        problems.push(`${path}/properties/${name} has no description: .describe() it`);
      }
    }
  });
  return problems;
}

/** A union with an arm written in place. A generator names such an arm by its place in the list, so
 *  the name moves when the list does: every arm is a named component, which `union()` gives it. */
function unnamedArms(schema: unknown): string[] {
  const problems: string[] = [];
  visitNodes(schema, (node, path) => {
    const arms = (isUnknownArray(node.oneOf) ? node.oneOf : isUnknownArray(node.anyOf) ? node.anyOf : [])
      .filter((arm) => isRecord(arm) && arm.type !== "null");
    const written = arms.filter((arm) => isRecord(arm) && isRecord(arm.properties));
    if (arms.length >= 2 && written.length > 0) problems.push(`${path} is a union with ${written.length} unnamed arms: build it with union() from src/protocol/shapes/text.ts`);
  });
  return problems;
}

function unnamedShapes(probe: unknown): string[] {
  if (!isRecord(probe) || !isRecord(probe.$defs)) return [];
  const defs = probe.$defs;
  return repeatedKeys(probe, (node) => {
    if (typeof node.$ref !== "string") return null;
    const name = node.$ref.replace("#/$defs/", "");
    return name.startsWith("__schema") && isShape(defs[name]) ? name : null;
  }).map((paths) => `a shape used at ${paths.join(", ")} has no name: give it .meta({ id }) where it is declared`);
}

/** The `{ params, result }` object protocolRoot() builds around each method: not a shape the source declares. */
const METHOD_ENTRY = /^\/properties\/methods\/properties\/[^/]+$/;

function sortedSchema(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(sortedSchema);
  if (!isRecord(value)) return value;
  if (typeof value.$ref === "string") return { $ref: value.$ref };
  return Object.fromEntries(Object.entries(value).sort(([left], [right]) => left.localeCompare(right))
    .map(([key, child]) => [key, sortedSchema(child)]));
}

function copiedShapes(probe: unknown): string[] {
  return repeatedKeys(probe, (node, path) => {
    if (METHOD_ENTRY.test(path) || typeof node.$ref === "string" || !isRecord(node.properties)) return null;
    return Object.keys(node.properties).length >= 2 ? JSON.stringify(sortedSchema(node.properties)) : null;
  }).map((paths) => `the same object shape is written out at ${paths.join(", ")}: name it once with .meta({ id }) and use it`);
}

function repeatedEnums(probe: unknown): string[] {
  return repeatedKeys(probe, (node) => (isUnknownArray(node.enum) && node.enum.length >= 2 ? JSON.stringify([...node.enum].sort()) : null))
    .map((paths) => `the enum at ${paths.join(", ")} is declared more than once: declare it once in src/protocol/enums.ts`);
}

/** One section of the document as another language reads it: each entry's schema by its name. */
function section(properties: unknown, name: string): Record<string, unknown> {
  const schema = isRecord(properties) ? properties[name] : undefined;
  return isRecord(schema) && isRecord(schema.properties) ? schema.properties : {};
}

/** Resolve a local `$defs` reference so route checks inspect the JSON shape it names. */
function dereference(schema: unknown, defs: Record<string, unknown>, seen = new Set<string>()): unknown {
  if (!isRecord(schema) || typeof schema.$ref !== "string" || !schema.$ref.startsWith("#/$defs/")) return schema;
  const name = schema.$ref.slice("#/$defs/".length);
  if (seen.has(name)) return schema;
  const definition = defs[name];
  return definition === undefined ? schema : dereference(definition, defs, new Set([...seen, name]));
}

function scalarQuerySchema(schema: unknown, defs: Record<string, unknown>): boolean {
  const resolved: unknown = dereference(schema, defs);
  if (!isRecord(resolved)) return false;
  if (Array.isArray(resolved.enum)) return true;
  if (resolved.type === "string" || resolved.type === "number" || resolved.type === "integer" || resolved.type === "boolean") return true;
  if (resolved.type !== "array") return false;
  const items: unknown = dereference(resolved.items, defs);
  return isRecord(items) && (
    items.type === "string" || items.type === "number" || items.type === "integer" || items.type === "boolean" || Array.isArray(items.enum)
  );
}

/** Route/schema mismatches that would otherwise make an operation impossible to call. */
function routeProblems(methods: Record<string, unknown>, defs: Record<string, unknown>): string[] {
  const problems: string[] = [];
  for (const [method, route] of Object.entries(ROUTES)) {
    const entry = methods[method];
    const entryProperties = isRecord(entry) && isRecord(entry.properties) ? entry.properties : {};
    const params = dereference(entryProperties.params, defs);
    const properties = isRecord(params) && isRecord(params.properties) ? params.properties : {};
    for (const name of pathParamNames(route.path)) {
      if (!Object.hasOwn(properties, name)) problems.push(`a route of ${method} names {${name}}, which ${method}'s params do not have`);
    }
    if (BODYLESS_VERBS.has(route.verb)) {
      const pathNames = new Set(pathParamNames(route.path));
      for (const [name, schema] of Object.entries(properties)) {
        if (pathNames.has(name) || name === "caller" || name === "actor" || name === "actorSpace" || name === "actorIsOperator") continue;
        if (!scalarQuerySchema(schema, defs)) problems.push(`${method} is ${route.verb} but its param ${name} cannot travel in a query`);
      }
    }
  }
  return problems;
}

/** A method's params as a reference to a named schema: the one its source already names, or
 *  `<Method>Request`, registered here. Where the source already gives that name to another shape
 *  (`GrantRequest` is the stored grant request, not the `grant` method's params), the params are
 *  `<Method>MethodRequest`. A method that takes no params keeps its null schema: there is nothing to name. */
function namedRequest(method: string, params: unknown, defs: Record<string, unknown>): unknown {
  if (takesNoParams(params) || (isRecord(params) && typeof params.$ref === "string")) return params;
  const plain = `${typeName(method)}Request`;
  const requestName = Object.hasOwn(defs, plain) ? `${typeName(method)}MethodRequest` : plain;
  if (Object.hasOwn(defs, requestName)) throw new Error(`protocol: ${requestName} is already a schema`);
  defs[requestName] = params;
  return { $ref: `#/$defs/${requestName}` };
}

/** Each method's whole params schema and its result, by method: what the line protocol carries,
 *  where the paths split the same params across a path, a query and a body. `paramsOptional`
 *  says whether a request may leave its params out. The result is a reference: to the schema it
 *  names, or to the `<Method>Result` component openApiDocument() names for the method. */
function lineSchemas(methods: Record<string, unknown>, defs: Record<string, unknown>): Record<string, { params: unknown; result: unknown; paramsOptional: boolean }> {
  return Object.fromEntries(Object.entries(methods).map(([method, entry]) => {
    const properties = isRecord(entry) && isRecord(entry.properties) ? entry.properties : {};
    const required = isRecord(entry) && isUnknownArray(entry.required) ? entry.required : [];
    const params = properties.params;
    const namedParams = namedRequest(method, params, defs);
    const result = isRecord(properties.result) && typeof properties.result.$ref === "string"
      ? properties.result
      : { $ref: `#/$defs/${typeName(method)}Result` };
    return [method, { params: namedParams, result, paramsOptional: !required.includes("params") }];
  }));
}

/**
 * zod's `.readonly()` says the parsed value is frozen in memory. JSON Schema's `readOnly` says a
 * client must not send the property. They are different facts, and a generator that reads
 * `readOnly` makes a required key optional, so the document leaves it out.
 */
function dropReadOnly(ctx: { readonly zodSchema: z.core.$ZodType; readonly jsonSchema: z.core.JSONSchema.BaseSchema }): void {
  if (ctx.zodSchema instanceof z.core.$ZodReadonly) delete ctx.jsonSchema.readOnly;
}

/** The JSON Schema of every method, or the reasons it cannot be written. */
export function exportProtocol(): Exported {
  const root = protocolRoot();
  const probe: unknown = z.toJSONSchema(root, {
    target: "draft-2020-12",
    io: "input",
    reused: "ref",
    unrepresentable: "any",
    override: dropReadOnly,
  });
  // zod hands each custom to the override twice, bare and then with its meta merged in: a custom
  // states its shape when any of its passes carries a type.
  const customs = new Map<string, boolean>();
  const schema = z.toJSONSchema(root, {
    target: "draft-2020-12",
    io: "input",
    reused: "inline",
    unrepresentable: "any",
    override: (ctx) => {
      dropReadOnly(ctx);
      // A .required() key over an optional schema: JSON Schema states the inner schema alone, and
      // zod reports the absent key as "nonoptional", not as the inner schema's type.
      if (ctx.zodSchema instanceof z.core.$ZodNonOptional && ctx.zodSchema._zod.def.innerType._zod.optin === "optional") {
        ctx.jsonSchema["x-orch-nonoptional"] = true;
      }
      if (ctx.zodSchema._zod.def.type !== "custom") return;
      const path = ctx.path.join(".");
      customs.set(path, customs.get(path) === true || ctx.jsonSchema.type !== undefined);
    },
  });
  const probeDefs = isRecord(probe) && isRecord(probe.$defs) ? probe.$defs : {};
  const methodSchemas = section(isRecord(probe) ? probe.properties : undefined, "methods");
  const problems = [
    ...routeProblems(methodSchemas, probeDefs),
    ...descriptionProblems(schema),
    ...generatedNameClashes(schema),
    ...unnamedShapes(probe),
    ...unnamedArms(schema),
    ...repeatedEnums(probe),
    ...copiedShapes(probe),
    ...[...customs].filter(([, typed]) => !typed)
      .map(([path]) => `a z.custom at ${path} states no JSON shape: give it .meta({ id, type, ... })`),
  ];
  if (problems.length > 0) return { problems };
  const documentProperties: unknown = schema.properties;
  const document = openApiDocument({
    methods: section(documentProperties, "methods"),
    streams: section(documentProperties, "streams"),
    defs: schema.$defs ?? {},
    routes: ROUTES,
    version: packageJson.version,
    tcpPort: SETTINGS_DEFAULTS.daemon.tcp_port,
    extensions: {
      "x-orch-constants": { orchHome: ORCH_HOME, daemonFiles: DAEMON_FILES, contentTypes: CONTENT_TYPES, settingsFiles: { global: SETTINGS_FILE }, network: { loopbackHost: LOOPBACK_HOST }, storeFiles: { database: STORE_FILE }, http: { callerHeader: CALLER_HEADER }, launch: { env: LAUNCH_ENV }, env: { worker: WORKER_ENV, heldLocks: HELD_LOCKS_ENV, readOnly: READ_ONLY_ENV, outDir: OUT_DIR_ENV }, settingsKeys: { writableSettings: WRITABLE_SETTINGS_KEY, appendSystemPrompt: APPEND_SYSTEM_KEY, signer: GRANT_SIGNER_KEY }, agentId: { pattern: AGENT_ID_PATTERN.source }, presenceFiles: { schema: String(PRESENCE_SCHEMA), statusLog: STATUS_LOG_FILE, results: RESULTS_FILE, outcomes: OUTCOMES_FILE, scores: SCORES_FILE } },
      "x-orch-framing": SOCKET_FRAMING,
      "x-orch-host-link": HOST_LINK,
      "x-orch-errors": { statusByCode: STATUS_BY_CODE, methodsByCode: METHOD_ERROR_CODES },
      "x-orch-settings-defaults": SETTINGS_DEFAULTS,
      "x-orch-session-env": harnessSessionEnvs().map(({ id, marker, sessionId, sessionPid }) => ({ harness: id, marker: marker ?? "", sessionId: sessionId ?? "", sessionPid: sessionPid ?? "" })),
      "x-orch-methods": lineSchemas(section(documentProperties, "methods"), isRecord(schema.$defs) ? schema.$defs : {}),
      "x-orch-checks": Object.values(SCHEMA_CHECKS),
      "x-orch-cli": { commands: cliCommands(), globalFlags: z.array(FLAG_SPEC).parse(GLOBAL_FLAGS), exitCodes: Object.values(EXIT_CODES), outputs: section(documentProperties, "outputs") },
    },
  });
  const snakeCaseProblems = snakeCasePropertyProblems(document);
  if (snakeCaseProblems.length > 0) return { problems: snakeCaseProblems };
  return { text: `${JSON.stringify(document, null, 2)}\n` };
}

if (import.meta.main) emit("protocol", { path: target, name: "protocol/openapi.json", source: "src/protocol/" }, exportProtocol());
