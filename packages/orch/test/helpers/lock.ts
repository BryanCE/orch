import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { LOCK_RECORD, type LockRecord } from "../../src/protocol/discovery.ts";

const LOCK_FILE = "orchd.lock";

/** A complete lock record; a test names only the fields it is about. The default entrypoint is the
 *  orchd source the preload names, so a lock with the default hash reads as stale code. */
export function lockRecord(fields: Partial<LockRecord> = {}): LockRecord {
  return {
    pid: process.pid,
    codeHash: "old",
    entrypoint: join(import.meta.dir, "..", "..", "src", "daemon", "server", "orchd.ts"),
    startedAt: "2026-01-01T00:00:00.000Z",
    ...fields,
  };
}

/** Writes a lock record into an orch directory, as orchd writes it. */
export function writeLock(orchDir: string, fields: Partial<LockRecord> = {}): void {
  writeFileSync(join(orchDir, LOCK_FILE), JSON.stringify(lockRecord(fields)));
}

/** Reads the lock record an orch directory holds, through the one lock schema. */
export function readLock(orchDir: string): LockRecord {
  return LOCK_RECORD.parse(JSON.parse(readFileSync(join(orchDir, LOCK_FILE), "utf8")));
}
