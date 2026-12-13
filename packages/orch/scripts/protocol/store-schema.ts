#!/usr/bin/env bun
/**
 * Writes the store's tables to protocol/store-schema.json from the drizzle tables in src/db/schema.ts;
 * drizzle stays the one source; packages/orch-go generates its row types from the file;
 * `bun run protocol` writes it and `bun run check:protocol` checks it.
 */
import { getTableConfig } from "drizzle-orm/sqlite-core";
import { join, resolve } from "node:path";
import { declaredTables } from "../../src/db/tables.ts";
import { emit, type Exported } from "./emit.ts";

export const SQLITE_TYPES = ["text", "integer", "real"] as const;
export type SqliteType = (typeof SQLITE_TYPES)[number];
export interface StoreColumn { name: string; type: SqliteType; notNull: boolean; primaryKey: boolean }
export interface StoreTable { name: string; columns: StoreColumn[] }

function isSqliteType(value: string): value is SqliteType {
  return SQLITE_TYPES.some((type) => type === value);
}

export function exportStoreSchema(): Exported {
  const problems: string[] = [];
  const tables: StoreTable[] = declaredTables().map((table) => {
    const config = getTableConfig(table);
    const columns: StoreColumn[] = config.columns.flatMap((column) => {
      const type = column.getSQLType().toLowerCase();
      if (!isSqliteType(type)) {
        problems.push(`${config.name}.${column.name} has the SQLite type ${type}, which the export does not know`);
        return [];
      }
      const primaryKey = column.primary || config.primaryKeys.some(({ columns: keyColumns }) => keyColumns.some((keyColumn) => keyColumn.name === column.name));
      return [{ name: column.name, type, notNull: column.notNull, primaryKey }];
    });
    return { name: config.name, columns };
  }).sort((left, right) => left.name.localeCompare(right.name));
  if (problems.length > 0) return { problems };
  return { text: `${JSON.stringify({ tables }, null, 2)}\n` };
}

if (import.meta.main) {
  const packageRoot = resolve(import.meta.dirname, "..", "..");
  emit("store-schema", { path: join(packageRoot, "protocol", "store-schema.json"), name: "protocol/store-schema.json", source: "src/db/schema.ts" }, exportStoreSchema());
}
