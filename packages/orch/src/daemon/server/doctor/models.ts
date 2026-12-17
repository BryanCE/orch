import { resolveAdapter } from "../../../adapters/registry.ts";
import { splitThinkingSuffix } from "../../../policy/thinking.ts";
import { repickCommand, signedOutFix } from "../../../shared/prerequisites.ts";
import type { AdapterId, ModelCatalogue } from "../../../types/adapter.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { Machine } from "../../../machine.ts";

/** Confirm a harness still enumerates models and still offers the one orch records as its default.
 *  A harness signed out of its provider enumerates nothing, which is what silently strips every
 *  model choice out of setup. */
export function checkHarnessModels(settings: OrchSettings | null, harness: AdapterId, catalogue: ModelCatalogue, getenv: Machine["getenv"]): CheckResult {
  const id = `models-${harness}`;
  const label = `${harness} models`;
  const adapter = resolveAdapter(harness);
  if (!adapter.models) return { id, label, status: "skip", detail: `${harness} enumerates no catalogue of its own` };

  const offered = adapter.models.listModels(catalogue, getenv);
  if (!offered.length) {
    return { id, label, status: "warn", detail: `${harness} lists no models - ${signedOutFix(harness, adapter.install.signIn ?? null)}` };
  }
  const recorded = settings?.defaults.models[harness];
  if (!recorded) return { id, label, status: "warn", detail: `${harness} offers ${offered.length} models but orch records no default - run: ${repickCommand(harness)}` };

  const { bare } = splitThinkingSuffix(recorded);
  if (!offered.some((model) => model.spec === bare)) {
    return { id, label, status: "fail", detail: `recorded default ${bare} is not among the ${offered.length} models ${harness} now offers - run: ${repickCommand(harness)}` };
  }
  return { id, label, status: "ok", detail: `default ${recorded}, ${offered.length} offered` };
}
