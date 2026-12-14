// parity: live
import { DatabaseSync } from "node:sqlite";
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { getTableConfig } from "drizzle-orm/sqlite-core";
import { declaredTables } from "../../../../../src/db/tables.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { checkStore } from "../../../../../src/daemon/server/doctor/store.ts";
import { call, printCalls } from "../../../calls.ts";

function makeStore(dir: string, includeMigrations: boolean, omitTable?: string): void {
  mkdirSync(dir, { recursive: true });
  const db = new DatabaseSync(join(dir, "orch.db"));
  try {
    if (includeMigrations) {
      db.exec("CREATE TABLE __drizzle_migrations (applied_at INTEGER)");
      db.exec("INSERT INTO __drizzle_migrations (applied_at) VALUES (1), (2)");
    }
    for (const table of declaredTables().map((entry) => getTableConfig(entry).name)) {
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
  rmSync(base, { recursive: true, force: true });
}
