#!/usr/bin/env bun
import { execFile } from "node:child_process";
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { cpus } from "node:os";
import { dirname, join, relative, resolve } from "node:path";
import { promisify } from "node:util";
import { hostOs } from "../src/host.ts";
import { HOST_OS_VALUES } from "../src/types/host.ts";
import { machineValues, machineValuesIn } from "./parity-machine.ts";

const execFileAsync = promisify(execFile);
/** The most one script may print: the request-validation corpus is the largest, tens of megabytes. */
const MAX_SCRIPT_OUTPUT_BYTES = 512 * 1024 * 1024;
const orchRoot = resolve(import.meta.dirname, "..");
const scriptsRoot = join(orchRoot, "scripts", "parity");
const casesRoot = join(orchRoot, "parity-cases");
/** How long one script may run before it counts as hung. PARITY_CASES_TIMEOUT_MS overrides it. */
const DEFAULT_SCRIPT_TIMEOUT_MS = 120_000;
const configuredTimeout = process.env.PARITY_CASES_TIMEOUT_MS;
const scriptTimeoutMs = configuredTimeout === undefined ? DEFAULT_SCRIPT_TIMEOUT_MS : Number(configuredTimeout);
if (!Number.isInteger(scriptTimeoutMs) || scriptTimeoutMs <= 0) {
  throw new Error("PARITY_CASES_TIMEOUT_MS must be a positive integer");
}
const configuredJobs = process.env.PARITY_CASES_JOBS;
const jobs = configuredJobs === undefined ? cpus().length : Number(configuredJobs);

if (!Number.isInteger(jobs) || jobs < 1) {
  throw new Error("PARITY_CASES_JOBS must be a positive integer");
}

function filesUnder(root: string, extension: string): string[] {
  if (!existsSync(root)) return [];
  const files: string[] = [];
  for (const entry of readdirSync(root, { withFileTypes: true })) {
    const path = join(root, entry.name);
    if (entry.isDirectory()) files.push(...filesUnder(path, extension));
    else if (entry.isFile() && entry.name.endsWith(extension)) files.push(path);
  }
  return files;
}

/** A script says this when what it prints is true only on this machine and at this moment: it reads
 *  the clock, the PATH or the home directory. It has no case file, and each port runs it. */
/** How a script of the kit refuses a run with no argument. */
const USAGE_MARK = "usage: bun";
const LIVE_MARK = "// parity: live";
export function casedScripts(): string[] {
  return filesUnder(scriptsRoot, ".ts")
    .filter((path) => {
      const text = readFileSync(path, "utf8");
      return text.includes("printCalls(") && !text.includes(LIVE_MARK) && !text.includes("process.argv");
    })
    .map((path) => relative(orchRoot, path).replace(/\\/g, "/"))
    .sort();
}

/** The base record: what a script prints on Linux. */
function casePath(script: string): string {
  return join(casesRoot, script.slice("scripts/parity/".length).replace(/\.ts$/, ".json"));
}

/** The record of this OS, beside the base record, kept only where this OS prints something else. */
function osCasePath(script: string): string | null {
  const os = hostOs();
  return os === "linux" ? null : casePath(script).replace(/\.json$/, `.${os}.json`);
}

/** The record a script is held to on this OS: its own record where one exists, else the base record. */
function recordPath(script: string): string {
  const own = osCasePath(script);
  return own !== null && existsSync(own) ? own : casePath(script);
}

/** Write what a script printed: the base record on Linux, else this OS's record where it differs from the base. */
function writeRecord(script: string, output: string): void {
  const own = osCasePath(script);
  const base = casePath(script);
  mkdirSync(dirname(base), { recursive: true });
  if (own === null) writeFileSync(base, output);
  else if (existsSync(base) && readFileSync(base, "utf8") === output) rmSync(own, { force: true });
  else writeFileSync(own, output);
}

function errorStderr(error: unknown): string {
  if (typeof error !== "object" || error === null || !("stderr" in error)) return "";
  return typeof error.stderr === "string" ? error.stderr : "";
}

