/** Facts read off the source text: what runtime code calls and imports, and what orch and garm
 *  say about each other. */
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { GRANT_KINDS } from "../../src/types/store.ts";
import { bendDef, bendList, bendString } from "./bend.ts";

/** Runtime code, held to Rule 6. */
const RUNTIME_DIRS = ["src", "extensions"];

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

export function sourceFacts(packageRoot: string): string[] {
  const runtime = RUNTIME_DIRS.flatMap((dir) => sourceFiles(join(packageRoot, dir))).sort();
  return [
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
