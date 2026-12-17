import { logFile } from "../log.ts";
import { EXIT_CODES } from "../protocol/cli.ts";
import * as path from "node:path";
import {
  clearDaemonRuntime,
  daemonEntrypoint,
  daemonStartRefusal,
  liveDaemonRegistration,
  daemonize,
  provenDaemonPid,
  runForeground,
  terminateDaemon,
  unprovenLockRefusal,
} from "../daemon/client/process.ts";
import { DaemonAbsentError, DaemonUnreachableError } from "../daemon/client/wire.ts";
import { rpcCall } from "../daemon/client/rpc.ts";
import { requestUntilAnswered } from "../daemon/client/socket.ts";
import type { GovernedMethod, ParamsOf, ResultOf, RpcMethod } from "../protocol/methods.ts";
import type { Governance } from "../protocol/shapes/caller.ts";
import {
  awaitDaemonProbe,
  daemonConnectPollMs,
  daemonLockPid,
  ensureDaemon,
  liveDaemonPid,
  probeDaemon,
  probeSilence,
  starvedDaemonRefusal,
  terminateWedgedDaemon,
  timeoutsOf,
  translateDaemonError,
  unreachableRefusal,
} from "../daemon/client/reach.ts";
import { errorMessage, pidAlive } from "../util.ts";
import { callerCredential } from "../identity/credential.ts";
import { parseCommand } from "./registry.ts";
import type { ParsedFlags } from "../cli/spec.ts";
import { die } from "./target.ts";
import { usageError } from "../cli/usage.ts";
import type { DaemonStatus, WriteGovernance } from "../types/command.ts";
import type { OrchDir } from "../types/core.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { DaemonClient, Services } from "../types/services.ts";
import { DAEMON_DOWN_OUTPUT, DAEMON_RELOAD_OUTPUT, DAEMON_START_OUTPUT, DAEMON_STOP_OUTPUT } from "../protocol/output/daemon.ts";
import type { z } from "zod";
import type { Machine } from "../machine.ts";

export async function fetchDaemonStatus(orchDir: OrchDir, timeoutMs: number, getenv: Machine["getenv"]): Promise<DaemonStatus> {
  return rpcCall(orchDir, "daemon-status", undefined, timeoutMs, getenv);
}

/** Wait until orchd answers `daemon-status`, and when `previousStartedAt` is given, until it answers with a new start. */
export async function waitForDaemon(orchDir: OrchDir, previousStartedAt?: string): Promise<DaemonStatus> {
  const timeouts = timeoutsOf(orchDir);
  const status = await requestUntilAnswered(orchDir, "daemon-status", undefined, {
    deadline: performance.now() + timeouts.daemon_start_grace_ms,
    timeoutMs: timeouts.daemon_start_attempt_ms,
    pollMs: daemonConnectPollMs(orchDir),
  }, (answer) => !previousStartedAt || answer.startedAt !== previousStartedAt);
  if (status === undefined) throw new Error("timed out waiting for orchd");
  return status;
}

/** The governance a command's parsed flags carry. */
export function governanceFlags(flags: ParsedFlags): WriteGovernance {
  const gov: WriteGovernance = {};
  if (flags.has("--steal")) gov.steal = true;
  if (flags.value("--space") !== undefined) gov.crossSpace = true;
  return gov;
}

/** One write to orchd, carrying the caller's credential; orchd stamps the actor from it. Throws the refusal text a human should read; the caller owns what an unreachable daemon costs. Use {@link writeRpc} when that cost is the whole command. */
export async function callDaemon<M extends GovernedMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, gov: WriteGovernance = {}, timeoutMs?: number): Promise<ResultOf<M>> {
  const directory = services.orchDir;
  timeoutMs ??= services.settings.current().daemon.request_timeout_ms;
  const governance: Governance = {
    caller: callerCredential(services.machine.getenv),
    ...(gov.steal ? { steal: true } : {}),
    ...(gov.crossSpace ? { crossSpace: true } : {}),
  };
  const enriched: ParamsOf<M> = { ...params, ...governance };
  try {
    await ensureDaemon(directory, services.logger, services.machine.getenv, services.machine.environ);
    return await rpcCall(directory, method, enriched, timeoutMs, services.machine.getenv);
  } catch (error: unknown) {
    throw translateDaemonError(directory, error, services.machine.getenv);
  }
}

/** The daemon write whose failure ends the command. */
export async function writeRpc<M extends GovernedMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, gov: WriteGovernance = {}, timeoutMs?: number): Promise<ResultOf<M>> {
  try {
    return await callDaemon(services, method, params, gov, timeoutMs);
  } catch (error: unknown) {
    die(errorMessage(error));
  }
}

/** One read from orchd. Nothing is stamped: a read carries no governance. Throws
 *  the refusal text; the caller owns what an unreachable daemon costs. */
