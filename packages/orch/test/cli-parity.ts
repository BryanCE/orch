/**
 * CLI parity: every read-only command, run with orch and with orch-go on one seeded ORCH_DIR,
 * prints the same text. Both run live on this host, so nothing per-host is recorded.
 */
import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { buildGo } from "../scripts/build-go.ts";

const ROOT = join(import.meta.dir, "..");
const AGENT_ID = "smoke00001";
const TMP = mkdtempSync(join(tmpdir(), "orch-parity-"));
const FIXTURE = join(TMP, "orch");
const childEnvironment = childEnv();
// Inside the package: orchd-go finds the orch package root above its own binary.
const GO_BIN = join(ROOT, "dist", "parity-bin");
const COMMANDS: readonly (readonly [string, readonly string[]])[] = [
  ["status.json", ["status", "--json"]],
  ["status.txt", ["status"]],
  ["help.txt", ["help"]],
  ["pane-list.txt", ["pane", "list"]],
  ["tab-list.txt", ["tab", "list"]],
  ["runs.json", ["runs", "--json"]],
  ["result.json", ["result", AGENT_ID, "--json"]],
  ["review-list.json", ["review", "list", "--json"]],
  ["queue-list.json", ["queue", "list", "--json"]],
  ["space-list.txt", ["space", "list"]],
  ["questions.txt", ["questions"]],
  ["settings.txt", ["settings"]],
];
let failures = 0;
let goCli: string | undefined;

function childEnv(): NodeJS.ProcessEnv {
  const env = { ...process.env };
  for (const key of Object.keys(env)) {
    if (key.startsWith("ORCH_")) delete env[key];
  }
  for (const key of [
    "HERDR_ENV", "HERDR_SOCKET_PATH", "TMUX", "PI_CODING_AGENT", "PI_SESSION_ID",
    "OMP_SESSION_ID", "CODEX_PID", "CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_PID",
  ]) delete env[key];
  env.ORCH_DIR = FIXTURE;
  // The machine's own orchd holds the default discovery file; the fixture daemon registers apart.
  env.ORCH_DAEMON_DISCOVERY_DIR = join(TMP, "discovery");
  return env;
}

function seed(): boolean {
  const result = spawnSync("bun", [join(ROOT, "test/smoke-seed.ts"), AGENT_ID, String(process.pid)], {
    cwd: ROOT, env: childEnvironment, encoding: "utf8",
  });
  if (result.status === 0) return true;
  process.stderr.write(result.stderr);
  return false;
}

function sanitize(text: string): string {
  const escapedFixture = JSON.stringify(FIXTURE).slice(1, -1);
  const replacements: readonly (readonly [RegExp, string])[] = [
    [/"pid"\s*:\s*[0-9]+/g, '"pid": <PID>'],
    [/"(ts|updatedAt|createdAt|startedAt|finishedAt|since|until)"\s*:\s*"[^"]+"/g, '"$1": "<TIMESTAMP>"'],
    [/\$[0-9]+(\.[0-9]+)?/g, "$0"],
    [/"cost"\s*:\s*[0-9]+(\.[0-9]+)?/g, '"cost": 0'],
    [/memory [0-9]+\/([0-9]+) MiB available\/floor( LOW: spawns refused)?/g, "memory <MIB>/$1 MiB available/floor"],
    [/  [0-9]+[smhd]( |$)/g, "  <AGE>$1"],
  ];
  let sanitized = text.replaceAll(FIXTURE, "<ORCH_DIR>").replaceAll(escapedFixture, "<ORCH_DIR>");
  for (const [pattern, replacement] of replacements) sanitized = sanitized.replace(pattern, replacement);
  return sanitized;
}

function diffText(expected: string, actual: string, name: string): string {
  const expectedPath = join(TMP, `${name}.expected`);
  const actualPath = join(TMP, `${name}.actual`);
  writeFileSync(expectedPath, expected);
  writeFileSync(actualPath, actual);
  const result = spawnSync("git", ["diff", "--no-index", "--no-color", "--", expectedPath, actualPath], {
    cwd: ROOT, env: childEnvironment, encoding: "utf8",
  });
  return result.stdout;
}

/** Runs every command against its own daemon and keeps each sanitized stdout, or the failure line. */
function runAll(kind: "ts" | "go", [program, ...programArgs]: readonly [string, ...string[]]): Map<string, string> {
  const outputs = new Map<string, string>();
  const run = (args: readonly string[]) => spawnSync(program, [...programArgs, ...args], {
    cwd: ROOT, env: childEnvironment, encoding: "utf8",
  });
  run(["daemon", "start"]);
  for (const [name, args] of COMMANDS) {
    const result = run(args);
    if (result.status === 0) outputs.set(name, sanitize(result.stdout));
    else fail(`${kind} ${name}: exited ${result.status ?? 1}`, result.stdout + result.stderr);
  }
  run(["daemon", "stop", "--yes"]);
  return outputs;
}

function fail(line: string, detail = ""): void {
  process.stdout.write(detail);
  console.log(`FAIL ${line}`);
  failures++;
}

/** The Go output against the TypeScript output of the same command. */
function compareParity(tsOut: Map<string, string>, goOut: Map<string, string>): void {
  for (const [name, actual] of goOut) {
    const expected = tsOut.get(name);
    if (expected === undefined) fail(`go ${name}: orch printed nothing to compare`);
    else compareText(`go ${name}`, expected, actual, "differs from orch");
  }
}

function compareText(label: string, expected: string, actual: string, reason: string): void {
  if (expected === actual) console.log(`PASS ${label}`);
  else fail(`${label}: ${reason}`, diffText(expected, actual, label.replace(" ", "-")));
}

function main(): void {
  try {
    mkdirSync(FIXTURE, { recursive: true });
    writeFileSync(join(FIXTURE, "settings.json"), '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"}}');
    if (!seed()) {
      process.exitCode = 1;
      return;
    }
    goCli = buildGo(GO_BIN, "pipe");
    const tsOut = runAll("ts", ["bun", join(ROOT, "bin/orch.ts")]);
    compareParity(tsOut, runAll("go", [goCli]));
  } finally {
    spawnSync("bun", [join(ROOT, "bin/orch.ts"), "daemon", "stop", "--yes"], { cwd: ROOT, env: childEnvironment, stdio: "ignore" });
    if (goCli !== undefined) spawnSync(goCli, ["daemon", "stop", "--yes"], { cwd: ROOT, env: childEnvironment, stdio: "ignore" });
    rmSync(TMP, { recursive: true, force: true });
    rmSync(GO_BIN, { recursive: true, force: true });
  }
  if (failures > 0) {
    console.log(`FAIL parity: ${failures} failed`);
    process.exitCode = 1;
  } else console.log("PASS parity");
}

main();
