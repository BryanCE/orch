// The worker header orchd puts on work for an agent it runs, with the rules of the agent's project.
import { getAdapter } from "../../adapters/registry.ts";
import { validProjectSettings, type ProjectSettings } from "../../settings/project.ts";
import { appendedEntries } from "../../settings/append-system.ts";
import { workerPrompt, workerRules } from "../../worker-prompt.ts";
import { storedHeaderContext } from "./agent-policy.ts";
import { agentExtension } from "../../store/extension-rows.ts";
import type { ExtensionRole } from "../../types/adapter.ts";
import type { WorkerHeaderContext } from "../../types/core.ts";
import type { WorkerRequest } from "../../protocol/shapes/caller.ts";
import type { DaemonState } from "./state.ts";

/** Wrap work with the caller context, stored agent context, and project rules. The header speaks to
 * the agent's extension: `launching` names it for an agent whose spawn is not recorded yet.
 * An invalid project file refuses the work, naming the file and key. */
export function workerText(state: DaemonState, agentId: string, project: ProjectSettings, text: string, worker: WorkerRequest, extra: Pick<WorkerHeaderContext, "readOnly"> = {}, launching?: ExtensionRole): string {
  const adapter = worker.harness === null ? undefined : getAdapter(worker.harness);
  const extension = launching ?? (adapter === undefined ? undefined : agentExtension(state.directory, agentId, adapter));
  const settings = validProjectSettings(project);
  const rules = { ...workerRules(settings), appendedEntries: appendedEntries(project, state.services.settings.file, state.services.machine.getenv) };
  return workerPrompt(text, false, extension, { ...worker.context, ...storedHeaderContext(state.directory, agentId), ...extra, ...rules }, state.services.machine.getenv);
}
