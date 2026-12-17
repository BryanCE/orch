/**
 * How orchd takes and gives up the machine: the one-per-host lock, the machine-wide
 * registration, and the hand-off to a re-executed replacement. Only orchd runs these.
 */
import type { OrchDir } from "../../types/core.ts";
import { spawn } from "node:child_process";
import { mkdirSync, unlinkSync } from "node:fs";
import * as path from "node:path";
import { processStartToken, recordedInstanceIsLive } from "../../process-identity.ts";
import { observedHere } from "../../local-process.ts";
import { createFileExclusively, ensurePrivateDir, errnoCode } from "../../util.ts";
import { hostOs } from "../../host.ts";
import { orchDirAt } from "../../orch-dir.ts";
import { PRIVATE_DIR_MODE } from "../../units.ts";
import { daemonDiscoveryFiles, daemonRuntimeFiles } from "../client/runtime-files.ts";
import { lockHolderIsLive, readDaemonRegistration } from "../client/process.ts";
import type { BootRecord } from "./boot.ts";
import type { DaemonRegistration, DaemonRegistrationResult, SocketProbe } from "../../types/daemon.ts";
import type { LockRecord } from "../../protocol/discovery.ts";
import type { Machine } from "../../machine.ts";

/** Create `file` exclusively with `payload`, evicting a holder `mayEvict` disowns, once.
 * Created atomically: a half-written file reads as no holder, and this code would
 * then evict the live machine-wide one and let a second orchd start (M1/M6).
 * See `createFileExclusively`.
 */
function acquireExclusiveFile(file: string, payload: string, mayEvict: () => boolean): { acquired: boolean; blocked: boolean } {
  const first = claimOrEvict(file, payload, mayEvict);
  const { acquired, blocked } = first.evicted ? claimOrEvict(file, payload, mayEvict) : first;
  return { acquired, blocked };
}

/** One pass at `file`: it is claimed, a holder that stays blocks it, or its disowned holder is evicted. */
function claimOrEvict(file: string, payload: string, mayEvict: () => boolean): { acquired: boolean; blocked: boolean; evicted: boolean } {
  if (createFileExclusively(file, payload)) return { acquired: true, blocked: false, evicted: false };
  if (!mayEvict()) return { acquired: false, blocked: true, evicted: false };
  try {
    unlinkSync(file);
  } catch (unlinkError: unknown) {
    if (errnoCode(unlinkError) !== "ENOENT") return { acquired: false, blocked: false, evicted: false };
  }
  return { acquired: false, blocked: false, evicted: true };
}

/** Atomically claim the machine rendezvous. A recycled or dead (pid,startToken)
 *  is evicted; a live owner always refuses and exposes its socket/token paths. */
export function acquireDaemonRegistration(orchDir: OrchDir, getenv: Machine["getenv"]): DaemonRegistrationResult {
  const runtime = daemonRuntimeFiles(orchDir);
  const startToken = processStartToken(process.pid);
  if (!startToken) throw new Error("cannot register orchd without a process start token");
  const registration: DaemonRegistration = {
    orchDir: orchDirAt(path.resolve(orchDir)),
    pid: process.pid,
    startToken,
    osSide: hostOs(),
    socket: runtime.socket,
    token: runtime.token,
    port: runtime.port,
  };
  const file = daemonDiscoveryFiles(getenv).registration;
  mkdirSync(path.dirname(file), { recursive: true, mode: PRIVATE_DIR_MODE });
  let blockedRegistration: DaemonRegistration | undefined;
  const result = acquireExclusiveFile(file, `${JSON.stringify(registration)}\n`, () => {
    const existing = readDaemonRegistration(getenv);
    if (existing && recordedInstanceIsLive(observedHere(existing.pid, existing.startToken))) {
      blockedRegistration = existing;
      return false;
    }
    return true;
  });
  return result.acquired
    ? { acquired: true, registration }
    : { acquired: false, registration: result.blocked ? blockedRegistration : undefined };
}

export function releaseDaemonRegistration(getenv: Machine["getenv"]): void {
  const existing = readDaemonRegistration(getenv);
  if (!existing || existing.pid !== process.pid || !recordedInstanceIsLive(observedHere(existing.pid, existing.startToken))) return;
  try {
    unlinkSync(daemonDiscoveryFiles(getenv).registration);
  } catch (error: unknown) {
    if (errnoCode(error) !== "ENOENT") throw error;
  }
}

/** A lock whose holder is proven live is never reclaimed, and only a live socket can
 *  still veto reclaiming one that is not. */
function canReclaim(probe: SocketProbe, orchDir: OrchDir): boolean {
  if (lockHolderIsLive(orchDir)) return false;
  try {
    return !probe(daemonRuntimeFiles(orchDir).socket);
  } catch {
    // A failed probe is not proof that another daemon is absent.
    return false;
  }
}

/** Acquire the one-per-host daemon lock. Returns false when another instance owns it. */
export function acquireDaemonLock(orchDir: OrchDir, startedAt: Date, boot: BootRecord, socketProbe: SocketProbe = () => false): boolean {
  ensurePrivateDir(orchDir);
  const file = daemonRuntimeFiles(orchDir).lock;
  const record: LockRecord = {
    pid: process.pid,
    entrypoint: boot.entrypoint,
    codeHash: boot.codeHash,
    startedAt: startedAt.toISOString(),
    startToken: processStartToken(process.pid),
  };

  // Same atomicity requirement as registration: use acquireExclusiveFile.
  return acquireExclusiveFile(file, `${JSON.stringify(record)}\n`, () => canReclaim(socketProbe, orchDir)).acquired;
}

/** Release the daemon lock. Missing locks are already released. */
export function releaseDaemonLock(orchDir: OrchDir): void {
  try {
    unlinkSync(daemonRuntimeFiles(orchDir).lock);
  } catch (error: unknown) {
    if (errnoCode(error) !== "ENOENT") throw error;
  }
}

/** Re-run this entrypoint with unchanged argv, handing the lock to the replacement. */
export function reexecSelf(
  orchDir: OrchDir,
  env: Readonly<Record<string, string | undefined>>, getenv: Machine["getenv"],
): never {
  releaseDaemonLock(orchDir);
  releaseDaemonRegistration(getenv);
  const replacement = spawn(process.execPath, process.argv.slice(1), {
    detached: true,
    env,
    stdio: "inherit",
  });
  replacement.unref();
  process.exit(0);
}
