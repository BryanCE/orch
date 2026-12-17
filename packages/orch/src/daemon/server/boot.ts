import { computeCodeHash, daemonEntrypoint } from "../client/process.ts";
import type { LockRecord } from "../../protocol/discovery.ts";

/** What this orchd process runs: the file, and that file's hash. The lock, the status reply
 *  and the event log id all state these values. */
export function boot(getenv: (name: string) => string | undefined): Pick<LockRecord, "entrypoint" | "codeHash"> {
  const entrypoint = daemonEntrypoint(getenv);
  return { entrypoint, codeHash: computeCodeHash(entrypoint) };
}
