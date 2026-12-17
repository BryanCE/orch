import { computeCodeHash, daemonEntrypoint } from "../client/process.ts";
import type { LockRecord } from "../../protocol/discovery.ts";

const entrypoint = daemonEntrypoint();

/** What this orchd process runs, read once when it loads: the file, and that file's hash.
 *  The lock, the status reply and the event log id all state these values. */
export const boot = {
  entrypoint,
  codeHash: computeCodeHash(entrypoint),
} as const satisfies Pick<LockRecord, "entrypoint" | "codeHash">;
