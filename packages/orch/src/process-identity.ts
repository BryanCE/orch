// Proving a pid is the same process INSTANCE orch recorded. Daemon locks, command
// locks, session leases, and agent kill handles all need this and there is exactly
// one copy of it.

import { execFileSync } from "node:child_process";
import { readdirSync, readFileSync, readlinkSync } from "node:fs";
import { linuxStatFields, pidAlive } from "./util.ts";
import { hostOs } from "./host.ts";
import type { LocalProcess } from "./types/process.ts";

const FIELD_READ_TIMEOUT_MS = 5_000;

/** Read one field from a process-reporting tool; undefined when it cannot answer. */
function readProcessField(command: string, args: string[]): string | undefined {
  try {
    const output = execFileSync(command, args, {
      encoding: "utf8",
      timeout: FIELD_READ_TIMEOUT_MS,
      stdio: ["ignore", "pipe", "ignore"],
      windowsHide: true,
    });
    return output.trim() || undefined;
  } catch {
    return undefined;
  }
}

/** Field 22 of /proc/<pid>/stat: the process's start time in clock ticks. */
function linuxStartTicks(pid: number): string | undefined {
  return linuxStatFields(pid)?.[19];
}

function linuxHasEnvironment(pid: number, name: string, value: string): boolean {
  try {
    const environ = readFileSync(`/proc/${pid}/environ`, "utf8");
    return environ.split("\0").includes(`${name}=${value}`);
  } catch {
    return false;
  }
}

/** The topmost live process whose environment carries `name=value`: a pane's
 *  own shell, when the plexer stamps one and reports no pid itself. Children
 *  inherit the stamp, so the one with no stamped parent is the shell. */
export function pidStampedWith(name: string, value: string): number | null {
  // The probe is linux-only today.
  if (hostOs() !== "linux") return null;

  const stamped: number[] = [];
  let entries: string[];
  try {
    entries = readdirSync("/proc", "utf8");
  } catch {
    return null;
  }
  for (const entry of entries) {
    if (!/^\d+$/.test(entry)) continue;
    const pid = Number(entry);
    if (!Number.isSafeInteger(pid) || pid <= 0) continue;
    if (linuxHasEnvironment(pid, name, value)) stamped.push(pid);
  }

  const stampedSet = new Set(stamped);
  let root: number | null = null;
  for (const pid of stamped) {
    const fields = linuxStatFields(pid);
    if (fields === undefined) continue;
    const parent = Number(fields[1]);
    if (!Number.isSafeInteger(parent) || stampedSet.has(parent)) continue;
    if (root === null || pid < root) root = pid;
  }
  return root;
}

/** The terminal device a process writes to, or null when it has none or the host is not linux. */
export function linuxTtyOf(pid: number): string | null {
  if (hostOs() !== "linux") return null;
  try {
    const tty = readlinkSync(`/proc/${pid}/fd/1`);
    return tty.startsWith("/dev/pts/") || tty.startsWith("/dev/tty") ? tty : null;
  } catch {
    return null;
  }
}

/**
 * A token identifying one process INSTANCE, so a pid the OS has recycled can never
 * pass for the process orch recorded. Every platform orch runs on reports one;
 * undefined only when the OS refuses, and callers treat that as "unproven", never
 * as "matches".
 */
export function processStartToken(pid: number): string | undefined {
  return knownStartToken(pid, OS_PROBE);
}

/** The token of a process this one just started. Its pid is new, so nothing
 *  remembered under that number can be it. */
export function freshStartToken(pid: number): string | undefined {
  knownStartTokens.delete(pid);
  return knownStartToken(pid, OS_PROBE);
}

function probeStartToken(pid: number): string | undefined {
  if (hostOs() === "linux") return linuxStartTicks(pid);
  if (hostOs() === "windows") {
    return readProcessField("powershell", ["-NoProfile", "-NonInteractive", "-Command", `(Get-Process -Id ${pid}).StartTime.Ticks`]);
  }
  return readProcessField("ps", ["-o", "lstart=", "-p", String(pid)]);
}

function parentPid(pid: number): number | undefined {
  const raw = hostOs() === "linux" ? linuxStatFields(pid)?.[1] : readProcessField("ps", ["-o", "ppid=", "-p", String(pid)]);
  const parent = Number(raw);
  return Number.isSafeInteger(parent) && parent > 0 ? parent : undefined;
}

/** Each Windows chain read, kept per process instance: Windows never changes a live process's parent id. */
const windowsChains = new Map<number, { readonly token: string; readonly chain: readonly number[] }>();

function windowsAncestorPids(pid: number): number[] {
  const token = processStartToken(pid);
  const known = windowsChains.get(pid);
  if (token !== undefined && known?.token === token) return [...known.chain];
  const chain = probeWindowsAncestors(pid);
  if (token !== undefined) windowsChains.set(pid, { token, chain });
  return chain;
}

/** One powershell spawn reads the parent of every process, as one snapshot: each spawn costs about a
 *  second, and a query per level of the chain outruns the read timeout under load. */
function probeWindowsAncestors(pid: number): number[] {
  const script = 'Get-CimInstance Win32_Process | ForEach-Object { "$($_.ProcessId) $($_.ParentProcessId)" }';
  const output = readProcessField("powershell", ["-NoProfile", "-NonInteractive", "-Command", script]) ?? "";
  const parents = new Map<number, number>();
  for (const line of output.split(/\r?\n/)) {
    const [child, parent] = line.trim().split(/\s+/).map(Number);
    if (child !== undefined && parent !== undefined && Number.isSafeInteger(child) && Number.isSafeInteger(parent)) parents.set(child, parent);
  }
  const chain: number[] = [];
  let parent = parents.get(pid);
  while (parent !== undefined && parent > 0 && !chain.includes(parent)) {
    chain.push(parent);
    parent = parents.get(parent);
  }
  return chain;
}

/** The pids above a process, nearest first, up to the root. */
export function ancestorPids(pid: number): number[] {
  if (hostOs() === "windows") return windowsAncestorPids(pid);
  const chain: number[] = [];
  for (let parent = parentPid(pid); parent !== undefined && parent !== pid && !chain.includes(parent); parent = parentPid(parent)) chain.push(parent);
  return chain;
}

/** The one place that decides what an unproven recorded process means: without a
 *  token there is nothing to hold the pid to, so bare liveness is the answer. Only a
 *  process the OS here answers for can be asked: see `src/process-place.ts`. */
export function recordedInstanceIsLive(process: LocalProcess, probe: InstanceProbe = OS_PROBE): boolean {
  const { pid, startToken } = process;
  if (!probe.isAlive(pid)) {
    knownStartTokens.delete(pid);
    return false;
  }
  return startToken === null || knownStartToken(pid, probe) === startToken;
}

/** How the rule above reaches the OS, so an environment can substitute one. */
export interface InstanceProbe {
  readonly isAlive: (pid: number) => boolean;
  readonly startToken: (pid: number) => string | undefined;
}

const OS_PROBE: InstanceProbe = { isAlive: pidAlive, startToken: probeStartToken };

/** Start tokens of pids seen alive. A token never changes while its process lives, and on
 *  Windows the probe is a powershell spawn that blocks the caller for over a second. */
const knownStartTokens = new Map<number, string>();

function knownStartToken(pid: number, probe: InstanceProbe): string | undefined {
  const known = knownStartTokens.get(pid);
  if (known !== undefined) return known;
  const token = probe.startToken(pid);
  if (token !== undefined) knownStartTokens.set(pid, token);
  return token;
}