export async function askDaemon<M extends RpcMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, timeoutMs?: number): Promise<ResultOf<M>> {
  const directory = services.orchDir;
  timeoutMs ??= services.settings.current().daemon.request_timeout_ms;
  try {
    await ensureDaemon(directory, services.logger, services.machine.getenv, services.machine.environ);
    return await rpcCall(directory, method, params, timeoutMs, services.machine.getenv);
  } catch (error: unknown) {
    throw translateDaemonError(directory, error, services.machine.getenv);
  }
}

/** The daemon read whose failure ends the command. */
export async function readRpc<M extends RpcMethod>(services: DaemonClient, method: M, params: ParamsOf<M>, timeoutMs?: number): Promise<ResultOf<M>> {
  try {
    return await askDaemon(services, method, params, timeoutMs);
  } catch (error: unknown) {
    die(errorMessage(error));
  }
}

async function startDaemon(orchDir: OrchDir, logger: Services["logger"], foreground: boolean, timeouts: OrchSettings["timeouts"], statusTimeoutMs: number, getenv: Machine["getenv"], environ: Machine["environ"], json = false): Promise<void> {
  const directory = orchDir;
  const global = liveDaemonRegistration(getenv);
  if (global && path.resolve(global.orchDir) !== path.resolve(directory)) {
    die(daemonStartRefusal(global));
  }
  const livePid = liveDaemonPid(directory, getenv);
  // A live lock pid might be a daemon still binding its socket; grace-poll it
  // before judging. No live lock = nothing to wait on.
  const probe = livePid !== undefined ? await awaitDaemonProbe(directory, performance.now() + timeouts.daemon_bind_grace_ms, getenv) : await probeDaemon(directory, getenv);
  if (probe === "answered") {
    const status = await fetchDaemonStatus(directory, statusTimeoutMs, getenv);
    if (json) {
      const output = { running: true, pid: status.pid, started: false } satisfies z.infer<typeof DAEMON_START_OUTPUT>;
      process.stdout.write(JSON.stringify(output) + "\n");
    }
    else process.stdout.write(`already running (pid ${status.pid})\n`);
    return;
  }
  if (probe === "unreachable" && livePid !== undefined) die(starvedDaemonRefusal(directory, livePid, probeSilence(directory)));
  // Nothing is listening: a still-alive lock pid is wedged — terminate it so a fresh
  // instance can take the lock instead of being refused it forever. With no live pid,
  // a dial that timed out hit a departed daemon's endpoint files; reap them.
  if (livePid !== undefined) await terminateWedgedDaemon(directory, logger, livePid, timeouts.daemon_wedged_exit_ms, timeouts.exit_poll_ms, getenv);
  else if (probe === "unreachable") clearDaemonRuntime(directory);
  const entrypoint = daemonEntrypoint(getenv);
  if (foreground) {
    process.exitCode = await runForeground(entrypoint, environ);
    return;
  }
  daemonize(directory, entrypoint, environ, []);
  // Never announce a start the daemon did not make: it exits silently when it
  // cannot take the lock, and its reason is in the log.
  const status = await waitForDaemon(directory).catch((): never =>
    die(`orchd did not answer after start; see ${logFile(directory)}`));
  if (json) {
    const output = { running: true, pid: status.pid, started: true } satisfies z.infer<typeof DAEMON_START_OUTPUT>;
    process.stdout.write(JSON.stringify(output) + "\n");
  }
  else process.stdout.write(`started (pid ${status.pid})\n`);
}

/** How many agents' PTYs orchd holds, or null when it does not answer. */
async function heldAgentCount(orchDir: OrchDir, statusTimeoutMs: number, getenv: Machine["getenv"]): Promise<number | null> {
  try {
    return (await fetchDaemonStatus(orchDir, statusTimeoutMs, getenv)).held;
  } catch {
    return null;
  }
}

/** A stop or a reload ends every agent whose PTY orchd holds, so it goes ahead only when
 *  orchd holds none or the caller said `--yes`. A daemon that does not answer cannot say. */
export function confirmEndsHeld(verb: "stop" | "reload" | "update", held: number | null, confirmed: boolean): void {
  if (confirmed || held === 0) return;
  const rerun = verb === "update" ? "Run 'orch update --yes' to update anyway." : `Run 'orch daemon ${verb} --yes' to ${verb} it anyway.`;
  const one = verb === "update" ? "an update" : `a ${verb}`;
  if (held === null) die(`orchd did not answer, so how many agents it holds is unknown, and ${one} ends every one. ${rerun}`);
  die(`orchd holds ${held} agent${held === 1 ? "" : "s"}, and ${one} ends ${held === 1 ? "it" : "every one"}. ${rerun}`);
}

function endedText(held: number | null): string {
  if (held === null) return "";
  return `, ended ${held} held agent${held === 1 ? "" : "s"}`;
}

