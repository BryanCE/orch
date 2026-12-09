#!/usr/bin/env bun
/**
 * Writes orch's RPC methods and lines to protocol/rpc.schema.json, as JSON Schema read off the
 * zod tables in src/daemon/client/protocol.ts and src/protocol/lines.ts. zod stays the one
 * source; the JSON file is the contract another language generates its types from
 * (packages/orch-go reads it).
 *
 * `bun run protocol` writes the file. `bun run check:protocol` fails when the file is not what
 * the tables say now.
 *
 * Every method gets `params` and `result`. `params` is null for a method that takes none. A
 * schema with `.meta({ id })` lands in `$defs` under that name; every other schema is inlined
 * where it is used. A `z.custom` states its JSON shape in its meta, or the export fails.
 */
import { readFileSync, writeFileSync, mkdirSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { z } from "zod";
import { RPC_PARAMS, RPC_RESULTS, isRpcMethod, type RpcMethod } from "../../src/daemon/client/protocol.ts";
import { ERROR_LINE, REPLY_LINE, RPC_ERROR_CODE, SERVER_LINE } from "../../src/protocol/lines.ts";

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

/** The JSON Schema of every method, or the reasons it cannot be written. */
function exportProtocol(): { text: string } | { problems: string[] } {
  // zod hands each custom to the override twice, bare and then with its meta merged in: a custom
  // states its shape when any of its passes carries a type.
  const customs = new Map<string, boolean>();
  const schema = z.toJSONSchema(z.object({
    methods: methodsSchema(),
    lines: z.object({ reply: REPLY_LINE, error: ERROR_LINE, server: SERVER_LINE }),
  }), {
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
  const problems = [...customs].filter(([, typed]) => !typed)
    .map(([path]) => `a z.custom at ${path} states no JSON shape: give it .meta({ id, type, ... })`);
  if (problems.length > 0) return { problems };
  const methods: Record<string, unknown> = {};
  const documentProperties = schema.properties ?? {};
  const methodProperties = typeof documentProperties.methods === "object" && documentProperties.methods !== null
    ? documentProperties.methods.properties
    : undefined;
  const properties = typeof methodProperties === "object" && methodProperties !== null
    ? methodProperties
    : {};
  for (const method of Object.keys(properties)) {
    if (!isRpcMethod(method)) throw new Error(`not a method: ${method}`);
    methods[method satisfies RpcMethod] = properties[method];
  }
  const document = {
    $schema: "https://json-schema.org/draft/2020-12/schema",
    title: "orch RPC protocol",
    description: "Written by scripts/protocol/export.ts from src/daemon/client/protocol.ts and src/protocol/lines.ts. Do not edit.",
    errorCodes: RPC_ERROR_CODE.options,
    methods,
    lines: documentProperties.lines,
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
    console.error("protocol: protocol/rpc.schema.json does not match src/daemon/client/protocol.ts; run `bun run protocol`");
    process.exit(1);
  }
} else {
  mkdirSync(dirname(target), { recursive: true });
  writeFileSync(target, exported.text);
  console.log(`protocol: wrote ${target}`);
}
