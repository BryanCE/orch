import { computeCodeHash, daemonEntrypoint } from "../client/process.ts";
import type { LockRecord } from "../../protocol/discovery.ts";

const entrypoint = daemonEntrypoint();

/** What this orchd process is, read once when it loads: the file it runs, that file's hash, and
 *  when it started. The lock, the status reply and the event log id all state these values. */
export const boot = {
  entrypoint,
  codeHash: computeCodeHash(entrypoint),
  startedAt: new Date(),
} as const satisfies Pick<LockRecord, "entrypoint" | "codeHash"> & { startedAt: Date };