async function stopDaemon(orchDir: OrchDir, json: boolean, confirmed: boolean, timeouts: OrchSettings["timeouts"], statusTimeoutMs: number, getenv: Machine["getenv"]): Promise<void> {
  const directory = orchDir;
  const lockPid = daemonLockPid(directory, getenv);
  if (!lockPid || !pidAlive(lockPid)) {
    if (json) {
      const output = { running: false, stopped: false } satisfies z.infer<typeof DAEMON_STOP_OUTPUT>;
      process.stdout.write(JSON.stringify(output) + "\n");
    }
    else process.stdout.write("not running\n");
    return;
  }
  const pid = provenDaemonPid(directory, getenv);
  if (pid === undefined) die(unprovenLockRefusal(directory, lockPid));
  const held = await heldAgentCount(directory, statusTimeoutMs, getenv);
  confirmEndsHeld("stop", held, confirmed);
  await terminateDaemon(pid, timeouts.daemon_stop_exit_ms, timeouts.exit_poll_ms);
  if (pidAlive(pid)) throw new Error(`timed out stopping orchd (pid ${pid})`);
  if (json) {
    const output = { running: false, stopped: true, pid, held } satisfies z.infer<typeof DAEMON_STOP_OUTPUT>;
    process.stdout.write(JSON.stringify(output) + "\n");
  }
  else process.stdout.write(`stopped (pid ${pid}${endedText(held)})\n`);
}

/** Report a daemon that did not answer, in the shape the caller asked for. A `--json`
 *  caller gets JSON on this path too: a parse error is not a diagnosis. */
function reportDaemonDown(json: boolean, reason: string): void {
  if (json) {
    const output = { running: false, reason } satisfies z.infer<typeof DAEMON_DOWN_OUTPUT>;
    process.stdout.write(`${JSON.stringify(output)}\n`);
  } else process.stdout.write(`${reason}\n`);
  process.exitCode = EXIT_CODES.failure.code;
}

async function statusDaemon(orchDir: OrchDir, json: boolean, timeoutMs: number, getenv: Machine["getenv"]): Promise<void> {
  try {
    const status = await fetchDaemonStatus(orchDir, timeoutMs, getenv);
    if (json) process.stdout.write(`${JSON.stringify(status)}\n`);
    else process.stdout.write(`running (pid ${status.pid}, uptime ${status.uptimeSec}s, hash ${status.codeHash}, ${status.socket}${status.tcpEndpoint ? `, ${status.tcpEndpoint}` : ""}, ${status.held} held)\n`);
  } catch (error) {
    // A starved daemon and a departed one both go silent; only its pid tells them apart.
    if (error instanceof DaemonUnreachableError) return reportDaemonDown(json, unreachableRefusal(orchDir, error.silence, getenv));
    if (!(error instanceof DaemonAbsentError)) throw error;
    reportDaemonDown(json, "not running");
  }
}

async function reloadDaemon(orchDir: OrchDir, json: boolean, confirmed: boolean, timeoutMs: number, getenv: Machine["getenv"]): Promise<void> {
  const before = await fetchDaemonStatus(orchDir, timeoutMs, getenv);
  confirmEndsHeld("reload", before.held, confirmed);
  await rpcCall(orchDir, "reload", undefined, timeoutMs, getenv);
  const after = await waitForDaemon(orchDir, before.startedAt);
  if (json) {
    const output = { reloaded: true, pid: after.pid, codeHash: after.codeHash, held: before.held } satisfies z.infer<typeof DAEMON_RELOAD_OUTPUT>;
    process.stdout.write(JSON.stringify(output) + "\n");
  }
  else process.stdout.write(`reloaded (pid ${after.pid}, hash ${after.codeHash}${endedText(before.held)})\n`);
}

export async function cmdDaemon(services: Services, args: string[]): Promise<void> {
  const invocation = parseCommand("daemon", args);
  const { command, flags, positional } = invocation;
  const json = flags.has("--json");
  if (positional.length > 0) throw usageError(invocation);
  const current = services.settings.current();
  switch (command.name) {
    case "start": return startDaemon(services.orchDir, services.logger, flags.has("--fg"), current.timeouts, current.daemon.request_timeout_ms, services.machine.getenv, services.machine.environ, json);
    case "stop": return stopDaemon(services.orchDir, json, flags.has("--yes"), current.timeouts, current.daemon.request_timeout_ms, services.machine.getenv);
    case "status": return statusDaemon(services.orchDir, json, current.daemon.request_timeout_ms, services.machine.getenv);
    case "reload": return reloadDaemon(services.orchDir, json, flags.has("--yes"), current.daemon.request_timeout_ms, services.machine.getenv);
    default: throw usageError(invocation);
  }
}

export async function cmdWork(services: Services, args: string[]) {
  const invocation = parseCommand("work", args);
  const json = invocation.flags.has("--json");
  const pass = invocation.flags.has("--pass");
  if (invocation.positional.length > 0) throw usageError(invocation);
  await ensureDaemon(services.orchDir, services.logger, services.machine.getenv, services.machine.environ);
  if (json) process.stdout.write(JSON.stringify({ pass, accepted: true, daemon: "orchd" }) + "\n");
  else process.stdout.write("orchd is processing the queue.\n");
}

