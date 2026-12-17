import type { Machine } from "../../machine.ts";
import type { OrchDir } from "../../types/core.ts";
/**
 * Reaching orchd: probing it, starting one when nothing holds its lock, and
 * saying in a human sentence why it stayed silent.
 *
 * This is its own layer because the transport below it must not depend on it.
 * `src/daemon/rpc.ts` speaks the wire and owns the error vocabulary; identity
 * registration needs a daemon to be RUNNING first, so it reaches up into `src/commands/`
 * for `ensureDaemon` and the two files imported each other. Rule 9's stack runs
 * one way — transport, then reachability, then the CLI verb — so the function
 * that starts a daemon lives between them and nothing above it is imported here.
 */
import { closeSync, openSync, readSync, statSync } from "node:fs";
import {
  clearDaemonRuntime,
  daemonEntrypoint,
  daemonize,
  liveDaemonRegistration,
  provenDaemonPid,
  readDaemonLock,
  terminateDaemon,
  unprovenLockRefusal,
} from "./process.ts";
import { logFile } from "../../log.ts";
import { LOG_RECORD } from "../../protocol/shapes/log.ts";
import { readSettingsFile, settingsValues } from "../../settings/read.ts";
import { settingsPath } from "../../settings/schema.ts";
import { sessionClaim } from "./registration.ts";
import { DaemonAbsentError, DaemonUnreachableError, RpcError, type DaemonSilence } from "./wire.ts";
import { rpcCall } from "./rpc.ts";
import { untilReached } from "./socket.ts";
import type { Logger } from "../../types/core.ts";
import type { LogRecord } from "../../protocol/shapes/log.ts";
import { collapse, errorMessage, pidAlive } from "../../util.ts";
import type { RegisterSessionResponse } from "../../types/daemon.ts";

/** The pid in the daemon lock, once the lifecycle layer has vetted the record.
 *  A pid alone is never authority to signal — see {@link provenDaemonPid}. */
export function daemonLockPid(directory: OrchDir, getenv: Machine["getenv"]): number | undefined {
  return readDaemonLock(directory)?.pid ?? liveDaemonRegistration(getenv, directory)?.pid;
}

/** orchd's liveness. `not-listening` is proof nothing holds its endpoints and is the
 *  ONLY verdict that may cost a daemon its life; `unreachable` means the probe outran
 *  its budget, which on a loaded machine a perfectly healthy daemon does constantly.
 *  An RPC error still means it answered, and anything unclassifiable stays unreachable. */
type DaemonProbe = "answered" | "not-listening" | "unreachable";

/** The timeouts the settings file in `directory` sets, defaults filled in. */
export function timeoutsOf(directory: OrchDir) {
  return settingsValues(readSettingsFile(settingsPath(directory)) ?? {}).timeouts;
}

/** The gap between attempts to reach an orchd that is not answering yet. */
export function daemonConnectPollMs(directory: OrchDir): number {
  return timeoutsOf(directory).daemon_connect_poll_ms;
}

/** Generous on purpose: a busy orchd blocks for seconds, and this budget is what a starved
 *  probe used to mistake for a dead daemon. Idle answers cost ~2ms. */
function probeBudgetMs(directory: OrchDir): number {
  return timeoutsOf(directory).daemon_probe_ms;
}

export async function probeDaemon(directory: OrchDir, getenv: Machine["getenv"], timeoutMs = probeBudgetMs(directory)): Promise<DaemonProbe> {
  try {
    await rpcCall(directory, "daemon-status", undefined, timeoutMs, getenv);
    return "answered";
  } catch (error: unknown) {
    if (error instanceof RpcError) return "answered";
    if (error instanceof DaemonAbsentError) return "not-listening";
    return "unreachable";
  }
}

function probeBudget(directory: OrchDir, deadline: number): number {
  return Math.max(timeoutsOf(directory).daemon_probe_floor_ms, Math.min(probeBudgetMs(directory), deadline - performance.now()));
}

/** Probe until orchd answers or the deadline passes, reporting the last verdict —
 *  covers the window where it holds the lock but has not finished binding its socket. */
export async function awaitDaemonProbe(directory: OrchDir, deadline: number, getenv: Machine["getenv"]): Promise<DaemonProbe> {
  return untilReached(
    () => probeDaemon(directory, getenv, probeBudget(directory, deadline)),
    (verdict) => verdict === "answered",
    deadline,
    daemonConnectPollMs(directory),
  );
}

