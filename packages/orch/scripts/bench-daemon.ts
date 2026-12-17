import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { logFile } from "../src/log.ts";
import { LOG_RECORD } from "../src/protocol/shapes/log.ts";
// Load-test one orchd in a temp orch dir and print latency and throughput per
// workload. Tooling, not runtime: it runs under bun and may pass runtime flags to
// the daemon it spawns (`--profile`).
//
//   bun packages/orch/scripts/bench-daemon.ts [--agents 64] [--concurrency 32] [--requests 2000] [--rounds 1]
//                                             [--subscribers 10] [--phase <name>]... [--runtime <node|deno|bun>]
//                                             [--profile] [--trace] [--json]
//
// Each round prints one header line and, with more than one round, its own table. The last
// table is the mean of every column across rounds. One round cannot rank a change smaller
// than the machine's own spread between runs.
//
// `--runtime` runs the daemon from the built `dist/daemon/orchd.js` under that runtime's
// binary on PATH, so two runs differing only in the flag compare runtimes on the same code.
// Without it the daemon runs from source under the bench's own runtime.
import { spawn, type ChildProcess } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { hostname, tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";
import { mintAgentId } from "../src/shared/agent-id.ts";
import { rpcCall } from "../src/daemon/client/rpc.ts";
import { daemonRuntimeFiles } from "../src/daemon/client/runtime-files.ts";
import { terminateDaemon } from "../src/daemon/client/process.ts";
import type { RpcLine } from "../src/protocol/lines.ts";
import { openJsonLineLink, readPortFile, type JsonLineLink } from "../src/daemon/client/socket.ts";
import { ORCH_ENV_VARS } from "../src/policy/spawner.ts";
import { HARNESS_SESSION_ENV } from "../src/shared/session-env.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { closeAllStores } from "../src/store/connection.ts";
import { registerSpawnedAgent } from "../src/store/spawn-registration.ts";
import { binaryPath, isRecord } from "../src/util.ts";
import { ORCH_RUNTIMES, type OrchRuntime } from "../src/runtimes.ts";
import { runningRuntime } from "../src/runtime.ts";
import { settingsFixtureText } from "../test/helpers/settings.ts";
import { settingsPath } from "../src/settings/schema.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { AgentState } from "../src/agent-state.ts";
import { rememberHere } from "../src/hosts/identity.ts";
import { detectHost } from "../src/host.ts";

/** This machine, read at first need: this script is its own root. */
const HERE = rememberHere(detectHost((name) => process.env[name]), hostname);

interface BenchOptions {
  agents: number;
  concurrency: number;
  requests: number;
  rounds: number;
  subscribers: number;
  phases: readonly string[];
  /** Run the built daemon under this runtime; undefined runs the source under the bench's own. */
  runtime: OrchRuntime | undefined;
  profile: boolean;
  /** The daemon logs at trace; the report ends with the write-queue drain summary. */
  trace: boolean;
  json: boolean;
}

function isOrchRuntime(value: string): value is OrchRuntime {
  return (ORCH_RUNTIMES as readonly string[]).includes(value);
}

interface PhaseResult {
  phase: string;
  requests: number;
  errors: number;
  /** How many failures each error name or code produced. */
  errorKinds: Record<string, number>;
  elapsedMs: number;
  perSecond: number;
  p50Ms: number;
  p95Ms: number;
  p99Ms: number;
  maxMs: number;
  /** Event fan-out, when the phase publishes events to subscribers. */
  fanout?: { expected: number; received: number; p50Ms: number; p99Ms: number; maxMs: number };
}

interface Fleet {
  orchDir: OrchDir;
  discoveryDir: string;
  agentIds: readonly string[];
}

const DEFAULTS: BenchOptions = { agents: 64, concurrency: 32, requests: 2_000, rounds: 1, subscribers: 10, phases: [], runtime: undefined, profile: false, trace: false, json: false };
const SOURCE_DAEMON_ENTRYPOINT = join(import.meta.dir, "../src/daemon/server/orchd.ts");
const BUILT_DAEMON_ENTRYPOINT = join(import.meta.dir, "../dist/daemon/orchd.js");
/** Each runtime's flags for writing a CPU profile into a directory. Deno has no equivalent. */
const PROFILE_FLAGS: Record<OrchRuntime, ((dir: string) => string[]) | null> = {
  bun: (dir) => ["--cpu-prof-md", "--cpu-prof-dir", dir],
  node: (dir) => ["--cpu-prof", "--cpu-prof-dir", dir],
  deno: null,
};
const DAEMON_BOOT_TIMEOUT_MS = 20_000;
const DAEMON_STOP_GRACE_MS = 10_000;
const FANOUT_SETTLE_MS = 500;
const RPC_TIMEOUT_MS = 5_000;
/** A random loopback port so the bench daemon never contends with a live orchd on 3716. */
const TCP_PORT = 30_000 + Math.floor(Math.random() * 20_000);

function parseArgs(argv: readonly string[]): BenchOptions {
  const options: BenchOptions = { ...DEFAULTS, phases: [] };
  const phases: string[] = [];
  for (let index = 0; index < argv.length; index += 1) {
    const flag = argv[index];
    const next = (): number => Number(argv[++index]);
    if (flag === "--agents") options.agents = next();
    else if (flag === "--concurrency") options.concurrency = next();
    else if (flag === "--requests") options.requests = next();
    else if (flag === "--rounds") options.rounds = next();
    else if (flag === "--subscribers") options.subscribers = next();
    else if (flag === "--phase") phases.push(String(argv[++index]));
    else if (flag === "--runtime") {
      const runtime = String(argv[++index]);
      if (!isOrchRuntime(runtime)) throw new Error(`unknown runtime ${runtime}; known: ${ORCH_RUNTIMES.join(", ")}`);
      options.runtime = runtime;
    }
    else if (flag === "--profile") options.profile = true;
    else if (flag === "--trace") options.trace = true;
    else if (flag === "--json") options.json = true;
    else throw new Error(`unknown flag ${flag}`);
  }
  options.phases = phases;
  return options;
}

function seedFleet(agents: number, trace: boolean): Fleet {
  const orchDir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-bench-")));
  const discoveryDir = mkdtempSync(join(tmpdir(), "orch-bench-discovery-"));
  writeFileSync(settingsPath(orchDir), settingsFixtureText({ daemon: { tcp_port: TCP_PORT }, ...(trace ? { logging: { level: "trace" } } : {}) }));
  const agentIds: string[] = [];
  for (let index = 0; index < agents; index += 1) {
    const id = mintAgentId();
    // The bench's own pid is the agent's process, so orchd reads every agent as alive.
    registerSpawnedAgent(HERE, orchDir, {
      now: Date.now(),
      form: "tui", key: id, harnessId: "pi", placed: false, cwd: orchDir, project: null, name: `bench-${index}`, model: "", spawner: null,
      process: { host: HERE.host.id, pid: process.pid, startToken: null },
    });
    agentIds.push(id);
  }
  closeAllStores();
  return { orchDir, discoveryDir, agentIds };
}

/** The daemon's env: this process's, minus every var that would make orchd read the bench as an agent. */
function daemonEnv(fleet: Fleet, entrypoint: string): NodeJS.ProcessEnv {
  const env: NodeJS.ProcessEnv = { ...process.env };
  const harnessVars = Object.values(HARNESS_SESSION_ENV).flatMap((vars) => Object.values(vars));
  for (const name of [...ORCH_ENV_VARS, ...harnessVars]) delete env[name];
  env.ORCH_DIR = fleet.orchDir;
  env.ORCH_DAEMON_DISCOVERY_DIR = fleet.discoveryDir;
  env.ORCHD_ENTRYPOINT = entrypoint;
  return env;
}

interface DaemonLaunch {
  binary: string;
  entrypoint: string;
  runtime: OrchRuntime;
}

/** Which binary runs which file: the named runtime over the built daemon, else the bench's own
 * runtime over the source. The built file must exist; the bench never builds (Rule 1). */
function daemonLaunch(runtime: OrchRuntime | undefined): DaemonLaunch {
  if (runtime === undefined) return { binary: process.execPath, entrypoint: SOURCE_DAEMON_ENTRYPOINT, runtime: runningRuntime() };
  const binary = binaryPath(runtime, (name) => process.env[name]);
  if (binary === null) throw new Error(`runtime ${runtime} is not on PATH`);
  if (!existsSync(BUILT_DAEMON_ENTRYPOINT)) throw new Error(`${BUILT_DAEMON_ENTRYPOINT} is not built; --runtime runs the built daemon, so build first`);
  return { binary, entrypoint: BUILT_DAEMON_ENTRYPOINT, runtime };
}

function spawnDaemon(fleet: Fleet, launch: DaemonLaunch, profileDir: string | undefined): ChildProcess {
  let flags: string[] = [];
  if (profileDir !== undefined) {
    const profile = PROFILE_FLAGS[launch.runtime];
    if (profile === null) throw new Error(`--profile is not supported under ${launch.runtime}`);
    flags = profile(profileDir);
  }
  return spawn(launch.binary, [...flags, launch.entrypoint], { env: daemonEnv(fleet, launch.entrypoint), stdio: ["ignore", "inherit", "inherit"] });
}

async function awaitDaemon(orchDir: OrchDir): Promise<void> {
  const deadline = Date.now() + DAEMON_BOOT_TIMEOUT_MS;
  while (Date.now() < deadline) {
    try {
      await rpcCall(orchDir, "daemon-status", undefined, 500, (name) => process.env[name]);
      return;
    } catch {
      await sleep(50);
    }
  }
  throw new Error("orchd did not answer within the boot budget");
}

function daemonEndpoint(orchDir: OrchDir): string | number {
  const files = daemonRuntimeFiles(orchDir);
  if (existsSync(files.socket)) return files.socket;
  const port = readPortFile(orchDir);
  if (port === undefined) throw new Error("orchd advertised no endpoint");
  return port;
}

function percentile(sorted: readonly number[], fraction: number): number {
  if (sorted.length === 0) return 0;
  const index = Math.min(sorted.length - 1, Math.ceil(sorted.length * fraction) - 1);
  return sorted[Math.max(0, index)] ?? 0;
}

function round(value: number): number {
  return Math.round(value * 100) / 100;
}

function mean(values: readonly number[]): number {
  return values.length === 0 ? 0 : round(values.reduce((sum, value) => sum + value, 0) / values.length);
}

function meanFanout(rounds: readonly PhaseResult[]): PhaseResult["fanout"] {
  const meters = rounds.flatMap((run) => run.fanout === undefined ? [] : [run.fanout]);
  const first = meters[0];
  if (first === undefined) return undefined;
  return {
    expected: first.expected,
    received: mean(meters.map((meter) => meter.received)),
    p50Ms: mean(meters.map((meter) => meter.p50Ms)),
    p99Ms: mean(meters.map((meter) => meter.p99Ms)),
    maxMs: mean(meters.map((meter) => meter.maxMs)),
  };
}

/** One phase's rounds folded into one row: every latency column is the mean across rounds, errors are summed. */
function meanOfRounds(rounds: readonly PhaseResult[]): PhaseResult {
  const first = rounds[0];
  if (first === undefined) throw new Error("a phase ran zero rounds");
  const errorKinds: Record<string, number> = {};
  for (const run of rounds) for (const [kind, count] of Object.entries(run.errorKinds)) errorKinds[kind] = (errorKinds[kind] ?? 0) + count;
  return {
    phase: first.phase,
    requests: first.requests,
    errors: rounds.reduce((sum, run) => sum + run.errors, 0),
    errorKinds,
    elapsedMs: mean(rounds.map((run) => run.elapsedMs)),
    perSecond: mean(rounds.map((run) => run.perSecond)),
    p50Ms: mean(rounds.map((run) => run.p50Ms)),
    p95Ms: mean(rounds.map((run) => run.p95Ms)),
    p99Ms: mean(rounds.map((run) => run.p99Ms)),
    maxMs: mean(rounds.map((run) => run.maxMs)),
    fanout: meanFanout(rounds),
  };
}

function errorKind(error: unknown): string {
  if (!isRecord(error)) return String(error);
  const code = error.code;
  if (typeof code === "string") return code;
  return typeof error.name === "string" ? error.name : "Error";
}

/** Run `requests` calls through `concurrency` sequential workers; worker `w` gets every call where `i % concurrency === w`. */
async function runPhase(phase: string, options: BenchOptions, call: (index: number, worker: number) => Promise<void>): Promise<PhaseResult> {
  const latencies: number[] = [];
  const errorKinds: Record<string, number> = {};
  let errors = 0;
  const startedAt = performance.now();
  const worker = async (id: number): Promise<void> => {
    for (let index = id; index < options.requests; index += options.concurrency) {
      const began = performance.now();
      try {
        await call(index, id);
      } catch (error: unknown) {
        errors += 1;
        const kind = errorKind(error);
        errorKinds[kind] = (errorKinds[kind] ?? 0) + 1;
      }
      latencies.push(performance.now() - began);
    }
  };
  await Promise.all(Array.from({ length: options.concurrency }, (_, id) => worker(id)));
  const elapsedMs = performance.now() - startedAt;
  const sorted = [...latencies].sort((a, b) => a - b);
  return {
    phase,
    requests: options.requests,
    errors,
    errorKinds,
    elapsedMs: round(elapsedMs),
    perSecond: round(options.requests / (elapsedMs / 1000)),
    p50Ms: round(percentile(sorted, 0.5)),
    p95Ms: round(percentile(sorted, 0.95)),
    p99Ms: round(percentile(sorted, 0.99)),
    maxMs: round(sorted.at(-1) ?? 0),
  };
}

/** One socket with many requests in flight: replies match requests by id. */
interface PipelinedClient {
  call(method: "daemon-status", params: undefined): Promise<void>;
  close(): void;
}

async function openPipelinedClient(orchDir: OrchDir): Promise<PipelinedClient> {
  const waiting = new Map<number, { resolve: () => void; reject: (error: Error) => void }>();
  let nextId = 1;
  const link = await openJsonLineLink(daemonEndpoint(orchDir), {
    onLine: (line) => {
      if (line.kind !== "reply" && line.kind !== "error") return;
      if (line.id === null) return;
      const pending = waiting.get(line.id);
      if (pending === undefined) return;
      waiting.delete(line.id);
      if (line.kind === "error") pending.reject(new Error(JSON.stringify(line.error)));
      else pending.resolve();
    },
    onClose: () => {
      for (const pending of waiting.values()) pending.reject(new Error("pipelined socket closed"));
      waiting.clear();
    },
  });
  if (link === undefined) throw new Error("could not open the pipelined socket");
  return {
    call: (method, params) => new Promise<void>((resolve, reject) => {
      const id = nextId++;
      waiting.set(id, { resolve, reject });
      if (!link.request(id, method, params)) reject(new Error("send failed"));
    }),
    close: () => link.close(),
  };
}

/** Subscribers record when each published transition arrives; the transition's `task` carries its send time. */
interface FanoutMeter {
  arrivals: number[];
  close(): void;
}

function fanoutLatency(line: RpcLine): number | undefined {
  if (line.kind !== "event" || line.event.type !== "transition") return undefined;
  const sentAt = Number(line.event.task);
  return Number.isFinite(sentAt) ? Date.now() - sentAt : undefined;
}

async function openSubscribers(orchDir: OrchDir, count: number): Promise<FanoutMeter> {
  const arrivals: number[] = [];
  const links: JsonLineLink[] = [];
  for (let index = 0; index < count; index += 1) {
    const link = await openJsonLineLink(daemonEndpoint(orchDir), {
      onLine: (line) => {
        const latency = fanoutLatency(line);
        if (latency !== undefined) arrivals.push(latency);
      },
      onClose: () => undefined,
    });
    if (link === undefined) throw new Error("subscriber could not connect");
    link.request(index + 1, "subscribe-events", {});
    links.push(link);
  }
  return { arrivals, close: () => { for (const link of links) link.close(); } };
}

function fanoutSummary(meter: FanoutMeter, expected: number): NonNullable<PhaseResult["fanout"]> {
  const sorted = [...meter.arrivals].sort((a, b) => a - b);
  return { expected, received: sorted.length, p50Ms: round(percentile(sorted, 0.5)), p99Ms: round(percentile(sorted, 0.99)), maxMs: round(sorted.at(-1) ?? 0) };
}

interface DrainSummary { drains: number; rows: number; p50Ms: number; p99Ms: number; maxMs: number }

/** Every `store.drained` record the daemon logged, folded into one line's worth of numbers. */
function drainSummary(orchDir: OrchDir): DrainSummary {
  const elapsed: number[] = [];
  let rows = 0;
  for (const line of readFileSync(logFile(orchDir), "utf8").split("\n")) {
    if (line.length === 0) continue;
    const parsed = LOG_RECORD.safeParse(JSON.parse(line));
    if (!parsed.success || parsed.data.event !== "store.drained") continue;
    const record = parsed.data;
    const drainRows = record.fields?.rows;
    const drainMs = record.fields?.elapsedMs;
    if (typeof drainRows !== "number" || typeof drainMs !== "number") continue;
    rows += drainRows;
    elapsed.push(drainMs);
  }
  const sorted = [...elapsed].sort((a, b) => a - b);
  return { drains: sorted.length, rows, p50Ms: round(percentile(sorted, 0.5)), p99Ms: round(percentile(sorted, 0.99)), maxMs: round(sorted.at(-1) ?? 0) };
}

function drainLine(summary: DrainSummary): string {
  return `drain     ${summary.drains} drains   ${summary.rows} rows   p50 ${summary.p50Ms} ms   p99 ${summary.p99Ms} ms   max ${summary.maxMs} ms`;
}

async function phaseDaemonStatus(fleet: Fleet, options: BenchOptions): Promise<PhaseResult> {
  return runPhase("rpc daemon-status (connect per call)", options, async () => {
    await rpcCall(fleet.orchDir, "daemon-status", undefined, RPC_TIMEOUT_MS, (name) => process.env[name]);
  });
}

async function phaseFleetStatus(fleet: Fleet, options: BenchOptions): Promise<PhaseResult> {
  return runPhase("rpc status (fleet rows)", options, async () => {
    await rpcCall(fleet.orchDir, "status", { caller: null }, RPC_TIMEOUT_MS, (name) => process.env[name]);
  });
}

async function phasePeerView(fleet: Fleet, options: BenchOptions): Promise<PhaseResult> {
  return runPhase("rpc peer-view", options, async (index) => {
    const ownKey = fleet.agentIds[index % fleet.agentIds.length];
    if (ownKey === undefined) throw new Error("no agents seeded");
    await rpcCall(fleet.orchDir, "peer-view", { ownKey, allSpaces: true }, RPC_TIMEOUT_MS, (name) => process.env[name]);
  });
}

async function phaseReportStatus(fleet: Fleet, options: BenchOptions): Promise<PhaseResult> {
  const subscribers = await openSubscribers(fleet.orchDir, options.subscribers);
  // Worker `w` owns agents `w, w + concurrency, ...`, so each agent's state flips in order.
  const states = new Map<string, AgentState>();
  const result = await runPhase("rpc report-status (transition + fan-out)", options, async (index, worker) => {
    const key = fleet.agentIds[worker % fleet.agentIds.length];
    if (key === undefined) throw new Error("no agents seeded");
    const state: AgentState = states.get(key) === "working" ? "idle" : "working";
    states.set(key, state);
    await rpcCall(fleet.orchDir, "report-status", { key, status: { state, task: String(Date.now()), dispatchId: `d-${index}` } }, RPC_TIMEOUT_MS, (name) => process.env[name]);
  });
  await sleep(FANOUT_SETTLE_MS);
  result.fanout = fanoutSummary(subscribers, options.requests * options.subscribers);
  subscribers.close();
  return result;
}

async function phasePipelined(fleet: Fleet, options: BenchOptions): Promise<PhaseResult> {
  const client = await openPipelinedClient(fleet.orchDir);
  try {
    return await runPhase("pipelined daemon-status (one socket)", options, () => client.call("daemon-status", undefined));
  } finally {
    client.close();
  }
}

type Phase = (fleet: Fleet, options: BenchOptions) => Promise<PhaseResult>;

const PHASES: Record<string, Phase> = {
  "daemon-status": phaseDaemonStatus,
  status: phaseFleetStatus,
  "peer-view": phasePeerView,
  "report-status": phaseReportStatus,
  pipelined: phasePipelined,
};

const COLUMN_GAP = "  ";
const ROUND_RULE = "━";
const MEAN_RULE = "═";
const INNER_RULE = "─";

/** The header line and one line per phase, columns padded to fit. */
function tableLines(results: readonly PhaseResult[]): { header: string; rows: string[] } {
  const titles = ["phase", "req", "err", "ms", "req/s", "p50", "p95", "p99", "max"];
  const cells = results.map((r) => [r.phase, r.requests, r.errors, r.elapsedMs, r.perSecond, r.p50Ms, r.p95Ms, r.p99Ms, r.maxMs].map(String));
  const widths = titles.map((title, column) => Math.max(title.length, ...cells.map((row) => row[column]?.length ?? 0)));
  const line = (row: readonly string[]): string =>
    row.map((cell, column) => column === 0 ? cell.padEnd(widths[column] ?? 0) : cell.padStart(widths[column] ?? 0)).join(COLUMN_GAP);
  return { header: line(titles), rows: cells.map(line) };
}

function fanoutLines(results: readonly PhaseResult[]): string[] {
  return results.flatMap((r) => r.fanout === undefined
    ? []
    : [`fan-out   ${r.fanout.received}/${r.fanout.expected} events   p50 ${r.fanout.p50Ms} ms   p99 ${r.fanout.p99Ms} ms   max ${r.fanout.maxMs} ms`]);
}

/** One titled block: a rule in the section's glyph, the title, then the table between inner rules. */
function printSection(title: string, rule: string, results: readonly PhaseResult[]): void {
  const { header, rows } = tableLines(results);
  const width = header.length;
  const lines = [
    "",
    rule.repeat(width),
    ` ${title}`,
    INNER_RULE.repeat(width),
    header,
    INNER_RULE.repeat(width),
    ...rows,
    INNER_RULE.repeat(width),
    ...fanoutLines(results),
  ];
  process.stdout.write(`${lines.join("\n")}\n`);
}

function selectPhases(names: readonly string[]): Phase[] {
  const selected = names.length === 0 ? Object.keys(PHASES) : names;
  return selected.map((name) => {
    const phase = PHASES[name];
    if (phase === undefined) throw new Error(`unknown phase ${name}; known: ${Object.keys(PHASES).join(", ")}`);
    return phase;
  });
}

/** One pass over the selected phases, in order. */
async function runRound(fleet: Fleet, options: BenchOptions, phases: readonly Phase[]): Promise<PhaseResult[]> {
  const results: PhaseResult[] = [];
  for (const phase of phases) results.push(await phase(fleet, options));
  return results;
}

function roundFacts(options: BenchOptions, launch: DaemonLaunch): string {
  const source = launch.entrypoint === BUILT_DAEMON_ENTRYPOINT ? "built" : "source";
  return `orchd under ${launch.runtime} (${source}) · ${options.agents} agents · concurrency ${options.concurrency} · ${options.requests} requests/phase · ${options.subscribers} subscribers`;
}

/** Every round against the one daemon. With more than one, each round's table prints as it lands. */
async function runRounds(fleet: Fleet, options: BenchOptions, launch: DaemonLaunch, phases: readonly Phase[]): Promise<PhaseResult[][]> {
  const rounds: PhaseResult[][] = [];
  for (let pass = 1; pass <= options.rounds; pass += 1) {
    const results = await runRound(fleet, options, phases);
    rounds.push(results);
    if (options.rounds > 1 && !options.json) printSection(`round ${pass}/${options.rounds} · ${roundFacts(options, launch)}`, ROUND_RULE, results);
  }
  return rounds;
}

/** Regroup round-major results into one list per phase. */
function byPhase(rounds: readonly PhaseResult[][]): PhaseResult[][] {
  return (rounds[0] ?? []).map((_, index) => rounds.flatMap((results) => {
    const result = results[index];
    return result === undefined ? [] : [result];
  }));
}

function printReport(options: BenchOptions, launch: DaemonLaunch, rounds: readonly PhaseResult[][], drain: DrainSummary | undefined): void {
  const results = byPhase(rounds).map(meanOfRounds);
  if (options.json) {
    process.stdout.write(`${JSON.stringify({ options, launch, rounds, results, drain }, null, 2)}\n`);
    return;
  }
  const title = options.rounds > 1 ? `mean of ${options.rounds} rounds · ${roundFacts(options, launch)}` : roundFacts(options, launch);
  if (options.rounds > 1) process.stdout.write("\n");
  printSection(title, MEAN_RULE, results);
}

/** The report is already printed; a dir Windows still holds is named, never a crash. */
function removeBenchDir(dir: string): void {
  try {
    rmSync(dir, { recursive: true, force: true });
  } catch (error) {
    process.stderr.write(`left ${dir}: ${error instanceof Error ? error.message : String(error)}\n`);
  }
}

async function main(): Promise<void> {
  const options = parseArgs(process.argv.slice(2));
  const phases = selectPhases(options.phases);
  const launch = daemonLaunch(options.runtime);
  const fleet = seedFleet(options.agents, options.trace);
  const profileDir = options.profile ? join(fleet.orchDir, "profile") : undefined;
  if (profileDir !== undefined) mkdirSync(profileDir);
  const daemon = spawnDaemon(fleet, launch, profileDir);
  let rounds: PhaseResult[][] = [];
  try {
    await awaitDaemon(fleet.orchDir);
    process.stderr.write(`orchd pid ${daemon.pid} (${launch.runtime}: ${launch.entrypoint}), orch dir ${fleet.orchDir}, log ${logFile(fleet.orchDir)}\n`);
    rounds = await runRounds(fleet, options, launch, phases);
  } finally {
    if (daemon.pid !== undefined) await terminateDaemon(daemon.pid, DAEMON_STOP_GRACE_MS, SETTINGS_DEFAULTS.timeouts.exit_poll_ms);
  }
  const drain = options.trace ? drainSummary(fleet.orchDir) : undefined;
  printReport(options, launch, rounds, drain);
  if (drain !== undefined && !options.json) process.stdout.write(`${drainLine(drain)}\n`);
  if (profileDir !== undefined) process.stderr.write(`cpu profile: ${profileDir}\n`);
  else {
    removeBenchDir(fleet.orchDir);
    removeBenchDir(fleet.discoveryDir);
  }
}

void main();
