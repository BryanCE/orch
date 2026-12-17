import { ADAPTER_IDS, LIFECYCLE_VERBS, type AdapterId, type AgentAdapter, type CompactionLaunch, type CompactionRole, type ExtensionRole, type LifecycleVerb, type ShimRole, type SpawnOpts } from "../types/adapter.ts";
import { versionInRange } from "./versions.ts";
import type { AgentState } from "../agent-state.ts";
import type { Machine } from "../machine.ts";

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

/** True when a running session of this harness, on this extension, can change its model. */
export function takesModel(adapter: AgentAdapter, extension: ExtensionRole): boolean {
  return adapter.modelControl !== null || extension.bridge?.takes.includes("model") === true;
}

/** True when the session reports each prompt it takes, which acks a typed prompt. */
export function echoesPrompts(extension: ExtensionRole): boolean {
  return extension.hooks?.reports.includes("prompt") === true;
}

/** The role of a session orch did not launch: it promises no link and reports nothing of orch's, so
 *  only a link it holds speaks for it, and text reaches it through its pane. */
export const NO_EXTENSION: ExtensionRole = { id: "none", bridge: null, hooks: null, supported: null };

/** The extension the harness offers under `id`, if it offers one. */
export function offeredExtension(adapter: AgentAdapter, id: string): ExtensionRole | undefined {
  return adapter.extensions.find((extension) => extension.id === id);
}

/** True when the installed harness is new enough for the extension. A harness that does not say its
 *  version is taken as new enough: the launch itself says what is wrong with it. */
function runsOn(extension: ExtensionRole, installed: string | null): boolean {
  return extension.supported === null || installed === null || versionInRange(installed, extension.supported);
}

/** The extension a launch runs: the one `chosen` names, else the first the installed harness is new
 *  enough for. Refused: a name the harness does not offer, with the names it offers, and a harness
 *  too old for the extension, with the version that extension needs. `commandMs` bounds the command that asks the harness its version. */
export function spawnExtension(adapter: AgentAdapter, chosen: string | undefined, commandMs: number, refuse: (message: string) => Error, getenv: Machine["getenv"]): ExtensionRole {
  const installed = adapter.version?.installed(commandMs, getenv) ?? null;
  const tooOld = (extension: ExtensionRole): Error => refuse(`${adapter.id} ${installed ?? ""} is too old for orch's ${extension.id} extension, which needs ${extension.supported ?? ""}; update ${adapter.id}`);
  if (chosen === undefined) {
    const newest = adapter.extensions.find((extension) => runsOn(extension, installed));
    if (newest === undefined) throw tooOld(adapter.extensions[adapter.extensions.length - 1] ?? adapter.extensions[0]);
    return newest;
  }
  const extension = offeredExtension(adapter, chosen);
  if (extension === undefined) throw refuse(`harness ${adapter.id} has no ${chosen} extension; it offers ${adapter.extensions.map((offered) => offered.id).join(", ")}`);
  if (!runsOn(extension, installed)) throw tooOld(extension);
  return extension;
}

/** The shim role, bound to the adapter that installs and diagnoses it. */
export function shimRole(adapter: ShimRole): ShimRole {
  return {
    installShim: (orchDir, settings, logger, getenv, opts) => adapter.installShim(orchDir, settings, logger, getenv, opts),
    diagnoseShim: (orchDir, settings, logger, getenv) => adapter.diagnoseShim(orchDir, settings, logger, getenv),
  };
}

export function isAdapterId(value: unknown): value is AdapterId {
  return typeof value === "string" && ADAPTER_IDS.some((id) => id === value);
}

export function isLifecycleVerb(value: unknown): value is LifecycleVerb {
  return typeof value === "string" && LIFECYCLE_VERBS.some((verb) => verb === value);
}

/** States an adapter may expose through orch's presence protocol. */
export type { AgentState };

/** How a process's exit reads as a state: a signal or a failing code is error, code 0 is done, null while it has not exited. */
export function exitedState(input: { readonly exitCode?: number; readonly signal?: string }): AgentState | null {
  if (input.signal || (input.exitCode !== undefined && input.exitCode !== 0)) return "error";
  if (input.exitCode === 0) return "done";
  return null;
}

