import type { Machine } from "./machine.ts";
import { accessSync, chmodSync, constants, cpSync, existsSync, linkSync, mkdirSync, readFileSync, realpathSync, statSync, symlinkSync, unlinkSync, writeFileSync } from "node:fs";
import { randomBytes } from "node:crypto";
import { delimiter, dirname, join, posix, win32 } from "node:path";
import { fileURLToPath } from "node:url";
import { hostOs } from "./host.ts";
import { homeDir } from "./shared/home.ts";
import { isRecord } from "./json.ts";
import { PRIVATE_FILE_MODE, PRIVATE_DIR_MODE } from "./units.ts";

/** Mask of permission bits in a file mode. */
const MODE_BITS_MASK = 0o777;

export const ARROW = "→";

/** The trimmed, non-empty parts of a comma-separated list. */
export function commaList(text: string): string[] {
  return text.split(",").map((part) => part.trim()).filter(Boolean);
}

/** Link dest to src, or copy src there when the OS refuses the link: Windows refuses a symlink to an
 *  account without Developer Mode. */
export function linkOrCopy(src: string, dest: string): "link" | "copy" {
  try {
    symlinkSync(src, dest);
    return "link";
  } catch {
    cpSync(src, dest, { recursive: true });
    return "copy";
  }
}

/** A tool's config folder: the tool's own env override, else its default under the home folder. */
export function toolDir(getenv: Machine["getenv"], envVar: string, ...underHome: string[]): string {
  const override = getenv(envVar);
  if (override) return override;
  return join(homeDir(getenv), ...underHome);
}

/** A directory whose manifest declares the `orch` bin: orch's own package, not a harness's. */
function holdsOrchManifest(dir: string): boolean {
  const file = join(dir, "package.json");
  if (!existsSync(file)) return false;
  const manifest: unknown = JSON.parse(readFileSync(file, "utf8"));
  return isRecord(manifest) && isRecord(manifest.bin) && typeof manifest.bin.orch === "string";
}

/** The nearest orch package directory above a file, or null when no orch package holds it. */
export function orchRootAbove(file: string): string | null {
  let dir = dirname(file);
  for (let i = 0; i < 16; i++) {
    if (holdsOrchManifest(dir)) return dir;
    const parent = dirname(dir);
    if (parent === dir) return null;
    dir = parent;
  }
  return null;
}

/** The orch package this file is installed in, or null for a bundle copied out of it. Read once:
 *  a file does not move while the process runs. */
let ownRoot: string | null | undefined;
function rootAboveThisFile(): string | null {
  if (ownRoot === undefined) ownRoot = orchRootAbove(realpathSync(fileURLToPath(import.meta.url)));
  return ownRoot;
}

/** The installed package directory, above this file's real path. */
export function packageRoot(): string {
  const own = rootAboveThisFile();
  if (own === null) throw new Error(`packageRoot: no orch package.json above ${fileURLToPath(import.meta.url)}`);
  return own;
}

/** The orch package a client reaches: the one above this file, or for a bundle copied into a
 *  harness's extension dir (`setup --copy`), which has no orch above it, the one the `orch` on
 *  PATH belongs to. */
export function installedRoot(getenv: Machine["getenv"]): string {
  const own = rootAboveThisFile();
  if (own !== null) return own;
  const bin = binaryPath("orch", getenv);
  const onPath = bin === null ? null : orchRootAbove(realpathSync(bin));
  if (onPath === null) throw new Error(`no orch package.json above ${fileURLToPath(import.meta.url)} or the orch on PATH`);
  return onPath;
}

/** The installed orch entrypoint; its shebang names the declared runtime. */
export function orchEntrypoint(): string {
  return join(packageRoot(), "dist", "bin", "orch.js");
}

export interface PackageManifest {
  readonly name: string;
  readonly version: string;
}

