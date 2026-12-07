import { agentById } from "../../../store/agent-rows.ts";
import { roleOf } from "../../../policy/vocabulary.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { Role } from "../../../types/policy.ts";

/** Whether a rule's `applies_to` names this agent's role. */
export function coversAgent(directory: OrchDir, appliesTo: readonly Role[], agent: string): boolean {
  const row = agentById(directory, agent);
  return row !== null && appliesTo.includes(roleOf(row));
}
