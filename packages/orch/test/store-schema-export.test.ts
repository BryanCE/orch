import { describe, expect, test } from "bun:test";
import { getTableConfig } from "drizzle-orm/sqlite-core";
import { z } from "zod";
import { declaredTables } from "../src/db/tables.ts";
import { SQLITE_TYPES, exportStoreSchema, type StoreTable } from "../scripts/protocol/store-schema.ts";

const storeSchema = z.object({
  tables: z.array(z.object({
    name: z.string(),
    columns: z.array(z.object({
      name: z.string(),
      type: z.enum(SQLITE_TYPES),
      notNull: z.boolean(),
      primaryKey: z.boolean(),
    })),
  })),
});

function exportedTables(): StoreTable[] {
  const exported = exportStoreSchema();
  if ("problems" in exported) throw new Error(exported.problems.join("\n"));
  return storeSchema.parse(JSON.parse(exported.text)).tables;
}

describe("store schema export", () => {
  test("declares all tables in name order and excludes views", () => {
    const tables = exportedTables();
    const expected = declaredTables()
      .map((table) => getTableConfig(table).name)
      .sort((left, right) => left.localeCompare(right));
    expect(tables.map((table) => table.name)).toEqual(expected);
    expect(tables.map((table) => table.name)).not.toContain("task_states");
  });

  test("exports outbox columns in declaration order with the primary key", () => {
    const outbox = exportedTables().find((table) => table.name === "outbox");
    expect(outbox?.columns).toEqual([
      { name: "id", type: "text", notNull: true, primaryKey: true },
      { name: "target", type: "text", notNull: true, primaryKey: false },
      { name: "payload", type: "text", notNull: true, primaryKey: false },
      { name: "state", type: "text", notNull: true, primaryKey: false },
      { name: "attempts", type: "integer", notNull: true, primaryKey: false },
      { name: "created_at", type: "integer", notNull: true, primaryKey: false },
      { name: "next_attempt_at", type: "integer", notNull: true, primaryKey: false },
    ]);
  });

  test("exports composite primary keys", () => {
    const agentHosts = exportedTables().find((table) => table.name === "agent_hosts");
    expect(agentHosts?.columns.filter((column) => column.primaryKey).map((column) => column.name)).toEqual(["agent_id", "since"]);
  });

  test("exports nullable real columns and primary keys", () => {
    const runs = exportedTables().find((table) => table.name === "runs");
    const cost = runs?.columns.find((column) => column.name === "cost");
    expect(cost?.type).toBe("real");
    expect(cost?.notNull).toBe(false);
    expect(runs?.columns.filter((column) => column.primaryKey).map((column) => column.name)).toEqual(["dispatch_id"]);
  });

  test("ends the export with a newline", () => {
    const exported = exportStoreSchema();
    if ("problems" in exported) throw new Error(exported.problems.join("\n"));
    expect(exported.text.endsWith("\n")).toBe(true);
  });
});
