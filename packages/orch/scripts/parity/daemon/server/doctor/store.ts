// parity: live
import { DatabaseSync } from "node:sqlite";
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { declaredTableNames } from "../../../../../src/db/tables.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { checkStore } from "../../../../../src/daemon/server/doctor/store.ts";
import { closeAllStores } from "../../../../../src/store/connection.ts";
import { call, printCalls } from "../../../calls.ts";

function makeStore(dir: string, includeMigrations: boolean, omitTable?: string): void {
  mkdirSync(dir, { recursive: true });
  const db = new DatabaseSync(join(dir, "orch.db"));
  try {
    if (includeMigrations) {
      db.exec("CREATE TABLE __drizzle_migrations (applied_at INTEGER)");
      db.exec("INSERT INTO __drizzle_migrations (applied_at) VALUES (1), (2)");
    }
    for (const table of declaredTableNames()) {
      if (table !== omitTable) db.exec(`CREATE TABLE \"${table}\" (id TEXT)`);
    }
  } finally {
    db.close();
  }
}

const base = mkdtempSync(join(tmpdir(), "orch-parity-doctor-store-"));
try {
  const absent = join(base, "absent");
  const old = join(base, "old");
  const incomplete = join(base, "incomplete");
  const healthy = join(base, "healthy");
  makeStore(old, false);
  makeStore(incomplete, true, "outbox");
  makeStore(healthy, true);
  printCalls([
    call("CheckStore", (dir: string) => checkStore(orchDirAt(dir)), absent),
    call("CheckStore", (dir: string) => checkStore(orchDirAt(dir)), old),
    call("CheckStore", (dir: string) => checkStore(orchDirAt(dir)), incomplete),
    call("CheckStore", (dir: string) => checkStore(orchDirAt(dir)), healthy),
  ]);
} finally {
  closeAllStores();
  // node:sqlite has no statement finalize, so the store file stays locked on Windows until the statements are collected.
  Bun.gc(true);
  rmSync(base, { recursive: true, force: true });
}
