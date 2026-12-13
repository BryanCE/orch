import { orm, closeAllStores } from "../../../src/store/connection.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { sql } from "drizzle-orm";
import { printCalls } from "../calls.ts";

const [dir] = process.argv.slice(2);
if (dir === undefined) throw new Error("usage: bun connection.ts <orch-dir>");
const db = orm(orchDirAt(dir));
try {
  const schema = db.all(sql`SELECT type, name, tbl_name, sql FROM sqlite_master ORDER BY type, name`);
  const migrations = db.all(sql`SELECT id, hash, created_at, name, applied_at FROM __drizzle_migrations ORDER BY id`);
  printCalls([
    { fn: "schema", args: [], result: schema },
    { fn: "migrations", args: [], result: migrations },
  ]);
} finally {
  closeAllStores();
}
