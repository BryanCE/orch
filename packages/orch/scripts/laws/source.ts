/** Facts read off the source text: what runtime code calls and imports, and what orch and garm
 *  say about each other. */
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join, relative as nativeRelative, resolve } from "node:path";
import { GRANT_KINDS } from "../../src/types/store.ts";
import { bendDef, bendList, bendString } from "./bend.ts";

/** Runtime code, held to Rule 6. */
const RUNTIME_DIRS = ["src", "extensions"];

/** A path from `root` with `/` separators on every OS, so a fact reads the same on Windows. */
function relative(root: string, file: string): string {
  return nativeRelative(root, file).replaceAll("\\", "/");
}

function sourceFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true, recursive: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith(".ts"))
    .map((entry) => join(entry.parentPath, entry.name));
}

/** The text with every comment blanked to spaces, so a comment that names a banned call is not a
 *  use of it, and every line keeps its number. String and template literals stay. */
export function withoutComments(text: string): string {
  let out = "";
  let i = 0;
  while (i < text.length) {
    const two = text.slice(i, i + 2);
    if (two === "//") {
      const end = text.indexOf("\n", i);
      const stop = end === -1 ? text.length : end;
      out += " ".repeat(stop - i);
      i = stop;
    } else if (two === "/*") {
      const end = text.indexOf("*/", i + 2);
      const stop = end === -1 ? text.length : end + 2;
      out += text.slice(i, stop).replace(/[^\n]/g, " ");
      i = stop;
    } else if (text[i] === "\"" || text[i] === "'" || text[i] === "`") {
      const stop = literalEnd(text, i);
      out += text.slice(i, stop);
      i = stop;
    } else {
      out += text[i];
      i += 1;
    }
  }
  return out;
}

/** The index just past the string or template literal that opens at `start`. */
function literalEnd(text: string, start: number): number {
  const quote = text[start];
  let i = start + 1;
  while (i < text.length && text[i] !== quote) {
    if (text[i] === "\\") i += 1;
    else if (quote !== "`" && text[i] === "\n") return i;
    i += 1;
  }
  return i + 1;
}

/** Every `path:line` in `files` whose code, comments aside, matches `pattern`. */
function uses(root: string, files: readonly string[], pattern: RegExp): string[] {
  const found: string[] = [];
  for (const file of files) {
    const lines = withoutComments(readFileSync(file, "utf8")).split("\n");
    lines.forEach((line, index) => {
      if (pattern.test(line)) found.push(`${relative(root, file)}:${index + 1}`);
    });
  }
  return found;
}