/** A probe that went unanswered: it never reached a command, so nothing was done. */
export function probeSilence(directory: OrchDir): DaemonSilence {
  return { stage: "connect", timeoutMs: probeBudgetMs(directory) };
}

/** What became of the command when orchd went silent, by how far its request got. */
const SILENT_OUTCOME: Record<DaemonSilence["stage"], string> = {
  connect: "so this command did nothing; run it again",
  response: "after it took the request, so it may have done it; check its effect before you run it again",
};

/** What orch says instead of killing a daemon it merely could not reach in time. */
export function starvedDaemonRefusal(directory: OrchDir, lockPid: number | undefined, silence: DaemonSilence): string {
  const owner = lockPid === undefined ? "orchd" : `orchd pid ${lockPid}`;
  return `${owner} did not answer within ${silence.timeoutMs}ms, ${SILENT_OUTCOME[silence.stage]}. `
    + `orchd was NOT stopped — a timeout is no proof it died. orchd is busy: read ${logFile(directory)}`;
}

/** How far back the log is read for the one line that says why orchd went. */
const LOG_TAIL_BYTES = 4_096;

/** One record as one line a human reads: its event, and the message a crash carries. */
function describeRecord(record: LogRecord): string {
  const message = record.fields?.message;
  return typeof message === "string" ? `${record.event}: ${collapse(message)}` : record.event;
}

/** What orchd logged last, read from the tail so a long log stays cheap. */
export function lastDaemonEvent(directory: OrchDir): string | null {
  const file = logFile(directory);
  try {
    const size = statSync(file).size;
    const from = Math.max(0, size - LOG_TAIL_BYTES);
    const tail = Buffer.alloc(size - from);
    const handle = openSync(file, "r");
    try {
      readSync(handle, tail, 0, tail.length, from);
    } finally {
      closeSync(handle);
    }
    // filter first: an all-blank tail must read as "orchd logged nothing", not as an empty line.
    const lines = tail.toString("utf8").trimEnd().split(/\r?\n/).filter(Boolean);
    for (const line of [...lines].reverse()) {
      try {
        const parsed: unknown = JSON.parse(line);
        const record = LOG_RECORD.safeParse(parsed);
        if (record.success && record.data.proc === "orchd") return describeRecord(record.data);
      } catch { /* malformed tail line */ }
    }
    return null;
  } catch {
    return null;
  }
}

/** What orch says when nothing answered and no process was alive to answer. The pid
 *  is knowable without waiting, so a departed daemon must never be reported as a
 *  timeout: that wording sends the operator to the log to learn what orch already knew. */
function departedDaemonRefusal(directory: OrchDir, lockPid: number | undefined): string {
  const owner = lockPid === undefined ? "orchd holds no lock and nothing answered" : `orchd pid ${lockPid} is not running`;
  const lastEvent = lastDaemonEvent(directory);
  return `${owner}; its endpoint is stale, not busy. ${lastEvent ? `orchd last logged ${lastEvent}. ` : ""}`
    + `Start a fresh one with 'orch daemon start'; ${logFile(directory)} has the rest.`;
}

/** The lock's pid, but only while that process is running. A dial that times out
 *  with none leaves nothing that could have been starved: orchd is gone. */
export function liveDaemonPid(directory: OrchDir, getenv: Machine["getenv"]): number | undefined {
  const lockPid = daemonLockPid(directory, getenv);
  return lockPid !== undefined && pidAlive(lockPid) ? lockPid : undefined;
}

/** Why orchd stayed silent past its budget — a live daemon starved, or a departed one. */
export function unreachableRefusal(directory: OrchDir, silence: DaemonSilence, getenv: Machine["getenv"]): string {
  const lockPid = daemonLockPid(directory, getenv);
  return lockPid !== undefined && pidAlive(lockPid)
    ? starvedDaemonRefusal(directory, lockPid, silence)
    : departedDaemonRefusal(directory, lockPid);
}

/** orchd's silence as text a human should read, or null when it answers. */
export async function daemonOutage(directory: OrchDir, getenv: Machine["getenv"]): Promise<string | null> {
  const probe = await probeDaemon(directory, getenv);
  if (probe === "answered") return null;
  if (probe === "unreachable") return unreachableRefusal(directory, probeSilence(directory), getenv);
  return `orchd is not listening (${directory}); run 'orch daemon start'`;
}

/** Stop a daemon that holds the lock while nothing listens on its endpoints, so a fresh
 *  one can take it. Callers owe a `not-listening` verdict first — never a timeout.
 *  Announced: a daemon killed in silence is indistinguishable from one that crashed. */
