#!/usr/bin/env bun
/**
 * Writes the settings file schemas to protocol/settings-schema.json from the zod schemas in
 * src/settings/schema.ts; zod stays the one source; packages/orch-go validates settings.json and a
 * project's settings file against the file; `bun run protocol` writes it and
 * `bun run check:protocol` checks it.
 */
import { join, resolve } from "node:path";
import { z } from "zod";
import { PROJECT_SETTINGS_FILE_SCHEMA } from "../../src/settings/schema.ts";
import { SETTINGS_JSON_SCHEMA } from "../../src/settings/schema-tree.ts";
import { emit, type Exported } from "./emit.ts";

/** The global file's settings file and a project's settings file, each as its own JSON Schema. */
export function exportSettingsSchema(): Exported {
  return { text: `${JSON.stringify({ global: SETTINGS_JSON_SCHEMA, project: z.toJSONSchema(PROJECT_SETTINGS_FILE_SCHEMA) }, null, 2)}\n` };
}

if (import.meta.main) {
  const packageRoot = resolve(import.meta.dirname, "..", "..");
  emit("settings-schema", { path: join(packageRoot, "protocol", "settings-schema.json"), name: "protocol/settings-schema.json", source: "src/settings/schema.ts" }, exportSettingsSchema());
}
