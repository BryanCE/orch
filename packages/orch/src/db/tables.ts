import { is } from "drizzle-orm";
import { SQLiteTable } from "drizzle-orm/sqlite-core";
import * as schema from "./schema.ts";

/** Every table the drizzle declarations hold, in declared order. Views are declared there too and are not tables. */
export function declaredTables(): SQLiteTable[] {
  const declared: readonly unknown[] = Object.values(schema);
  return declared.filter((value): value is SQLiteTable => is(value, SQLiteTable));
}