/** What a script prints, or null when it asks for an argument: it then has no case file, and each
 *  port runs it with the argument. */
export async function runScript(script: string): Promise<string | null> {
  try {
    const result = await execFileAsync(process.execPath, [script], {
      cwd: orchRoot,
      encoding: "utf8",
      maxBuffer: MAX_SCRIPT_OUTPUT_BYTES,
      timeout: scriptTimeoutMs,
      killSignal: "SIGKILL",
    });
    return result.stdout;
  } catch (error) {
    const stderr = errorStderr(error);
    if (stderr.includes(USAGE_MARK)) return null;
    throw new Error(stderr.trim() === "" ? `it printed no error and did not finish within ${scriptTimeoutMs}ms, or was killed` : stderr.trim(), { cause: error });
  }
}

/** What every script printed, and why each script that failed did. One failing script never hides the rest. */
interface PoolResult {
  readonly outputs: Map<string, string>;
  readonly failures: Map<string, string>;
}

async function runPool(scripts: readonly string[]): Promise<PoolResult> {
  const results = new Map<string, string>();
  const failures = new Map<string, string>();
  let next = 0;
  const workers = Array.from({ length: Math.min(jobs, scripts.length) }, async () => {
    while (next < scripts.length) {
      const index = next;
      next += 1;
      const script = scripts[index];
      if (script === undefined) continue;
      try {
        const output = await runScript(script);
        if (output !== null) results.set(script, output);
      } catch (error) {
        failures.set(script, error instanceof Error ? error.message : String(error));
      }
    }
  });
  await Promise.all(workers);
  return { outputs: results, failures };
}

async function main(): Promise<void> {
  const { outputs, failures } = await runPool(casedScripts());
  const scripts = [...outputs.keys()].sort();
  // A script that failed keeps the case file it had: its owner fixes the script, then this runs again.
  const owned = new Set([...scripts, ...failures.keys()].flatMap((script) => [casePath(script), ...HOST_OS_VALUES.map((os) => casePath(script).replace(/\.json$/, `.${os}.json`))]));
  for (const [script, reason] of [...failures].sort(([a], [b]) => a.localeCompare(b))) {
    console.error(`parity-cases FAIL ${script}: the script failed:\n${reason}`);
  }
  if (failures.size > 0) process.exitCode = 1;

  if (process.argv.includes("--write")) {
    for (const script of scripts) {
      const output = outputs.get(script);
      if (output === undefined) throw new Error(`missing output for ${script}`);
      writeRecord(script, output);
    }
    for (const path of filesUnder(casesRoot, ".json")) {
      if (!owned.has(path)) rmSync(path);
    }
    console.log(`parity-cases: wrote ${scripts.length} files`);
    return;
  }

  let failed = false;
  for (const script of scripts) {
    const path = recordPath(script);
    if (!existsSync(path)) {
      console.error(`parity-cases FAIL ${script}: its case file is missing`);
      failed = true;
    } else if (readFileSync(path, "utf8") !== outputs.get(script)) {
      console.error(`parity-cases FAIL ${script}: differs from what the script prints. Run bun run parity:cases`);
      failed = true;
    }
  }
  const machine = machineValues();
  for (const path of filesUnder(casesRoot, ".json")) {
    if (machineValuesIn(readFileSync(path, "utf8"), machine).length > 0) {
      console.error(`parity-cases FAIL ${relative(casesRoot, path).replace(/\\/g, "/")}: holds a value of this machine; give the script a fixed input or mark it \`// parity: live\``);
      failed = true;
    }
    if (!owned.has(path)) {
      console.error(`parity-cases FAIL ${relative(casesRoot, path).replace(/\\/g, "/")}: no script owns this case file`);
      failed = true;
    }
  }
  if (failed) process.exitCode = 1;
  else if (failures.size === 0) console.log(`parity-cases ok: ${scripts.length} files`);
}

await main();
