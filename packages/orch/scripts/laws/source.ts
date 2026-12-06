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

/** The store's grant writers, and the one way to make a grant proof. Which src/ files call each is
 *  fixed by laws/LAWS.bend, so a new caller is a change to the law, not a quiet bypass. */
const GRANT_WRITERS = [
  "putGrantSigning", "approveGrantRequest", "approveSignedGrant", "denyGrantRequest", "issueGrantChallenge",
  "recordGrantRequest", "requestGrant", "spendGrant", "grantIsApproved", "mintGrantProof",
];

/** The store modules that define the writers. */
const GRANT_STORE = ["src/store/grant-rows.ts", "src/store/grant-signer-rows.ts"];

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
  ];
}
