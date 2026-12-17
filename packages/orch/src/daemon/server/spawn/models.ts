import { agentSettings, globalSettings } from "../project-settings.ts";
// The launch decisions only an adapter can make: the command a harness launches under, and
// whether orch's model policy admits a model on it, checked against orchd's own catalogue.
import { linkTakes } from "../../../control/agent-links.ts";
import { resolveAdapter } from "../../../adapters/registry.ts";
import { admitModel } from "../../../policy/model.ts";
import { spawnExtension, takesModel } from "../../../shared/harness.ts";
import { agentExtension } from "../../../store/extension-rows.ts";
import { normalizeControlTarget } from "../../../control/normalize-target.ts";
import { agentIdFromRow } from "../../../shared/agent-id.ts";
import { SpawnRefusalError } from "../../../refusal.ts";
import { errorMessage } from "../../../util.ts";
import type { AdapterId, AgentAdapter, ExtensionRole, ModelCatalogue } from "../../../types/adapter.ts";
import type { OfferedModels } from "../../../policy/compaction.ts";
import type { LaunchPolicy, ThinkingLevel } from "../../../types/policy.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { DaemonState } from "../state.ts";
import type { Machine } from "../../../machine.ts";

/** The adapter for a harness id, or a refusal naming the supported ones. */
/** The models each harness offers now, read from orchd's catalogue. */
export function offeredModels(catalogue: ModelCatalogue, getenv: Machine["getenv"]): OfferedModels {
  return (harness) => resolveAdapter(harness).models?.listModels(catalogue, getenv) ?? [];
}

export function resolveAdapterOrDie(id: string): AgentAdapter {
  try {
    return resolveAdapter(id);
  } catch (error: unknown) {
    throw new SpawnRefusalError(errorMessage(error));
  }
}

/** The argv a restart under `launch` runs: the harness's worker launch when it has one. The
 *  harness may write its launch config under `orchDir`. */
export function launchArgv(
  adapter: AgentAdapter,
  launch: LaunchPolicy,
  tuning: { readonly model?: string; readonly thinking?: ThinkingLevel },
  orchDir: OrchDir,
): readonly string[] {
  const opts = { ...tuning, allowedModels: launch.allowedModels, tools: launch.tools, workers: launch.workers, orchDir };
  return adapter.workerLaunch?.restrictedInteractiveArgv(opts) ?? adapter.interactiveArgv(opts);
}

/** Enforce orch's model policy at the launch's side-effect gate and return the spec the launch
 *  runs on: a short name comes back expanded, a full spec comes back as is. */
export function admitLaunchModel(settings: OrchSettings, adapterId: AdapterId, catalogue: ModelCatalogue, model: string, getenv: Machine["getenv"]): string {
  const adapter = resolveAdapterOrDie(adapterId);
  try {
    return admitModel(settings, adapter, catalogue, model, getenv);
  } catch (error: unknown) {
    throw new SpawnRefusalError(errorMessage(error));
  }
}

/** The model as `harness` names it: `<harness>/<model>` is `<model>` to that harness. */
function modelOn(harness: AdapterId, model: string): string {
  return model.startsWith(`${harness}/`) ? model.slice(harness.length + 1) : model;
}

/** Another enabled harness that admits `model`, and the model in its own vocabulary. */
function otherHarnessFor(settings: OrchSettings, catalogue: ModelCatalogue, current: AdapterId, model: string, getenv: Machine["getenv"]): { harness: AdapterId; model: string } | undefined {
  for (const harness of settings.enabled.adapters) {
    if (harness === current) continue;
    try {
      return { harness, model: admitModel(settings, resolveAdapterOrDie(harness), catalogue, modelOn(harness, model), getenv) };
    } catch {
      continue;
    }
  }
  return undefined;
}

/** Admit a model for a running agent, which keeps its harness. A refusal names the harness that offers it. */
export function admitAgentModel(settings: OrchSettings, adapterId: AdapterId, catalogue: ModelCatalogue, model: string, name: string, getenv: Machine["getenv"]): string {
  try {
    return admitModel(settings, resolveAdapterOrDie(adapterId), catalogue, model, getenv);
  } catch (error: unknown) {
    const other = otherHarnessFor(settings, catalogue, adapterId, model, getenv);
    const hint = other === undefined
      ? ""
      : ` ${name} runs ${adapterId}, and only a restart changes its harness. Run orch restart ${name} --harness ${other.harness} --model ${other.model}, then try again.`;
    throw new SpawnRefusalError(`${errorMessage(error)}${hint}`);
  }
}

/** `admit-model`: the spec a model runs as on a harness, admitted by orchd's policy and catalogue,
 *  and whether a running session of that harness can change its model. Naming an agent asks
 *  for the running-agent refusal, which points at the harness that offers the model. */
export function admitModelFor(state: DaemonState, params: ParamsOf<"admit-model">): ResultOf<"admit-model"> {
  const { models } = state.services;
  const current = params.agent === null ? globalSettings(state) : agentSettings(state, params.agent);
  const model = params.agent === null
    ? admitLaunchModel(current, params.harness, models, params.model, state.services.machine.getenv)
    : admitAgentModel(current, params.harness, models, params.model, params.agent, state.services.machine.getenv);
  // A running agent driven through a link orchd holds takes a new model when its link does.
  const linked = params.agent !== null && linkTakes(state.services.here, state.directory, params.agent, "model");
  const adapter = resolveAdapterOrDie(params.harness);
  return { model, takesModel: takesModel(adapter, pinnedExtension(state, current, adapter, params.agent)) || linked };
}

/** The extension a model pin meets: the named agent's, else the one a launch on these settings runs. */
function pinnedExtension(state: DaemonState, settings: OrchSettings, adapter: AgentAdapter, agent: string | null): ExtensionRole {
  if (agent === null) return spawnExtension(adapter, settings.defaults.extensions[adapter.id], settings.timeouts.adapter_command_ms, (message) => new SpawnRefusalError(message), state.services.machine.getenv);
  return agentExtension(state.directory, agentIdFromRow(normalizeControlTarget(state.services.here, state.directory, agent)), adapter);
}
