#!/usr/bin/env bun
/**
 * check:parity: the TypeScript orch and its Go port in packages/orch-go stay one to one.
 *
 * `packages/orch-go/parity.tsv` pairs every TypeScript module of this package (`src/`, `bin/`, `extensions/`) with
 * the Go packages that port it. Columns, tab-separated:
 * - `ts`: the module, relative to packages/orch, or `-` for a Go package with no TypeScript module.
 * - `go`: where the port is, relative to packages/orch-go and space-separated: a Go package directory,
 *   or a `*.gen.go` file. `-` for a module that stays TypeScript only. A row that names a `*.gen.go`
 *   is outside this check: the file holds types that Go owns, or values that `apigen -check` holds. A package is the
 *   unit: Go names and lays out what is inside one as Go wants, and many modules may port into one
 *   package.
 * - `note`: why a row has a `-` side. Required there, free text elsewhere.
 *
 * It fails when:
 * 1. a TypeScript module or a Go package is in no row, or a row names something that does not exist;
 * 2. a pair has no Go test, in its Go packages, that runs a parity script importing
 *    the module;
 * 3. a parity script that no other parity script imports is run by no Go test.
 *
 * A pair is matched by behaviour, and this check only holds that the match is made: rule 2 says a
 * case file covers the module, `check:parity-cases` holds that file to what TypeScript prints, and
 * `go test` holds Go to the file. Nothing here records that someone looked.
 *
 * `packages/orch-go/parity-baseline.json` lists the failures of 2 and 3 that existed when the check
 * landed. It only shrinks: a failure not in it fails, and an entry the code no longer has fails
 * until it is deleted. Never add to it. `--prune` deletes the entries the code no longer has.
 */
import { existsSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { dirname, join, relative, resolve } from "node:path";
import { ratchet } from "./check-layers.ts";

const orchRoot = resolve(import.meta.dirname, "..");
const goRoot = resolve(orchRoot, "..", "orch-go");
const mapPath = join(goRoot, "parity.tsv");
const baselinePath = join(goRoot, "parity-baseline.json");
const HEADER = "ts\tgo\tnote";
const NONE = "-";

/** The TypeScript trees ported to Go, relative to packages/orch. */
const TS_ROOTS: readonly string[] = ["src", "bin", "extensions"];
/** The Go trees that port them, relative to packages/orch-go. */
const GO_ROOTS: readonly string[] = ["internal", "cmd"];
const PARITY_SCRIPTS = "scripts/parity";

export interface ParityRow {
  readonly ts: string | null;
  readonly go: readonly string[];
  readonly note: string;
}

function forward(path: string): string {
  return path.replace(/\\/g, "/");
}

function filesUnder(root: string, directory: string, keep: (name: string) => boolean): string[] {
  const absolute = join(root, directory);
  if (!existsSync(absolute)) return [];
  const files: string[] = [];
  for (const entry of readdirSync(absolute, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) files.push(...filesUnder(root, path, keep));
    else if (entry.isFile() && keep(entry.name)) files.push(forward(path));
  }
  return files;
}

const isGenerated = (file: string): boolean => file.endsWith(".gen.go");
const isGoSource = (name: string): boolean => name.endsWith(".go") && !name.endsWith("_test.go");

/** A file's text with CRLF read as LF, so a checkout on either side of WSL hashes the same. */
function text(path: string): string {
  return readFileSync(path, "utf8").replace(/\r\n/g, "\n");
}

/** A pair this check holds: both sides present, nothing generated. */
function isPair(row: ParityRow): row is ParityRow & { readonly ts: string } {
  return row.ts !== null && row.go.length > 0 && !row.go.some(isGenerated);
}

function cell(value: string): string | null {
  return value === NONE ? null : value;
}

export function parseMap(source: string): ParityRow[] {
  const lines = source.replace(/\r\n/g, "\n").split("\n").filter((line) => line !== "");
  if (lines[0] !== HEADER) throw new Error(`parity.tsv must start with the header "${HEADER.replace(/\t/g, "\\t")}"`);
  return lines.slice(1).map((line, index) => {
    const cells = line.split("\t");
    if (cells.length !== 3) throw new Error(`parity.tsv line ${index + 2}: ${cells.length} columns, want 3`);
    const [ts, go, note] = cells;
    const goCell = cell(go ?? NONE);
    return {
      ts: cell(ts ?? NONE),
      go: goCell === null ? [] : goCell.split(" ").filter((file) => file !== ""),
      note: note ?? "",
    };
  });
}

/** Failures of the map itself: rule 1 and the shape of each row. None of them is ever baselined. */
export function mapFailures(rows: readonly ParityRow[], tsFiles: readonly string[], goPackages: readonly string[]): string[] {
  const failures: string[] = [];
  const seenTs = new Set<string>();
  const seenGo = new Set<string>();
  for (const row of rows) {
    const name = row.ts ?? row.go.join(" ");
    if (row.ts === null && row.go.length === 0) failures.push("a row names neither a TypeScript module nor a Go package");
    if ((row.ts === null || row.go.length === 0) && row.note.trim() === "") failures.push(`${name}: a row with a "-" side says why in its note`);
    if (row.ts !== null) {
      if (seenTs.has(row.ts)) failures.push(`${row.ts}: in two rows`);
      seenTs.add(row.ts);
      if (!existsSync(join(orchRoot, row.ts))) failures.push(`${row.ts}: no such TypeScript module; delete or fix its row`);
    }
    for (const place of row.go) {
      const absolute = join(goRoot, place);
      const found = existsSync(absolute) && (isGenerated(place) ? statSync(absolute).isFile() : statSync(absolute).isDirectory());
      if (!found) failures.push(`${place}: no such Go ${isGenerated(place) ? "file" : "package"}; delete or fix the row of ${name}`);
      if (!isGenerated(place)) seenGo.add(place);
    }
  }
  for (const file of tsFiles) if (!seenTs.has(file)) failures.push(`${file}: in no row of parity.tsv. Port it to Go and add its row, or add it with go "-" and the reason it stays TypeScript only`);
  for (const directory of goPackages) if (!seenGo.has(directory)) failures.push(`${directory}: in no row of parity.tsv. Add it to the row of each TypeScript module it ports, or a row with ts "-" saying why it is Go only`);
  return failures;
}

/** The Go packages a row names, relative to packages/orch-go. */
function packagesOf(row: ParityRow): string[] {
  return row.go.filter((place) => !isGenerated(place));
}

function goFilesIn(directory: string, keep: (name: string) => boolean): string[] {
  const absolute = join(goRoot, directory);
  return readdirSync(absolute).filter((name) => keep(name) && statSync(join(absolute, name)).isFile()).map((name) => join(absolute, name));
}

const RELATIVE_IMPORT = /(?:\bfrom\s*|\bimport\s*\(?\s*)["'](\.{1,2}\/[^"']+)["']/g;

function resolveModule(from: string, specifier: string): string | null {
  const target = resolve(dirname(from), specifier.replace(/\.js$/, ".ts"));
  for (const candidate of [target, `${target}.ts`, join(target, "index.ts")]) {
    if (existsSync(candidate) && statSync(candidate).isFile()) return forward(relative(orchRoot, candidate));
  }
  return null;
}

/** Each parity script, package-relative, and the package modules it imports. */
function parityScripts(): Map<string, Set<string>> {
  const scripts = new Map<string, Set<string>>();
  for (const script of filesUnder(orchRoot, PARITY_SCRIPTS, (name) => name.endsWith(".ts"))) {
    const imports = new Set<string>();
    for (const match of text(join(orchRoot, script)).matchAll(RELATIVE_IMPORT)) {
      const resolved = resolveModule(join(orchRoot, script), match[1] ?? "");
      if (resolved !== null) imports.add(resolved);
    }
    scripts.set(script, imports);
  }
  return scripts;
}

/** The parity scripts the Go tests of one package name. */
function scriptsRunIn(directory: string): Set<string> {
  const run = new Set<string>();
  for (const file of goFilesIn(directory, (name) => name.endsWith("_test.go"))) {
    for (const match of text(file).matchAll(/"(scripts\/parity\/[^"]+\.ts)"/g)) run.add(match[1] ?? "");
  }
  return run;
}

const RUNTIME_EXPORT = /^export\s+(?!type\b|interface\b|declare\b)/m;

/** Whether a module exports no value: a file of types, or an entry point whose whole behaviour is the
 *  program it starts. It has no function for a case to call. Its Go file is held by the compiler and
 *  by the pairs that use what it declares. */
export function exportsNoValue(source: string): boolean {
  return !RUNTIME_EXPORT.test(source.replace(/\/\*[\s\S]*?\*\//g, ""));
}

/** Rules 2 and 3. */
export function parityTestFailures(rows: readonly ParityRow[], goTestDirs: readonly string[]): string[] {
  const failures: string[] = [];
  const scripts = parityScripts();
  const runAnywhere = new Set(goTestDirs.flatMap((directory) => [...scriptsRunIn(directory)]));
  for (const row of rows) {
    if (!isPair(row) || exportsNoValue(text(join(orchRoot, row.ts)))) continue;
    const run = packagesOf(row).flatMap((directory) => [...scriptsRunIn(directory)]);
    if (!run.some((script) => scripts.get(script)?.has(row.ts) === true)) failures.push(`${row.ts}: no parity test`);
  }
  const helpers = new Set([...scripts.values()].flatMap((imports) => [...imports]));
  for (const script of scripts.keys()) {
    if (!helpers.has(script) && !runAnywhere.has(script)) failures.push(`${script}: no Go test runs it`);
  }
  return failures;
}

function readBaseline(): string[] {
  if (!existsSync(baselinePath)) return [];
  const parsed: unknown = JSON.parse(readFileSync(baselinePath, "utf8"));
  if (!Array.isArray(parsed) || !parsed.every((entry) => typeof entry === "string")) {
    throw new Error("parity-baseline.json must be a JSON array of strings");
  }
  return parsed;
}

function main(): void {
  const args = process.argv.slice(2);
  const rows = parseMap(readFileSync(mapPath, "utf8"));
  const tsFiles = TS_ROOTS.flatMap((root) => filesUnder(orchRoot, root, (name) => name.endsWith(".ts")));
  const goPackages = [...new Set(GO_ROOTS.flatMap((root) => filesUnder(goRoot, root, (name) => isGoSource(name) && !isGenerated(name))).map((file) => forward(dirname(file))))];
  const hard = mapFailures(rows, tsFiles, goPackages);
  const goTestDirs = [...new Set(GO_ROOTS.flatMap((root) => filesUnder(goRoot, root, (name) => name.endsWith("_test.go"))).map((file) => forward(dirname(file))))];
  const current = parityTestFailures(rows, goTestDirs);
  const baseline = readBaseline();
  const { added, stale } = ratchet(current, baseline);
  if (args.includes("--prune") && stale.length > 0) {
    const gone = new Set(stale);
    writeFileSync(baselinePath, `${JSON.stringify(baseline.filter((line) => !gone.has(line)), null, 2)}\n`);
    console.log(`check:parity pruned ${stale.length} baseline entries the code no longer has`);
    stale.length = 0;
  }
  for (const line of hard) console.log(`check:parity FAIL ${line}`);
  for (const line of added) console.log(`check:parity FAIL ${line}`);
  for (const line of stale) console.log(`check:parity FAIL ${line}: fixed; delete it from parity-baseline.json (or run with --prune)`);
  if (added.length > 0) console.log("A change lands in TypeScript and Go together. Write the parity script and the Go test that runs it. Never add to the baseline.");
  if (hard.length > 0 || added.length > 0 || stale.length > 0) process.exit(1);
  const pairs = rows.filter(isPair).length;
  console.log(`check:parity ok: ${rows.length} rows, ${pairs} pairs, ${current.length} baseline entries left`);
}

if (import.meta.main) {
  try {
    main();
  } catch (error) {
    console.log(`check:parity FAIL ${error instanceof Error ? error.message : String(error)}`);
    process.exit(1);
  }
}
