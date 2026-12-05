/** Facts read off the source text: what runtime code calls and imports. */
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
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

export function sourceFacts(packageRoot: string): string {
  const runtime = RUNTIME_DIRS.flatMap((dir) => sourceFiles(join(packageRoot, dir))).sort();
  return bendDef(
    "Rule 6: every use of a Bun API or a bun: module in src/ and extensions/.",
    "bun_api_uses", "List<String>",
    bendList(uses(packageRoot, runtime, BUN_API).map(bendString)),
  );
}