/** The installed package's published name and version, read from its manifest. */
export function packageManifest(): PackageManifest {
  const file = join(packageRoot(), "package.json");
  const parsed = readJsonFile(file);
  if (!isRecord(parsed) || typeof parsed.name !== "string" || typeof parsed.version !== "string") {
    throw new Error(`${file} names no package: the install is broken`);
  }
  return { name: parsed.name, version: parsed.version };
}

/** The command that puts a missing shipped file back: a fresh install of this package. */
export function reinstallCommand(): string {
  return `npm install -g ${packageManifest().name}`;
}

/**
 * Absolute path of an executable named `bin` on PATH, or null when absent
 * (node-compatible). Callers that write a command into a THIRD-PARTY config file
 * should prefer this over the bare name: the tool spawning that command (a harness)
 * may run with a different PATH than orch did — version managers (nvm,
 * fnm, volta, asdf) and Windows-vs-WSL shells routinely differ — so a bare name
 * can resolve to a different binary, or to none at all.
 */
/** Single-quote one value for a POSIX sh command string. */
export function shellQuote(value: string): string {
  return `'${value.replaceAll("'", "'\\''")}'`;
}

/** One POSIX shell line running `argv`, every element quoted. */
export function shellLine(argv: readonly string[]): string {
  return argv.map(shellQuote).join(" ");
}

/** Every executable named `bin` on PATH, in the order a shell tries them. */
export function binaryPaths(bin: string, getenv: Machine["getenv"]): string[] {
  const dirs = (getenv("PATH") ?? "").split(delimiter).filter(Boolean);
  const exts = hostOs() === "windows" ? (getenv("PATHEXT") ?? ".EXE;.CMD;.BAT").split(";") : [""];
  return dirs.flatMap((dir) => exts.flatMap((ext) => {
    const candidate = join(dir, bin + ext);
    try {
      accessSync(candidate, constants.X_OK);
      return [candidate];
    } catch {
      return [];
    }
  }));
}

/** The executable named `bin` a shell runs, or null when PATH holds none. */
export function binaryPath(bin: string, getenv: Machine["getenv"]): string | null {
  return binaryPaths(bin, getenv)[0] ?? null;
}

/** The real path and modified time of `bin` on PATH, or null when absent. An update or a
 *  reinstall changes it, so it stands in for the version without running the binary. */
export function binaryStamp(bin: string, getenv: Machine["getenv"]): string | null {
  const found = binaryPath(bin, getenv);
  if (!found) return null;
  const real = realpathSync(found);
  return `${real}@${statSync(real).mtimeMs}`;
}

/** True when an executable named `bin` is found on PATH (node-compatible). */
export function binaryOnPath(bin: string, getenv: Machine["getenv"]): boolean {
  return binaryPath(bin, getenv) !== null;
}

export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

export function collapse(value: string): string {
  return String(value ?? "").replace(/\s+/g, " ").trim();
}

/** Read a Node syscall error code only when the thrown value actually carries a string code. */
export function errnoCode(value: unknown): string | undefined {
  if (typeof value !== "object" || value === null || !("code" in value)) return undefined;
  return typeof value.code === "string" ? value.code : undefined;
}

/** True when `path` is a directory now; false when it is missing or anything else. */
export function isDirectory(path: string): boolean {
  try {
    return statSync(path).isDirectory();
  } catch {
    return false;
  }
}

/** The message plus its traceback, for logs a human reads after the fact. */
export function errorTrace(error: unknown): string {
  return error instanceof Error ? error.stack ?? error.message : String(error);
}

/**
 * True for a plain object — a JSON record, not an array.
 *
 * Arrays are excluded deliberately: `typeof [] === "object"`, so a check that
 * only tests for object-and-not-null accepts `[]` as a record and hands callers
 * an array they will then index by string key.
 *
 * Imported by the harness shims too. This module is node built-ins only, so it
 * is safe to pull into the standalone harness bundles (Rule 6 constrains
 * which APIs runtime code may call, not whether it may import orch core).
 */
export { isRecord } from "./json.ts";

