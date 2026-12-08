// The extension each agent orch launched runs. One row per agent, written with its spawn.
import { eq } from "drizzle-orm";
import { agentExtensions } from "../db/schema.ts";
import { orm } from "./connection.ts";
import { offeredExtension } from "../shared/harness.ts";
import type { AgentAdapter, ExtensionRole } from "../types/adapter.ts";
import type { OrchDir } from "../types/core.ts";

/** Record the extension an agent runs: at its spawn, and again when a restart moves it onto another harness. */
export function setExtension(orchDir: OrchDir, agentId: string, now: number, extension: string): void {
  orm(orchDir).insert(agentExtensions).values({ agentId, extension, setAt: now })
    .onConflictDoUpdate({ target: agentExtensions.agentId, set: { extension, setAt: now } }).run();
}

/** The extension an agent runs: the one its spawn recorded, else its harness's default for an
 *  agent orch did not launch. A recorded one the harness does not offer is malformed. */
export function agentExtension(orchDir: OrchDir, agentId: string, adapter: AgentAdapter): ExtensionRole {
  const row = orm(orchDir).select({ extension: agentExtensions.extension }).from(agentExtensions).where(eq(agentExtensions.agentId, agentId)).get();
  if (row === undefined) return adapter.extensions[0];
  const extension = offeredExtension(adapter, row.extension);
  if (extension === undefined) throw new Error(`Malformed extension for agent ${agentId}: ${JSON.stringify(row.extension)}`);
  return extension;
}
