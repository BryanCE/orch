import type { ModelCatalogue } from "../types/adapter.ts";
import { piAdapter } from "./pi.ts";
import { ompAdapter } from "./omp.ts";
import { codexAdapter } from "./codex.ts";
import { claudeAdapter } from "./claude.ts";
import { opencodeAdapter } from "./opencode.ts";
import type { AgentAdapter } from "../types/adapter.ts";
import type { OrchDir } from "../types/core.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { Machine } from "../machine.ts";

const adapters: readonly AgentAdapter[] = [piAdapter, ompAdapter, codexAdapter, claudeAdapter, opencodeAdapter];

/** Return every registered agent adapter in registration order. */
export function allAdapters(): readonly AgentAdapter[] {
  return adapters;
}

/** Start every harness's registry query at once and wait for none of them. orch warms harnesses
 *  the user has not selected and may never select: whether a harness is installed on this machine
 *  is knowable without being asked, and knowing it already is what keeps setup instant. */
export function warmAdapterCatalogues(catalogue: ModelCatalogue): void {
  for (const adapter of adapters) if (adapter.modelWarm) void adapter.modelWarm.warmModels(catalogue);
}

/** Discard every stored catalogue and ask the harnesses again, resolving once they have all
 *  answered. The manual half of the refresh cycle, for a model installed minutes ago. */
export async function refreshAdapterCatalogues(catalogue: ModelCatalogue): Promise<void> {
  catalogue.forget();
  await Promise.all(adapters.map((adapter) => adapter.modelWarm ? adapter.modelWarm.warmModels(catalogue) : Promise.resolve()));
}

/** Rewrite each enabled harness's file that the settings no longer match: the paths written. */
export function syncAdapterSettingsFiles(orchDir: OrchDir, settings: OrchSettings, getenv: Machine["getenv"]): string[] {
  return settings.enabled.adapters.flatMap((id) => {
    const written = getAdapter(id)?.settingsFile?.sync(orchDir, settings, getenv);
    return typeof written === "string" ? [written] : [];
  });
}

/** Find an adapter by id. */
export function getAdapter(id: string): AgentAdapter | undefined {
  return adapters.find((adapter) => adapter.id === id);
}

/** Find an adapter by id, throwing an actionable error for unknown ids. */
export function resolveAdapter(id: string): AgentAdapter {
  const adapter = getAdapter(id);
  if (adapter) return adapter;
  throw new Error(`Unknown adapter "${id}". Supported adapters: ${adapters.map((candidate) => candidate.id).join(", ")}.`);
}
