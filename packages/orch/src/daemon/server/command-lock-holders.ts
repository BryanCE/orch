// Command locks whose holder died without unlocking. A dead holder sends no event, so the
// liveness pass finds it, drops its locks, and wakes the requests waiting on their patterns.
import { processLiveness } from "../../process-place.ts";
import { lockHolder, releaseCommandLocks, selectAllCommandLocks, type CommandLockRow } from "../../store/command-lock-rows.ts";
import { lockWaiters } from "./waiters.ts";
import type { OrchDir } from "../../types/core.ts";
import type { Here } from "../../protocol/shapes/host.ts";

/** Whether a lock's holder is dead. A holder on a host orch cannot ask right now is unknown, never dead. */
export function holderIsDead(here: Here, directory: OrchDir, row: CommandLockRow): boolean {
  return processLiveness(here, directory, lockHolder(row)) === "dead";
}

/** Release every lock whose holder is dead, and wake the requests waiting on each pattern released. */
export function releaseDeadHolders(here: Here, directory: OrchDir): void {
  for (const row of selectAllCommandLocks(directory)) {
    if (!holderIsDead(here, directory, row)) continue;
    for (const pattern of releaseCommandLocks(directory, lockHolder(row))) lockWaiters.changed(pattern);
  }
}
