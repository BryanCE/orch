import type { OrchDir } from "../../../types/core.ts";
import * as filesystem from "node:fs";
import { liveDaemonRegistration, onOsSide, readDaemonCode, readDaemonLock, readDaemonRegistration } from "../../../daemon/client/process.ts";
import { daemonDiscoveryFiles, daemonRuntimeFiles } from "../../../daemon/client/runtime-files.ts";
import { pidAlive } from "../../../util.ts";
import { hostOs } from "../../../host.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import type { Machine } from "../../../machine.ts";

/** Verify the machine declaration independently from any project's ORCH_DIR. */
export function checkDaemonRegistration(getenv: Machine["getenv"]): CheckResult {
  const registration = readDaemonRegistration(getenv);
  if (!registration) {
    return { id: "orchd-registration", label: "orchd registration", status: "ok", detail: "no daemon is registered on this machine" };
  }
  if (liveDaemonRegistration(getenv)) {
    return {
      id: "orchd-registration",
      label: "orchd registration",
      status: "ok",
      detail: `live-and-registered daemon (pid ${registration.pid}) at socket ${registration.socket}; token ${registration.token}`,
    };
  }
  return {
    id: "orchd-registration",
    label: "orchd registration",
    status: "warn",
    detail: `registered-but-dead daemon (pid ${registration.pid}) at socket ${registration.socket}; token ${registration.token}`,
    fix: {
      description: "Remove the dead orchd machine registration",
      destructive: true,
      apply() {
        filesystem.rmSync(daemonDiscoveryFiles(getenv).registration, { force: true });
      },
    },
  };
}

/**
 * Which OS sides orch can actually run something on, checked against the side
 * the live daemon says it is hosted on.
 *
 * Cross-OS execution is a backend — start, is-alive, kill — never a peer daemon.
 * A side with no executor is one nothing can run on, and that is an answer this
 * check states plainly: not a crash, and not a silently empty list that reads as
 * "there is nothing over there".
 */
export function checkOsExecutors(getenv: Machine["getenv"]): CheckResult {
  const id = "os-executors";
  const label = "OS-side executors";
  const here = hostOs();
  const registration = liveDaemonRegistration(getenv);
  if (!registration) {
    return { id, label, status: "ok", detail: `orch runs processes on the ${here} side; no daemon is registered on this machine` };
  }
  // Ask the daemon's own side whether it is alive, through that side's executor.
  const alive = onOsSide(registration.osSide, (executor) => executor.isAlive(registration.pid, registration.startToken));
  if (alive.outcome === "answer") {
    return {
      id,
      label,
      status: "warn",
      detail: `the live daemon (pid ${registration.pid}) is hosted on the ${registration.osSide} side: ${alive.text} `
        + `orch on the ${here} side can dial it at ${registration.socket}, but can neither start nor stop it.`,
    };
  }
  return {
    id,
    label,
    status: "ok",
    detail: `orch runs processes on the ${here} side, where the registered daemon (pid ${registration.pid}) is ${alive.value ? "live" : "no longer running"}.`,
  };
}

function readDaemonLockState(orchDir: OrchDir): { lockFile: string; exists: boolean; lock: ReturnType<typeof readDaemonLock> } {
  const lockFile = daemonRuntimeFiles(orchDir).lock;
  const exists = filesystem.existsSync(lockFile);
  return { lockFile, exists, lock: exists ? readDaemonLock(orchDir) : null };
}

export async function checkDaemonPresence(orchDir: OrchDir, getenv: Machine["getenv"]): Promise<CheckResult> {
  await Promise.resolve();
  const { exists, lock } = readDaemonLockState(orchDir);
  if (!exists) {
    return { id: "orchd", label: "orchd presence", status: "ok", detail: "orchd is absent (daemon is optional)" };
  }
  if (!lock) {
    return { id: "orchd", label: "orchd presence", status: "warn", detail: "orchd lock is present but invalid" };
  }
  if (!pidAlive(lock.pid)) {
    return { id: "orchd", label: "orchd presence", status: "warn", detail: `orchd is stale (lock for dead pid ${lock.pid}); run orch daemon start` };
  }
  // Never two daemons at once: two would be two lease tables, two identity
  // spaces and two answers to who holds an agent. The machine registration is
  // what makes that impossible, so doctor checks it held.
  const registered = liveDaemonRegistration(getenv);
  if (registered && registered.pid !== lock.pid) {
    return {
      id: "orchd",
      label: "orchd presence",
      status: "fail",
      detail: `two live daemons: pid ${lock.pid} holds the lock in ${orchDir}, while the machine registration names pid ${registered.pid} (store ${registered.orchDir}). `
        + `Stop one - 'orch daemon stop' talks to the registered daemon.`,
    };
  }
  return { id: "orchd", label: "orchd presence", status: "ok", detail: `orchd is running (pid ${lock.pid})` };
}

export async function checkDaemonStaleness(orchDir: OrchDir): Promise<CheckResult> {
  await Promise.resolve();
  const code = readDaemonCode(orchDir);
  if (code === null) return { id: "orchd-staleness", label: "orchd code", status: "skip", detail: "orchd is not running" };
  switch (code.state) {
    case "current":
      return { id: "orchd-staleness", label: "orchd code", status: "ok", detail: `orchd code is current (${code.hash})` };
    case "stale":
      return { id: "orchd-staleness", label: "orchd code", status: "warn", detail: `orchd code is stale (lock ${code.running}, disk ${code.disk}); run orch daemon reload` };
    default: {
      const exhaustive: never = code;
      return exhaustive;
    }
  }
}

/** Every lock that names no live daemon is stale, and every stale lock is removable —
 *  leaving one behind is what refuses the next `orch daemon start` forever. */
function staleLockResult(lockFile: string, why: string): CheckResult {
  return {
    id: "orchd-lock",
    label: "orchd lock",
    status: "fail",
    detail: `stale orchd lock ${lockFile} (${why})`,
    fix: {
      description: `Remove stale orchd lock ${lockFile} (${why})`,
      apply() {
        filesystem.rmSync(lockFile, { force: true });
      },
    },
  };
}

export async function checkDaemonLock(orchDir: OrchDir): Promise<CheckResult> {
  await Promise.resolve();
  const { lockFile, exists, lock } = readDaemonLockState(orchDir);
  if (!exists) {
    return { id: "orchd-lock", label: "orchd lock", status: "ok", detail: "no orchd lock" };
  }
  if (!lock) return staleLockResult(lockFile, "names no verifiable daemon");
  if (pidAlive(lock.pid)) {
    return { id: "orchd-lock", label: "orchd lock", status: "ok", detail: `lock belongs to live pid ${lock.pid}` };
  }
  return staleLockResult(lockFile, `dead pid ${lock.pid}`);
}

/** orchd runs this check on itself: it answered the doctor call, so the question is only which
 *  transport it serves. A daemon with no server bound is one nothing can reach. */
export function checkDaemonSocket(transport: string | null): CheckResult {
  if (transport === null) {
    return { id: "orchd-socket", label: "orchd socket", status: "fail", detail: `orchd pid ${process.pid} has no socket bound; try orch daemon start` };
  }
  return { id: "orchd-socket", label: "orchd socket", status: "ok", detail: `orchd pid ${process.pid} answers on ${transport}` };
}