/** A `Bun.*` API, or a `bun:*` module named in an import. */
const BUN_API = /\bBun\.[A-Za-z]|["']bun:[a-z]+["']/;

/** The ways to reach garm: a Guard, and its binary. Which src/ files call each is fixed by laws/LAWS.bend, so a new caller is a change to the law, not a quiet bypass. */
const GRANT_WRITERS = ["guardOf", "guardFor", "garmBinary"];

/** The modules that define them. */
const GRANT_STORE = ["src/grants/registry.ts", "src/grants/garm/binary.ts"];

/** Every `writer: file` pair in src/ outside the store modules, sorted. */
function grantWriterCalls(root: string, files: readonly string[]): string[] {
  const pairs = new Set<string>();
  for (const file of files) {
    const path = relative(root, file);
    if (GRANT_STORE.includes(path)) continue;
    const code = withoutComments(readFileSync(file, "utf8"));
    for (const writer of GRANT_WRITERS) if (new RegExp(`\\b${writer}\\(`).test(code)) pairs.add(`${writer}: ${path}`);
  }
  return [...pairs].sort();
}

/** garm's own files: its code, tests, examples, laws and docs. Its generated facts are left out:
 *  they hold whatever the code answered. */
function garmFiles(garmRoot: string): string[] {
  const walked = ["src", "tests", "examples", "laws"].flatMap((dir) => readdirSync(join(garmRoot, dir), { withFileTypes: true, recursive: true })
    .filter((entry) => entry.isFile() && /\.(rs|bend)$/.test(entry.name) && !entry.name.endsWith("Facts.bend"))
    .map((entry) => join(entry.parentPath, entry.name)));
  const top = ["Cargo.toml", "package.json", "README.md", "PROTOCOL.md"].map((name) => join(garmRoot, name)).filter((file) => existsSync(file));
  return [...walked, ...top].sort();
}

/** orch's own action kinds: garm's are its own business. */
const ORCH_KINDS = GRANT_KINDS.filter((kind) => !kind.startsWith("garm."));

/** Every `path:line` of garm that names orch or one of orch's action kinds, comments included:
 *  garm knows no client, so a doc line that names one is a coupling too. */
function clientMentions(garmRoot: string): string[] {
  const found: string[] = [];
  for (const file of garmFiles(garmRoot)) {
    readFileSync(file, "utf8").split("\n").forEach((line, index) => {
      if (/\borch/i.test(line) || ORCH_KINDS.some((kind) => line.includes(kind))) found.push(`${relative(garmRoot, file)}:${index + 1}`);
    });
  }
  return found;
}

/** What orch knows of garm's insides, as `what: where`. Its folder variable is the one thing orch
 *  sets; garm's files, its package path and a dependency on it are never orch's. */
const GARM_INSIDES: readonly (readonly [string, RegExp])[] = [
  ["GARM_DIR", /\bGARM_DIR\b/],
  ["its history file", /history\.jsonl/],
  ["its sealed key file", /\.pin\.json/],
  ["its package", /packages\/garm|\.\.\/garm\//],
];

function garmInsides(root: string, files: readonly string[]): string[] {
  const found = new Set<string>();
  for (const file of files) {
    const code = withoutComments(readFileSync(file, "utf8"));
    for (const [what, pattern] of GARM_INSIDES) if (pattern.test(code)) found.add(`${what}: ${relative(root, file)}`);
  }
  const manifest: unknown = JSON.parse(readFileSync(join(root, "package.json"), "utf8"));
  const depends = typeof manifest === "object" && manifest !== null && ["dependencies", "devDependencies", "optionalDependencies"].some((field) => {
    const deps: unknown = Reflect.get(manifest, field);
    return typeof deps === "object" && deps !== null && Object.keys(deps).some((name) => name.includes("garm"));
  });
  if (depends) found.add("a dependency: package.json");
  return [...found].sort();
}

/** Every src/ file outside src/grants/garm/ that imports from it, sorted: garm is one grant
 *  adapter, reached only by the registry and the CLI's PIN prompt. */
function garmImporters(root: string, files: readonly string[]): string[] {
  const garmDir = join(root, "src", "grants", "garm");
  const found: string[] = [];
  for (const file of files) {
    if (file.startsWith(garmDir)) continue;
    const code = withoutComments(readFileSync(file, "utf8"));
    if (/from\s+["'][^"']*\/garm\/[^"']*["']/.test(code)) found.push(relative(root, file));
  }
  return found.sort();
}

/** A zod enum built from a named value list: `z.enum(AGENT_STATES)`. */
const ENUM_BUILD = /\bz\.enum\(\s*[A-Z][A-Z0-9_]*\s*\)/;

/** A type written beside its schema and checked against it one way: `X satisfies z.ZodType<T>`. */
const SCHEMA_PAIR = /\bsatisfies\s+z\.ZodType</;

/** The one module that builds each value list's zod enum. */
const ENUM_HOME = "src/protocol/enums.ts";

/** An `import` or `export ... from` that loads a module at runtime: not `import type`, and not
 *  a brace list whose every name is `type`. */
const VALUE_IMPORT = /^(?:import|export)\s+(?!type\b)([^;]*?)from\s+["'](\.[^"']+)["']/gm;
const TYPE_ONLY_LIST = /^\s*\{\s*(?:type\s+[^,}]+,?\s*)+\}\s*$/;

/** The modules `file` loads at runtime, among `known`. */
function valueImports(file: string, known: ReadonlySet<string>): string[] {
  const code = withoutComments(readFileSync(file, "utf8"));
  return [...code.matchAll(VALUE_IMPORT)]
    .filter((match) => !TYPE_ONLY_LIST.test(match[1] ?? ""))
    .map((match) => resolve(dirname(file), match[2] ?? ""))
    .filter((target) => known.has(target));
}

/** Every group of modules that load each other at runtime, each as its sorted paths joined by
 *  ` <-> `. A cycle starts a module before what it imports has finished: a `const` it reads is
 *  still uninitialised, and the process fails at load. */
function importCycles(root: string, files: readonly string[]): string[] {
  const known = new Set(files.map((file) => resolve(file)));
  const edges = new Map([...known].map((file) => [file, valueImports(file, known)]));
  const index = new Map<string, number>();
  const low = new Map<string, number>();
  const stack: string[] = [];
  const groups: string[][] = [];
  const visit = (file: string): void => {
    index.set(file, index.size);
    low.set(file, index.get(file) ?? 0);
    stack.push(file);
    for (const next of edges.get(file) ?? []) {
      if (!index.has(next)) visit(next);
      if (stack.includes(next)) low.set(file, Math.min(low.get(file) ?? 0, low.get(next) ?? 0, index.get(next) ?? 0));
    }
    if (low.get(file) !== index.get(file)) return;
    const group: string[] = [];
    for (let top = stack.pop(); top !== undefined; top = top === file ? undefined : stack.pop()) group.push(top);
    if (group.length > 1 || (edges.get(file) ?? []).includes(file)) groups.push(group);
  };
  for (const file of known) if (!index.has(file)) visit(file);
  return groups.map((group) => group.map((file) => relative(root, file)).sort().join(" <-> ")).sort();
}

/** A type that is its schema's type: `export type T = z.infer<typeof SCHEMA>`. */
const DERIVED_TYPE = /export type (\w+) = (?:Readonly<)?z\.(?:infer|output|input)</g;

/** Every `path:line` of a hand-written guard (`(x: unknown): x is T`) for a type a schema
 *  defines: the schema's `safeParse` is the one check of that shape. */
function schemaGuards(root: string, files: readonly string[]): string[] {
  const derived = new Set(files.flatMap((file) => [...readFileSync(file, "utf8").matchAll(DERIVED_TYPE)].map((match) => match[1] ?? "")));
  if (derived.size === 0) return [];
  const guard = new RegExp(`\\)\\s*:\\s*\\w+\\s+is\\s+(?:${[...derived].join("|")})\\b`);
  return uses(root, files, guard);
}

/** A schema's type: `export type T = z.infer<typeof S>`, with S captured. */
const SCHEMA_TYPE = /^export type (\w+) = (?:Readonly<)?z\.(?:infer|output|input)<typeof (\w+)>/gm;

/** Every `path:T` of a schema's type declared in a file other than its schema's: the type lives
 *  beside the schema, so a reader finds both in one place and imports one module. */
function schemaTypesAway(root: string, files: readonly string[]): string[] {
  return files.flatMap((file) => {
    const code = withoutComments(readFileSync(file, "utf8"));
    return [...code.matchAll(SCHEMA_TYPE)]
      .filter((match) => !new RegExp(`^(?:export )?const ${match[2]}\\b`, "m").test(code))
      .map((match) => `${relative(root, file)}:${match[1]}`);
  });
}

export function sourceFacts(packageRoot: string): string[] {
  const runtime = RUNTIME_DIRS.flatMap((dir) => sourceFiles(join(packageRoot, dir))).sort();
  return [
    bendDef(
      `Every zod enum built from a named value list outside ${ENUM_HOME}, as \`path:line\`.`,
      "enum_builds_outside_home", "List<String>",
      bendList(uses(packageRoot, runtime.filter((file) => relative(packageRoot, file) !== ENUM_HOME), ENUM_BUILD).map(bendString)),
    ),
    bendDef(
      "Every schema paired with a hand-written type by `satisfies z.ZodType<`, as `path:line`.",
      "schema_type_pairs", "List<String>",
      bendList(uses(packageRoot, runtime, SCHEMA_PAIR).map(bendString)),
    ),
    bendDef(
      "Every hand-written guard for a type a schema defines, as `path:line`.",
      "schema_guards", "List<String>",
      bendList(schemaGuards(packageRoot, runtime).map(bendString)),
    ),
    bendDef(
      "Every schema type declared away from its schema, as `path:Type`.",
      "schema_types_away", "List<String>",
      bendList(schemaTypesAway(packageRoot, runtime).map(bendString)),
    ),
    bendDef(
      "Every group of src/ and extensions/ modules that load each other at runtime.",
      "import_cycles", "List<String>",
      bendList(importCycles(packageRoot, runtime).map(bendString)),
    ),
    bendDef(
      "Rule 6: every use of a Bun API or a bun: module in src/ and extensions/.",
      "bun_api_uses", "List<String>",
      bendList(uses(packageRoot, runtime, BUN_API).map(bendString)),
    ),
    bendDef(
      "Every src/ file that calls a grant writer or mints a grant proof, as `writer: file`, sorted.",
      "grant_writer_calls", "List<String>",
      bendList(grantWriterCalls(packageRoot, sourceFiles(join(packageRoot, "src")).sort()).map(bendString)),
    ),
    bendDef(
      "Every line of garm that names orch or one of orch's action kinds, as `path:line`.",
      "garm_client_mentions", "List<String>",
      bendList(clientMentions(join(packageRoot, "..", "garm")).map(bendString)),
    ),
    bendDef(
      "Every src/ file outside src/grants/garm/ that imports from it, sorted.",
      "garm_importers", "List<String>",
      bendList(garmImporters(packageRoot, sourceFiles(join(packageRoot, "src")).sort()).map(bendString)),
    ),
    bendDef(
      "What orch's runtime code knows of garm's insides, as `what: file`, sorted.",
      "garm_insides", "List<String>",
      bendList(garmInsides(packageRoot, RUNTIME_DIRS.flatMap((dir) => sourceFiles(join(packageRoot, dir))).sort()).map(bendString)),
    ),
  ];
}
