// Which agents were launched as workers. One row per worker; an agent with no row is a lead.
import { eq } from "drizzle-orm";
import { agentWorkers } from "../db/schema.ts";
import { orm } from "./connection.ts";
import type { OrchDir } from "../types/core.ts";

/** Record that an agent was launched as a worker. Written once, with the agent's spawn. */
export function setWorker(orchDir: OrchDir, agentId: string, now: number): void {
  orm(orchDir).insert(agentWorkers).values({ agentId, setAt: now }).run();
}

/** Whether the agent was launched as a worker. */
export function isWorkerAgent(orchDir: OrchDir, agentId: string): boolean {
  return orm(orchDir).select({ agentId: agentWorkers.agentId }).from(agentWorkers).where(eq(agentWorkers.agentId, agentId)).get() !== undefined;
}
