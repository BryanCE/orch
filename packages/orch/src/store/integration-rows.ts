// The integration each agent orch launched runs. One row per agent, written with its spawn.
import { eq } from "drizzle-orm";
import { agentIntegrations } from "../db/schema.ts";
import { orm } from "./connection.ts";
import { offeredIntegration } from "../shared/harness.ts";
import type { AgentAdapter, IntegrationRole } from "../types/adapter.ts";
import type { OrchDir } from "../types/core.ts";

/** Record the integration an agent runs: at its spawn, and again when a restart moves it onto another harness. */
export function setIntegration(orchDir: OrchDir, agentId: string, now: number, integration: string): void {
  orm(orchDir).insert(agentIntegrations).values({ agentId, integration, setAt: now })
    .onConflictDoUpdate({ target: agentIntegrations.agentId, set: { integration, setAt: now } }).run();
}

/** The integration an agent runs: the one its spawn recorded, else its harness's default for an
 *  agent orch did not launch. A recorded one the harness does not offer is malformed. */
export function agentIntegration(orchDir: OrchDir, agentId: string, adapter: AgentAdapter): IntegrationRole {
  const row = orm(orchDir).select({ integration: agentIntegrations.integration }).from(agentIntegrations).where(eq(agentIntegrations.agentId, agentId)).get();
  if (row === undefined) return adapter.integrations[0];
  const integration = offeredIntegration(adapter, row.integration);
  if (integration === undefined) throw new Error(`Malformed integration for agent ${agentId}: ${JSON.stringify(row.integration)}`);
  return integration;
}
