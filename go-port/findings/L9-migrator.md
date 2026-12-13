# L9 — How drizzle applies the migration files

## Entry point and source

`packages/orch/src/store/connection.ts:9` imports exactly:

```ts
import { migrate } from "drizzle-orm/node-sqlite/migrator";
```

That resolves to `node_modules/drizzle-orm/node-sqlite/migrator.js` (package export); it imports `readMigrationFiles` from `../migrator.js` and `migrateSync` from `../sqlite-core/async/session.js` (`node_modules/drizzle-orm/node-sqlite/migrator.js:1-6`). Its full migrator function is:

```js
function migrate(db, config) {
	return migrateSync(readMigrationFiles(config), db.session, config);
}
```

`node_modules/drizzle-orm/migrator.js:7-34`, the full folder reader:

```js
function readMigrationFiles(config) {
	if (fs.existsSync(`${config.migrationsFolder}/meta/_journal.json`)) throw Error("We detected that you have old drizzle-kit migration folders. You must upgrade drizzle-kit and run \"drizzle-kit up\"");
	const migrationFolderTo = config.migrationsFolder;
	const migrationQueries = [];
	const migrations = readdirSync(migrationFolderTo).map((subdir) => ({
		path: join(migrationFolderTo, subdir, "migration.sql"),
		name: subdir
	})).filter((it) => existsSync(it.path));
	migrations.sort((a, b) => a.name.localeCompare(b.name));
	for (const migration of migrations) {
		const migrationPath = migration.path;
		const migrationDate = migration.name.slice(0, 14);
		const query = fs.readFileSync(migrationPath).toString();
		const result = query.split("--> statement-breakpoint").map((it) => {
			return it;
		});
		const millis = formatToMillis(migrationDate);
		migrationQueries.push({
			sql: result,
			bps: true,
			folderMillis: millis,
			hash: crypto.createHash("sha256").update(query).digest("hex"),
			name: migration.name
		});
	}
	return migrationQueries;
}
```

The source path is `node_modules/drizzle-orm/migrator.js`; helper `formatToMillis` is in `node_modules/drizzle-orm/migrator.utils.js:2-9`.

## Applied-migration record and run decision

`node_modules/drizzle-orm/sqlite-core/async/session.js:177-191` uses the default table name `__drizzle_migrations`. Its exact create statement (interpolated table identifier is `__drizzle_migrations`) is:

```sql
CREATE TABLE IF NOT EXISTS `__drizzle_migrations` (
  id INTEGER PRIMARY KEY,
  hash text NOT NULL,
  created_at numeric,
  name text,
  applied_at TEXT
)
```

Columns: `id` is SQLite-assigned primary key; `hash` is SHA-256 digest in lowercase hex; `created_at` is migration folder timestamp in UTC epoch milliseconds; `name` is exact folder name; `applied_at` is current time as `new Date().toISOString()` when inserted (`session.js:208`). Inserts set `hash`, `created_at`, `name`, and `applied_at`; they omit `id`.

`node_modules/drizzle-orm/migrator.utils.js:11-15` defines the exact decision:

```js
function getMigrationsToRun(params) {
	const { localMigrations, dbMigrations } = params;
	const dbNamesSet = new Set(dbMigrations.map((m) => m.name).filter((n) => n !== null));
	return localMigrations.filter((lm) => !lm.name || !dbNamesSet.has(lm.name));
}
```

Thus name alone determines whether a migration was applied; its stored hash and timestamp are not compared. To have drizzle skip a Go-applied migration, Go must insert a record whose `name` is the exact folder name (and should populate the other columns according to their meaning). Conversely, drizzle's records identify applied folders by `name`; a Go reader should use that exact name membership, not treat the hash as the comparison key.

## Hash, timestamp, splitting, transaction

- `node_modules/drizzle-orm/migrator.js:19-28`: `fs.readFileSync(migrationPath).toString()` reads the file as a Buffer and decodes it using Node's default UTF-8; `crypto.createHash("sha256").update(query).digest("hex")` hashes that decoded string (Node encodes the string as UTF-8 for hashing) and stores lowercase hexadecimal. Hash the complete file contents, including separators and line endings, not split SQL statements.
- The folder name is retained verbatim as `name`; its first 14 characters (`name.slice(0, 14)`) are parsed as `YYYYMMDDhhmmss` and passed to `Date.UTC(year, month - 1, day, hour, minute, second)`. That UTC epoch-millisecond number is `created_at` / `folderMillis` (`migrator.js:18,23`; `migrator.utils.js:2-9`).
- SQL is split on the exact literal `--> statement-breakpoint` (`migrator.js:20`). The delimiter itself is removed; each resulting string is run as one statement.
- `migrateSync` executes one `BEGIN` around the entire list of migrations to run and commits after all complete; on any error it issues `ROLLBACK` and rethrows (`node_modules/drizzle-orm/sqlite-core/async/session.js:204-213`). This is one transaction for all pending migrations, not one per migration.
- `connection.ts:364` turns `PRAGMA foreign_keys = ON` on before `applyMigrations` is called (`connection.ts:370-371`). Migration code does not disable foreign-key enforcement; SQLite keeps enforcement enabled during the transaction.

## Pre-migration guard

`packages/orch/src/store/connection.ts:217-221`, quoted:

```ts
function predatesMigrations(db: Orm): boolean {
  const anyTable = db.get(sql`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' LIMIT 1`);
  if (anyTable === undefined) return false;
  return db.get(sql`SELECT name FROM sqlite_master WHERE type = 'table' AND name = '__drizzle_migrations'`) === undefined;
}
```

It returns true if there is a non-SQLite table but no `__drizzle_migrations` table. `applyMigrations` rejects that file before calling drizzle (`connection.ts:251-254`).

## Migration folders and statement counts

The file listing in `packages/orch/drizzle/` contains these folders; counting separator occurrences plus one per file (the reader uses `split`, `migrator.js:20`):

- `20261206222251_fantastic_domino` — 75 statements (`migration.sql`, separators at lines 8-485; `packages/orch/drizzle/20261206222251_fantastic_domino/migration.sql`).
- `20261206234301_dazzling_mach_iv` — 6 statements (`migration.sql`, 5 separators; `packages/orch/drizzle/20261206234301_dazzling_mach_iv/migration.sql`).
- `20261208004208_workable_trish_tilby` — 2 statements (`migration.sql`, 1 separator; `packages/orch/drizzle/20261208004208_workable_trish_tilby/migration.sql`).
- `20261211231207_classy_sersi` — 2 statements (`migration.sql`, 1 separator; `packages/orch/drizzle/20261211231207_classy_sersi/migration.sql`).
