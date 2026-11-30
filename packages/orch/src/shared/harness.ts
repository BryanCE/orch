import { ADAPTER_IDS, LIFECYCLE_VERBS, type AdapterId, type AgentAdapter, type CompactionLaunch, type CompactionRole, type IntegrationRole, type LifecycleVerb, type ShimRole, type SpawnOpts } from "../types/adapter.ts";

/** A launch that adds nothing, so the harness keeps its own compaction default. */
export const NO_COMPACTION: CompactionLaunch = { env: {}, args: [] };

/** A compaction role that sets one point per launch, for the model the launch starts on.
 *  `launchAt` is what the harness takes to compact at `tokens`.
 *  `envNames` is every name `launchAt`'s env can hold. */
export function launchCompaction(launchAt: (tokens: number) => CompactionLaunch, envNames: readonly string[]): CompactionRole {
  return {
    envNames,
    launch: (points, model) => {
      const tokens = model === undefined ? undefined : points[model];
      return tokens === undefined ? NO_COMPACTION : launchAt(tokens);
    },
  };
}

export function buildInteractiveArgv(command: string, opts: SpawnOpts): string[] {
  return [command, ...(opts.model ? ["--model", opts.model] : [])];
}

export function buildHeadlessArgv(command: string, mode: readonly string[], opts: SpawnOpts, prompt: string): string[] {
  return [command, ...mode, ...(opts.model ? ["--model", opts.model] : []), prompt];
}

/** True when a running session of this harness, on this integration, can change its model. */
export function takesModel(adapter: AgentAdapter, integration: IntegrationRole): boolean {
  return adapter.modelControl !== null || integration.bridge?.takes.includes("model") === true;
}

/** True when the session reports each prompt it takes, which acks a typed prompt. */
export function echoesPrompts(integration: IntegrationRole): boolean {
  return integration.hooks?.reports.includes("prompt") === true;
}

/** The integration the harness offers under `id`, if it offers one. */
export function offeredIntegration(adapter: AgentAdapter, id: string): IntegrationRole | undefined {
  return adapter.integrations.find((integration) => integration.id === id);
}

/** The integration a launch runs: the one `chosen` names, else the harness's first. A name the
 *  harness does not offer is refused with the names it offers. */
export function spawnIntegration(adapter: AgentAdapter, chosen: string | undefined, refuse: (message: string) => Error): IntegrationRole {
  if (chosen === undefined) return adapter.integrations[0];
  const integration = offeredIntegration(adapter, chosen);
  if (integration === undefined) throw refuse(`harness ${adapter.id} has no ${chosen} integration; it offers ${adapter.integrations.map((offered) => offered.id).join(", ")}`);
  return integration;
}

/** The shim role, bound to the adapter that installs and diagnoses it. */
export function shimRole(adapter: ShimRole): ShimRole {
  return {
    installShim: (orchDir, settings, logger, opts) => adapter.installShim(orchDir, settings, logger, opts),
    diagnoseShim: (orchDir, settings, logger) => adapter.diagnoseShim(orchDir, settings, logger),
  };
}

export function isAdapterId(value: unknown): value is AdapterId {
  return typeof value === "string" && ADAPTER_IDS.some((id) => id === value);
}

export function isLifecycleVerb(value: unknown): value is LifecycleVerb {
  return typeof value === "string" && LIFECYCLE_VERBS.some((verb) => verb === value);
}

/** States an adapter may expose through orch's presence protocol. */
export type { AgentState } from "../agent-state.ts";

