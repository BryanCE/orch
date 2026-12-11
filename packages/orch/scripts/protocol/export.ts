#!/usr/bin/env bun
/**
 * Writes orch's RPC methods and lines to protocol/rpc.schema.json, as JSON Schema read off the
 * zod tables in src/protocol/methods.ts and src/protocol/lines.ts. zod stays the one
 * source; the JSON file is the contract another language generates its types from
 * (packages/orch-go reads it).
 *
 * `bun run protocol` writes the file. `bun run check:protocol` fails when the file is not what
 * the tables say now.
 *
 * Every method gets `params` and `result`. `params` is null for a method that takes none. A
 * schema with `.meta({ id })` lands in `$defs` under that name. A schema used at two places must
 * carry `.meta({ id })`. A `z.custom` states its JSON shape in its meta, or the export fails.
 * src/protocol/ is the source of lines, discovery and constants.
 */
import { readFileSync, writeFileSync, mkdirSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { z } from "zod";
import { RPC_PARAMS, RPC_RESULTS, isRpcMethod } from "../../src/protocol/methods.ts";
import { isRecord } from "../../src/json.ts";
import { ERROR_LINE, REPLY_LINE, REQUEST_LINE, SERVER_LINE } from "../../src/protocol/lines.ts";
import { DAEMON_FILES, DAEMON_PORT, DAEMON_REGISTRATION, LOCK_RECORD, ORCH_HOME } from "../../src/protocol/discovery.ts";
import { CONTENT_TYPES, HTTP_PATHS } from "../../src/protocol/http.ts";

const packageRoot = resolve(import.meta.dirname, "..", "..");
const target = join(packageRoot, "protocol", "rpc.schema.json");

/** Every method's params, null when it takes none, and its result, as one zod object, so the
 *  export shares one `$defs` across them. */
function methodsSchema(): z.ZodObject {
  const shape: Record<string, z.ZodType> = {};
  for (const method of Object.keys(RPC_PARAMS)) {
    if (!isRpcMethod(method)) throw new Error(`not a method: ${method}`);
    const params: z.ZodType = RPC_PARAMS[method];
    const result: z.ZodType = RPC_RESULTS[method];
    shape[method] = params instanceof z.ZodUndefined ? z.object({ params: z.null(), result }) : z.object({ params, result });
  }
  return z.object(shape);
}

/** Assemble the shared protocol root once for validation and export. */
function protocolRoot(): z.ZodObject {
  return z.object({
    methods: methodsSchema(),
    lines: z.object({ reply: REPLY_LINE, error: ERROR_LINE, request: REQUEST_LINE, server: SERVER_LINE }),
    discovery: z.object({ registration: DAEMON_REGISTRATION, lock: LOCK_RECORD, port: DAEMON_PORT }),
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

/** The JSON Schema of every method, or the reasons it cannot be written. */
function exportProtocol(): { text: string } | { problems: string[] } {
  const root = protocolRoot();
  const probe: unknown = z.toJSONSchema(root, {
    target: "draft-2020-12",
    io: "input",
    reused: "ref",
    unrepresentable: "any",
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
      if (ctx.zodSchema._zod.def.type !== "custom") return;
      const path = ctx.path.join(".");
      customs.set(path, customs.get(path) === true || ctx.jsonSchema.type !== undefined);
    },
  });
  const problems = [
    ...unnamedShapes(probe),
    ...repeatedEnums(probe),
    ...copiedShapes(probe),
    ...[...customs].filter(([, typed]) => !typed)
      .map(([path]) => `a z.custom at ${path} states no JSON shape: give it .meta({ id, type, ... })`),
  ];
  if (problems.length > 0) return { problems };
  const documentProperties: unknown = schema.properties;
  const document = {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    title: "orch RPC protocol",
    description: "Written by scripts/protocol/export.ts from the zod schemas in src/protocol/. Do not edit.",
    constants: { orchHome: ORCH_HOME, daemonFiles: DAEMON_FILES, httpPaths: HTTP_PATHS, contentTypes: CONTENT_TYPES },
    methods: section(documentProperties, "methods"),
    lines: section(documentProperties, "lines"),
    discovery: section(documentProperties, "discovery"),
    $defs: schema.$defs ?? {},
  };
  return { text: `${JSON.stringify(document, null, 2)}\n` };
}

function readCurrent(): string | null {
  try {
    return readFileSync(target, "utf8");
  } catch {
    return null;
  }
}

const exported = exportProtocol();
if ("problems" in exported) {
  for (const problem of exported.problems) console.error(`protocol: ${problem}`);
  process.exit(1);
}
if (process.argv.includes("--check")) {
  if (readCurrent() !== exported.text) {
    console.error("protocol: protocol/rpc.schema.json does not match src/protocol/; run `bun run protocol`");
    process.exit(1);
  }
} else {
  mkdirSync(dirname(target), { recursive: true });
  writeFileSync(target, exported.text);
  console.log(`protocol: wrote ${target}`);
}
