import { z } from "zod";
import { RPC_PARAMS } from "../../../src/protocol/methods.ts";
import { parseRequest } from "../../../src/protocol/codec.ts";
import { call, printCalls, type ParityCall } from "../calls.ts";

/** The parity corpus of request validation. For every RPC method, in RPC_PARAMS order: one valid
 *  params value walked from the method's JSON Schema, the mutations of it the method's schema
 *  rejects, and the four fixed shapes. Each case is one `parseRequest` call, recorded for the Go
 *  schema package to check. A mutation the schema accepts is left out. */

type Obj = Record<string, unknown>;

/** Deeper than any schema the protocol holds. A schema that recurses through its first option fails here. */
const MAX_DEPTH = 64;

const UNKNOWN_KEY = "zz_unknown";
const WRONG_SHAPES: readonly unknown[] = [null, 7, "x", true, [], {}];
const STRING_EDGES: readonly unknown[] = ["", "   "];
const NUMBER_EDGES: readonly unknown[] = [0, -1, 1.5, 9007199254740992];
const CONST_WRONG = "zz_wrong";
const FIXED_PARAMS: readonly unknown[] = [null, "x", []];

type Edit = (object: Obj) => Obj;

function isObj(value: unknown): value is Obj {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isList(value: unknown): value is unknown[] {
  return Array.isArray(value);
}

function isNumber(value: unknown): value is number {
  return typeof value === "number";
}

function isString(value: unknown): value is string {
  return typeof value === "string";
}

/** The method's params schema as draft 2020-12 JSON Schema, with the root's `$defs` for its `$ref`s. */
function jsonSchemaOf(schema: z.ZodType): Obj {
  const json: unknown = z.toJSONSchema(schema, { target: "draft-2020-12", io: "input", unrepresentable: "any" });
  if (!isObj(json)) throw new Error("protocol corpus: a method's schema is not an object");
  return json;
}

/** Follows each `$ref` to its entry in the root's `$defs`. */
function resolve(root: Obj, schema: Obj): Obj {
  const ref = schema.$ref;
  if (!isString(ref)) return schema;
  const defs = root.$defs;
  const target = isObj(defs) ? defs[ref.replace("#/$defs/", "")] : undefined;
  if (!isObj(target)) throw new Error(`protocol corpus: unresolved ${ref}`);
  return resolve(root, target);
}

/** The first option of an `anyOf` or `oneOf`, when the schema has one. */
function firstOption(schema: Obj): Obj | undefined {
  for (const key of ["anyOf", "oneOf"]) {
    const options = schema[key];
    const first = isList(options) ? options[0] : undefined;
    if (isObj(first)) return first;
  }
  return undefined;
}

/** The schema a value of `schema` is built from: its `$ref` followed, and its first option taken when
 *  it names no type, const or enum of its own. */
function shape(root: Obj, schema: unknown): Obj | undefined {
  if (!isObj(schema)) return undefined;
  const resolved = resolve(root, schema);
  if (resolved.type !== undefined || "const" in resolved || isList(resolved.enum)) return resolved;
  const option = firstOption(resolved);
  return option === undefined ? resolved : shape(root, option);
}

/** The JSON type a schema names: its first type when it names a list of them. */
function typeOf(schema: Obj): string | undefined {
  const type = schema.type;
  if (isString(type)) return type;
  if (isList(type)) {
    const first = type[0];
    if (isString(first)) return first;
  }
  return undefined;
}

function propertiesOf(node: Obj | undefined): Obj {
  return node !== undefined && isObj(node.properties) ? node.properties : {};
}

function orNull(value: unknown): unknown {
  return value === undefined ? null : value;
}

/** A number is its lower bound plus one, or 1 when the schema gives no lower bound. */
function numberFrom(node: Obj): number {
  const bounds = [node.minimum, node.exclusiveMinimum].filter(isNumber);
  return bounds.length === 0 ? 1 : Math.max(...bounds) + 1;
}

/** An array holds its prefixItems, or one item of its items. */
function arrayFrom(root: Obj, node: Obj, depth: number): unknown[] {
  if (isList(node.prefixItems)) return node.prefixItems.map((item) => orNull(valid(root, item, depth + 1)));
  if (isObj(node.items)) return [orNull(valid(root, node.items, depth + 1))];
  return [];
}

/** An object holds its required properties only. A property whose value is absent is left out. */
function objectFrom(root: Obj, node: Obj, depth: number): Obj {
  const properties = propertiesOf(node);
  const required = isList(node.required) ? node.required.filter(isString) : [];
  const out: Obj = {};
  for (const key of required) {
    const value = valid(root, properties[key], depth + 1);
    if (value !== undefined) out[key] = value;
  }
  return out;
}

/** One valid value of a schema. undefined stands for a schema that takes no value, zod's z.undefined(). */
function valid(root: Obj, schema: unknown, depth: number): unknown {
  if (depth > MAX_DEPTH) throw new Error("protocol corpus: a schema recurses without ending");
  const node = shape(root, schema);
  if (node === undefined) return undefined;
  if ("const" in node) return node.const;
  if (isList(node.enum)) return node.enum[0];
  switch (typeOf(node)) {
    case "string":
      return "x";
    case "number":
    case "integer":
      return numberFrom(node);
    case "boolean":
      return true;
    case "null":
      return null;
    case "array":
      return arrayFrom(root, node, depth);
    case "object":
      return objectFrom(root, node, depth);
    default:
      return undefined;
  }
}

/** One parse of a request line. A params value of undefined leaves the line without a params key. */
function record(method: string, params: unknown): ParityCall {
  if (params === undefined) {
    return call("parseRequest", (name: string) => parseRequest(JSON.stringify({ id: 1, method: name })), method);
  }
  return call(
    "parseRequest",
    (name: string, value: unknown) => parseRequest(JSON.stringify({ id: 1, method: name, params: value })),
    method,
    params,
  );
}

/** Applies `edit` to the object at `path` in `whole`, copying each object on the way. */
function editAt(whole: Obj, path: readonly string[], edit: Edit): Obj {
  const [head, ...rest] = path;
  if (head === undefined) return edit(whole);
  const child = whole[head];
  if (!isObj(child)) throw new Error(`protocol corpus: no object at ${head}`);
  return { ...whole, [head]: editAt(child, rest, edit) };
}

function without(object: Obj, key: string): Obj {
  const copy: Obj = { ...object };
  delete copy[key];
  return copy;
}

/** The values a property is set to beyond the fixed wrong shapes: edges of its type, and a wrong
 *  const or enum value. */
function edgeValues(node: Obj | undefined): unknown[] {
  if (node === undefined) return [];
  const out: unknown[] = [];
  const type = typeOf(node);
  if (type === "string") out.push(...STRING_EDGES);
  if (type === "number" || type === "integer") out.push(...NUMBER_EDGES);
  if ("const" in node || isList(node.enum)) out.push(CONST_WRONG);
  return out;
}

/** The mutations of each property of one object, which sits at `path` in the whole value. */
function propertyCases(
  method: string,
  whole: Obj,
  path: readonly string[],
  container: Obj,
  root: Obj,
  accepts: (value: unknown) => boolean,
): ParityCall[] {
  const out: ParityCall[] = [];
  const schemas = propertiesOf(container);
  for (const key of Object.keys(schemas)) {
    out.push(record(method, editAt(whole, path, (object) => without(object, key))));
    for (const wrong of WRONG_SHAPES) {
      const mutated = editAt(whole, path, (object) => ({ ...object, [key]: wrong }));
      if (!accepts(mutated)) out.push(record(method, mutated));
    }
    for (const edge of edgeValues(shape(root, schemas[key]))) {
      out.push(record(method, editAt(whole, path, (object) => ({ ...object, [key]: edge }))));
    }
    out.push(record(method, editAt(whole, path, (object) => ({ ...object, [UNKNOWN_KEY]: true }))));
  }
  return out;
}

/** The mutations of the top-level object's properties, and of each property one level down. */
function mutations(method: string, whole: Obj, root: Obj, accepts: (value: unknown) => boolean): ParityCall[] {
  const top = shape(root, root);
  if (top === undefined) return [];
  const out = propertyCases(method, whole, [], top, root, accepts);
  const schemas = propertiesOf(top);
  for (const key of Object.keys(schemas)) {
    if (!isObj(whole[key])) continue;
    const nested = shape(root, schemas[key]);
    if (nested === undefined) continue;
    out.push(...propertyCases(method, whole, [key], nested, root, accepts));
  }
  return out;
}

function methodCases(method: string, schema: z.ZodType): ParityCall[] {
  const root = jsonSchemaOf(schema);
  const accepts = (value: unknown): boolean => schema.safeParse(value).success;
  const sample = valid(root, root, 0);
  const cases: ParityCall[] = [record(method, sample)];
  if (isObj(sample)) cases.push(...mutations(method, sample, root, accepts));
  for (const params of [undefined, ...FIXED_PARAMS]) cases.push(record(method, params));
  return cases;
}

const cases: ParityCall[] = [];
for (const [method, schema] of Object.entries(RPC_PARAMS)) {
  cases.push(...methodCases(method, schema));
}
printCalls(cases);