export function valueAtPath(root: unknown, path: readonly PropertyKey[]): unknown {
  let cursor: unknown = root;
  for (const step of path) {
    if (cursor === null || typeof cursor !== "object") return undefined;
    cursor = Object.getOwnPropertyDescriptor(cursor, step)?.value;
  }
  return cursor;
}

export function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

/** Drop a read that failed from the map that holds it, unless a newer entry took its key. */
export function forgetFailedRead<Key, Entry>(held: Map<Key, Entry>, key: Key, entry: Entry, read: Promise<unknown>): void {
  read.catch(() => {
    if (held.get(key) === entry) held.delete(key);
  });
}

/** The bytes of the one Int32 cell `sleepSync` waits on. */
const WAIT_CELL_BYTES = 4;

/** Block this thread for `ms`, with no runtime dependency: for a synchronous caller, such as a retry around execFileSync. */
export function sleepSync(ms: number): void {
  Atomics.wait(new Int32Array(new SharedArrayBuffer(WAIT_CELL_BYTES)), 0, 0, ms);
}

/** Run `work` over every item with at most `limit` in flight; results keep item order. */
export async function mapWithLimit<T, R>(items: readonly T[], limit: number, work: (item: T) => Promise<R>): Promise<R[]> {
  if (limit <= 0) throw new RangeError("limit must be positive");
  const results: R[] = [];
  const queue = items.entries();
  const worker = async (): Promise<void> => {
    for (const [index, item] of queue) results[index] = await work(item);
  };
  const workers = Array.from({ length: Math.min(limit, items.length) }, worker);
  await Promise.all(workers);
  return results;
}

export function isUnknownArray(value: unknown): value is unknown[] {
  return Array.isArray(value);
}

/** The entries of `source` whose values are defined, as the string map a process starts with. */
export function definedEnv(source: Readonly<Record<string, string | undefined>>): Record<string, string> {
  return Object.fromEntries(Object.entries(source).filter((entry): entry is [string, string] => entry[1] !== undefined));
}

/** A string field, or undefined when absent or the wrong type. */
export function optionalString(value: unknown): string | undefined {
  return typeof value === "string" ? value : undefined;
}

/** A count and its noun, pluralized with a trailing "s" unless the count is one. */
export function countOf(count: number, noun: string): string {
  return `${count} ${noun}${count === 1 ? "" : "s"}`;
}

/** Parse a JSON file, or undefined when it is absent or unparseable. */
export function readJsonFile(file: string): unknown {
  try {
    const parsed: unknown = JSON.parse(readFileSync(file, "utf8"));
    return parsed;
  } catch {
    return undefined;
  }
}

/**
 * The project this process acts for: the spawner's stamp, else the working dir.
 * Spawners hand ORCH_PROJECT down so a worker in a worktree (or any other
 * launch dir) still carries its fleet's project identity, and every presence
 * scope (peer discovery, HUD) walls on it — one machine runs many projects,
 * and only same-project agents are one fleet.
 */
export function projectRoot(getenv: Machine["getenv"]): string {
  return getenv("ORCH_PROJECT") ?? process.cwd();
}

/** Fields after the command name in /proc/<pid>/stat, or undefined where there is no such file. */
export function linuxStatFields(pid: number): string[] | undefined {
  try {
    const stat = readFileSync(`/proc/${pid}/stat`, "utf8");
    const closingParen = stat.lastIndexOf(")");
    if (closingParen < 0) return undefined;
    return stat.slice(closingParen + 2).trim().split(/\s+/);
  } catch {
    return undefined;
  }
}

/**
 * True when a process with this pid exists and has not exited. A zombie has exited: it keeps its
 * pid until its parent reaps it.
 *
 * `pid <= 0` is rejected rather than passed through: on POSIX `process.kill(0)`
 * targets the caller's own process group and a negative pid targets the group
 * with that id, so a bad pid would report a bogus "alive" for something that is
 * not the process asked about.
 */