export async function terminateWedgedDaemon(directory: OrchDir, logger: Logger, lockPid: number, graceMs: number, exitPollMs: number, getenv: Machine["getenv"]): Promise<void> {
  const wedged = provenDaemonPid(directory, getenv);
  if (wedged === undefined) throw new Error(unprovenLockRefusal(directory, lockPid));
  logger.warn("daemon.wedged-stopping", { pid: wedged });
  process.stdout.write(`orchd pid ${wedged} holds the lock but did not answer; stopping it\n`);
  await terminateDaemon(wedged, graceMs, exitPollMs);
}

/** Reach orchd, starting one when nothing holds its lock. THROWS when it cannot be
 *  reached: whether an unreachable daemon ends the command is the caller's ruling, and
 *  exiting from in here is what killed a spawn that had already placed its panes. */
export async function ensureDaemon(directory: OrchDir, logger: Logger, getenv: Machine["getenv"], environ: Machine["environ"]): Promise<void> {
  const probe = await probeDaemon(directory, getenv);
  if (probe === "answered") return;
  const livePid = liveDaemonPid(directory, getenv);
  // A timeout only leaves liveness unknown while some process is alive to be starved.
  // With none, a stale endpoint file swallowed the dial, and orch owes a fresh daemon
  // rather than a refusal — refusing is what left every later command timing out at a
  // daemon that had been dead for hours.
  if (probe === "unreachable" && livePid !== undefined) throw new Error(starvedDaemonRefusal(directory, livePid, probeSilence(directory)));
  if (livePid !== undefined) {
    // Lock taken but nothing listening: it may still be binding its socket.
    const timeouts = timeoutsOf(directory);
    const graced = await awaitDaemonProbe(directory, performance.now() + timeouts.daemon_bind_grace_ms, getenv);
    if (graced === "answered") return;
    if (graced === "unreachable") throw new Error(starvedDaemonRefusal(directory, livePid, probeSilence(directory)));
    await terminateWedgedDaemon(directory, logger, livePid, timeouts.daemon_wedged_exit_ms, timeouts.exit_poll_ms, getenv);
  } else if (probe === "unreachable") {
    clearDaemonRuntime(directory);
  }
  daemonize(directory, daemonEntrypoint(getenv), environ, []);
  const started = await awaitDaemonProbe(directory, performance.now() + timeoutsOf(directory).daemon_start_grace_ms, getenv);
  if (started === "answered") return;
  if (started === "unreachable") throw new Error(unreachableRefusal(directory, probeSilence(directory), getenv));
  throw new DaemonAbsentError(directory, lastDaemonEvent(directory));
}

/** Reach orchd, or warn and carry on. For the commands specified to work with the
 *  daemon absent, where its silence costs its rows and never the whole command. */
export async function ensureDaemonOrWarn(directory: OrchDir, logger: Logger, getenv: Machine["getenv"], environ: Machine["environ"]): Promise<void> {
  try {
    await ensureDaemon(directory, logger, getenv, environ);
  } catch (error: unknown) {
    const message = errorMessage(error);
    logger.warn("daemon.unavailable", { error: message });
    process.stdout.write(`warning: ${message}\n`);
  }
}

/** Translate daemon liveness failures once at the command boundary. */
export function translateDaemonError(directory: OrchDir, error: unknown, getenv: Machine["getenv"]): unknown {
  if (error instanceof DaemonAbsentError) return new Error(`orch daemon unavailable; ${error.lastEvent === null ? "run 'orch daemon start'" : "orchd did not start"}: ${errorMessage(error)}`);
  if (error instanceof DaemonUnreachableError) return new Error(unreachableRefusal(directory, error.silence, getenv));
  return error;
}

/** Register a driving session and return the identity issued by the daemon. */
export async function rpcRegisterSession(machine: Machine, orchDir: OrchDir, logger: Logger, timeoutMs: number, label?: string): Promise<RegisterSessionResponse> {
  try {
    await ensureDaemon(orchDir, logger, machine.getenv, machine.environ);
    const identity = await rpcCall(orchDir, "register-session", sessionClaim(machine, orchDir, label), timeoutMs, machine.getenv);
    if (identity.registrationWarning) {
      logger.warn("daemon.registration-warning", { warning: identity.registrationWarning });
      process.stdout.write(`warning: ${identity.registrationWarning}\n`);
    }
    return identity;
  } catch (error: unknown) {
    throw translateDaemonError(orchDir, error, machine.getenv);
  }
}
