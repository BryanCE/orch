import { computeCodeHash, daemonEntrypoint } from "../client/process.ts";
import type { LockRecord } from "../../protocol/discovery.ts";

/** What one orchd process runs: the file, and that file's hash. The lock, the status reply
 *  and the event log id all state these values. */
export type BootRecord = Pick<LockRecord, "entrypoint" | "codeHash">;

/** The boot record of this process. orchd's root reads it once and holds it in its state. */
export function boot(getenv: (name: string) => string | undefined): BootRecord {
  const entrypoint = daemonEntrypoint(getenv);
  return { entrypoint, codeHash: computeCodeHash(entrypoint) };
}
