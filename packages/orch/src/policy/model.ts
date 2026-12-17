import { allowedModelPatterns, matchesModelPattern } from "../settings/read.ts";
import { modelSpec, splitThinkingSuffix } from "./thinking.ts";
import { THINKING_LEVELS } from "../types/policy.ts";
import type { AdapterId, AgentAdapter, ModelCatalogue } from "../types/adapter.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { Machine } from "../machine.ts";

/**
 * The allowlist gate, owned by orch and applied to every harness. A harness
 * resolves a token against its own registry; it never decides whether the token
 * was permitted — that ruling happens once, in the control dispatcher, before
 * any adapter sees the request.
 */

/** Every name a harness gives one model: the spec it takes, and the concrete model an alias runs now. */
export function modelNames(model: HarnessModel): readonly string[] {
  return model.resolved === undefined ? [model.spec] : [model.spec, model.resolved];
}

/** True when the model passes that harness's allowlist under any of its names, so a harness that
 *  renames a model to an alias keeps it allowed. The allowlist always holds the default; no patterns means no restriction. */
export function isAllowedModel(settings: OrchSettings, harness: AdapterId, model: HarnessModel): boolean {
  const patterns = allowedModelPatterns(settings, harness);
  return patterns.length === 0 || modelNames(model).some((name) => matchesModelPattern(patterns, name));
}

export type ModelExpansion =
  | { readonly kind: "listed"; readonly spec: string }
  | { readonly kind: "expanded"; readonly spec: string; readonly from: string }
  | { readonly kind: "ambiguous"; readonly from: string; readonly candidates: readonly string[] }
  | { readonly kind: "unlisted"; readonly from: string };

/** Expand a short model name (`luna`) to the one listed, allowed spec that contains it
 * (`<provider>/gpt-5.6-luna`), and a concrete name to the alias that runs it. A model named
 * exactly beats one that only contains the name. Exactly one match expands; zero is unlisted;
 * more than one is ambiguous and names them. A bare spec that is itself listed, or a harness
 * that enumerates nothing, passes through as listed. */
export function expandModelSpec(
  settings: OrchSettings,
  harness: AdapterId,
  offered: readonly HarnessModel[],
  bare: string,
): ModelExpansion {
  if (offered.length === 0 || offered.some((model) => model.spec === bare)) {
    return { kind: "listed", spec: bare };
  }

  const allowed = offered.filter((model) => isAllowedModel(settings, harness, model));
  const exact = allowed.filter((model) => modelNames(model).includes(bare));
  const needle = bare.toLowerCase();
  const matching = exact.length > 0 ? exact : allowed.filter((model) => modelNames(model).some((name) => name.toLowerCase().includes(needle)));
  const candidates = matching.map((model) => model.spec);
  if (candidates.length > 1) return { kind: "ambiguous", from: bare, candidates: candidates.sort() };
  const spec = candidates[0];
  if (spec !== undefined) return { kind: "expanded", spec, from: bare };
  return { kind: "unlisted", from: bare };
}

/** The handful of listed specs closest to a rejected one, for the refusal message. */
function nearestOffered(offered: readonly HarnessModel[], bare: string): string[] {
  const needle = bare.toLowerCase();
  const near = offered.filter((model) => model.spec.toLowerCase().includes(needle));
  return (near.length ? near : offered).slice(0, 5).map((model) => model.spec);
}

/** What to paste instead of the spec that was refused: one concrete `--model`
 *  argument, the thinking levels orch's ladder accepts after it, and the command
 *  that lists the rest. A refusal that only names what is wrong costs a round trip. */
function correctedSpecHint(harness: AdapterId, candidates: readonly string[]): string {
  const best = candidates[0];
  if (!best) return `run: orch models --harness ${harness}`;
  return `try: --model ${best}[:${THINKING_LEVELS.join("|")}] — full list: orch models --harness ${harness}`;
}

/**
 * Reject a model the harness does not list.
 *
 * Membership in the adapter's OWN registry is the only honest check orch can make:
 * what a valid token looks like is the harness's vocabulary (one wants `provider/id`,
 * another a bare id, a third an alias), so a format rule here would be
 * one harness's grammar imposed on the rest. It is also the strongest check — it is
 * what stops a shorthand reaching a harness resolver that would fuzzy-match it onto
 * whatever registry entry shares a prefix. A harness that enumerates nothing cannot
 * be checked, and orch does not pretend otherwise.
 */
export function assertModelOffered(adapter: AgentAdapter, catalogue: ModelCatalogue, model: string, getenv: Machine["getenv"]): void {
  assertModelListed(adapter.id, adapter.models?.listModels(catalogue, getenv) ?? [], model);
}

/** The same rejection against a catalogue the caller already holds, so a caller that has asked
 *  the harness once never asks again and never sees two different answers. */
export function assertModelListed(harness: AdapterId, offered: readonly HarnessModel[], model: string): void {
  if (!offered.length) return;
  const { bare } = splitThinkingSuffix(model);
  if (offered.some((candidate) => candidate.spec === bare)) return;
  const near = nearestOffered(offered, bare);
  throw new Error(`${harness} does not list model ${bare}; it offers ${near.join(", ")}. ${correctedSpecHint(harness, near)}`);
}

function allowlistRefusal(settings: OrchSettings, harness: AdapterId, offered: readonly HarnessModel[], lead: string): Error {
  const permitted = offered.filter((candidate) => isAllowedModel(settings, harness, candidate)).map((candidate) => candidate.spec);
  return new Error(`${lead} models.allowed.${harness} (${allowedModelPatterns(settings, harness).join(", ")}); ${correctedSpecHint(harness, permitted)}`);
}

/**
 * Admit a model for launch or pin and return the spec the harness actually receives.
 *
 * The one ruling every verb shares: spawn, tile, dispatch, reset, restart, `orch model`
 * and the daemon's own gate all call this and nothing else. A short name (`luna`)
 * expands to the one listed, allowed spec that contains it; more than one match is
 * refused by name, so the caller never guesses. The expanded spec is then held to
 * harness membership and the settings allowlist exactly as a full spec is. A
 * `:effort` suffix rides through untouched.
 */
export function admitModel(settings: OrchSettings, adapter: AgentAdapter, catalogue: ModelCatalogue, model: string, getenv: Machine["getenv"]): string {
  const offered = adapter.models?.listModels(catalogue, getenv) ?? [];
  const { bare, thinking } = splitThinkingSuffix(model);
  const expansion = expandModelSpec(settings, adapter.id, offered, bare);
  if (expansion.kind === "ambiguous") {
    throw new Error(`model ${bare} matches several ${adapter.id} models (${expansion.candidates.join(", ")}); name one. ${correctedSpecHint(adapter.id, expansion.candidates)}`);
  }
  if (expansion.kind === "unlisted") {
    // A short name whose only matches the allowlist excludes is an allowlist refusal,
    // not a listing one: telling the caller "not listed" would send them to a model
    // the next check refuses anyway.
    const excluded = nearestOffered(offered, bare).filter((spec) => spec.toLowerCase().includes(bare.toLowerCase()));
    if (excluded.length > 0) throw allowlistRefusal(settings, adapter.id, offered, `model ${bare} matches only ${excluded.join(", ")}, none in`);
  }
  const spec = expansion.kind === "unlisted" ? bare : expansion.spec;
  assertModelListed(adapter.id, offered, spec);
  if (!isAllowedModel(settings, adapter.id, offered.find((candidate) => candidate.spec === spec) ?? { spec })) throw allowlistRefusal(settings, adapter.id, offered, `model ${spec} is not in`);
  return modelSpec(spec, thinking);
}
