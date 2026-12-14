import type { OrchDir } from "../types/core.ts";
import { and, eq, isNull } from "drizzle-orm";
import { agentEndings, agentHosts, agentProcesses, agents } from "../db/schema.ts";
import { orm } from "./connection.ts";

/** Open process rows joined to each agent's open host and ending state. */
export function openAgentProcessRows(orchDir: OrchDir) {
  return orm(orchDir).select({
    agentId: agentProcesses.agentId,
    host: agentHosts.hostId,
    pid: agentProcesses.pid,
    startToken: agentProcesses.startToken,
    since: agentProcesses.since,
    spawnerId: agents.spawnedBy,
    harnessId: agents.harnessId,
    sessionToken: agents.sessionToken,
    endingAgentId: agentEndings.agentId,
  }).from(agentProcesses)
    .innerJoin(agents, eq(agents.id, agentProcesses.agentId))
    .innerJoin(agentHosts, and(eq(agentHosts.agentId, agentProcesses.agentId), isNull(agentHosts.until)))
    .leftJoin(agentEndings, eq(agentEndings.agentId, agents.id))
    .where(isNull(agentProcesses.until)).all();
}