export function pidAlive(pid: number): boolean {
  if (!Number.isInteger(pid) || pid <= 0) return false;
  try {
    process.kill(pid, 0);
  } catch (error: unknown) {
    // EPERM means the process exists but belongs to another user.
    return errnoCode(error) === "EPERM";
  }
  return linuxStatFields(pid)?.[0] !== "Z";
}

/**
 * Create a directory orch owns, private to this uid, and tighten it if it is not.
 *
 * The credential is the `0600` token file in `$ORCH_DIR` and SAME-UID IS THE
 * WHOLE TRUST BOUNDARY — peer credentials are rejected
 * outright, so the file modes are the only boundary there is. A plain
 * `mkdirSync(orchDir, { recursive: true })` takes the user's umask, which on a
 * default 022 is `0755`: the token stays unreadable, but every presence dir,
 * agent name, cwd and session path beside it is readable by any other account
 * on the machine.
 *
 * The chmod is not redundant with the `mode` option: `mkdirSync` applies mode
 * only when it CREATES, so a directory an earlier run left at `0755` would keep
 * it forever.
 */
/**
 * Create `path` with its content ALREADY IN IT, or report that it is taken.
 *
 * `writeFileSync(path, text, { flag: "wx" })` is open(O_CREAT|O_EXCL) followed by
 * write(2), and between those two syscalls the file EXISTS and is EMPTY. That
 * window is not theoretical: a reader racing a writer on this machine saw it on
 * 6.5% of reads, and it widens under load.
 *
 * Every caller is an exclusive LOCK whose waiter reads the file to decide whether
 * the holder is still alive — and an empty file parses as NO holder. The waiter
 * then deletes a live holder's lock and takes it: two `orch lock run` commands
 * overlapping, or the machine-wide daemon registration evicted so a second orchd
 * starts. `link(2)` is atomic and fails with EEXIST, so the record is complete
 * before the path exists at all.
 *
 * Returns false when something already holds `path`.
 */
export function createFileExclusively(path: string, content: string, mode = PRIVATE_FILE_MODE): boolean {
  // The staging name carries the pid and a random suffix so two acquirers racing
  // for the same lock never stage over each other.
  const staging = `${path}.${process.pid}.${randomBytes(6).toString("hex")}`;
  try {
    writeFileSync(staging, content, { encoding: "utf8", flag: "wx", mode });
    try {
      linkSync(staging, path);
      return true;
    } catch (error: unknown) {
      if (errnoCode(error) === "EEXIST") return false;
      throw error;
    }
  } finally {
    try {
      unlinkSync(staging);
    } catch (error: unknown) {
      if (errnoCode(error) !== "ENOENT") throw error;
    }
  }
}

/**
 * A session file path, or undefined when the harness handed back something that
 * is not one.
 *
 * The test is ABSOLUTE, on either convention. `path.isAbsolute` answers for the
 * convention THIS PROCESS runs on, and orch spans both sides of one machine — a
 * WSL daemon routinely reports for a Windows-side session — so on Linux
 * `path.isAbsolute("C:\\Users\\...")` is false and a host-local check drops
 * exactly the paths this exists to keep. `startsWith("/")` is the same mistake
 * spelled shorter; the win32 agent got no session tail, model or cost fallback
 * because of it.
 *
 * One decision, imported: it is made where a harness context is read (the
 * presence writer) and where a pane reports to its plexer, and those two must never
 * disagree about whether a given string is a path.
 */
export function sessionFilePath(value: unknown): string | undefined {
  if (typeof value !== "string" || value.length === 0) return undefined;
  return posix.isAbsolute(value) || win32.isAbsolute(value) ? value : undefined;
}

export function ensurePrivateDir(path: string): void {
  mkdirSync(path, { recursive: true, mode: PRIVATE_DIR_MODE });
  if ((statSync(path).mode & MODE_BITS_MASK) !== PRIVATE_DIR_MODE) chmodSync(path, PRIVATE_DIR_MODE);
}
