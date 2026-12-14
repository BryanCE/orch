import { livePresenceHolders, orm, closeAllStores, databasePath, storeFiles, storeRebuildRemedy, storeReplaced } from "../../../src/store/connection.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { sql } from "drizzle-orm";
import { call, printCalls } from "../calls.ts";

const [dir] = process.argv.slice(2);
if (dir === undefined) throw new Error("usage: bun connection.ts <orch-dir>");
const db = orm(orchDirAt(dir));
try {
  const schema = db.all(sql`SELECT type, name, tbl_name, sql FROM sqlite_master ORDER BY type, name`);
  const migrations = db.all(sql`SELECT id, hash, created_at, name, applied_at FROM __drizzle_migrations ORDER BY id`);
  const orchDir = orchDirAt(dir);
  // Closing clears the store's tracked file identity, so the replaced check reads it as unopened.
  closeAllStores();
  printCalls([
    { fn: "schema", args: [], result: schema },
    { fn: "migrations", args: [], result: migrations },
    { fn: "livePresenceHolders", args: [orchDir], result: livePresenceHolders(orchDir) },
    call("databasePath", databasePath, orchDir),
    call("storeFiles", storeFiles, orchDir),
    call("storeRebuildRemedy", storeRebuildRemedy, orchDir),
    call("storeReplaced", storeReplaced, orchDir),
  ]);
} finally {
  closeAllStores();
}
