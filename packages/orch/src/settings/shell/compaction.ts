import type { AdapterId } from "../../types/adapter.ts";
import type { CompactionTable, EditingState } from "../../types/settings.ts";
import { readHarnessCatalogue, type HarnessOffers } from "../../setup/composition.ts";
import { concreteModel } from "../../policy/compaction.ts";
import { parseNumberSetting } from "../parse.ts";
import { askChoice, askValue } from "./ask.ts";
import { cancelEdit, editTarget, type Session } from "./state.ts";
import { commitAndFlush } from "./save.ts";
import type { Machine } from "../../machine.ts";

const TOKENS = { kind: "number", whole: true, min: 1 } as const;
const HARNESS_DEFAULT = "harness default";

/** The table with one pair set, or dropped when `tokens` is null so the harness default wins. */
function withPair(table: CompactionTable, harness: AdapterId, model: string, tokens: number | null): CompactionTable {
  const { [model]: _dropped, ...rest } = table[harness] ?? {};
  const models = tokens === null ? rest : { ...rest, [model]: tokens };
  return Object.fromEntries(Object.entries({ ...table, [harness]: models }).filter(([, entries]) => Object.keys(entries ?? {}).length));
}

/** Each concrete model the harness runs, with the aliases that run it now. */
async function concreteModels(harness: AdapterId, offers: HarnessOffers): Promise<Map<string, string[]>> {
  const models = new Map<string, string[]>();
  for (const model of (await readHarnessCatalogue(harness, offers)).models) {
    const aliases = models.get(concreteModel(model)) ?? [];
    if (model.spec !== concreteModel(model)) aliases.push(model.spec);
    models.set(concreteModel(model), aliases);
  }
  return models;
}

/** What a model row shows: its aliases and its point, or why a recorded key does nothing. */
function modelNote(aliases: readonly string[] | undefined, tokens: number | undefined): string {
  if (aliases === undefined) return `${tokens ?? HARNESS_DEFAULT} · not a model the harness runs; unused`;
  const named = aliases.length ? `${aliases.join(", ")} · ` : "";
  return `${named}${tokens ?? HARNESS_DEFAULT}`;
}

/** Empty clears the pair; anything else is a positive token count. */
function tokensRefusal(input: string): string | undefined {
  if (!input.trim()) return undefined;
  const parsed = parseNumberSetting(TOKENS, input.trim());
  return parsed.ok ? undefined : parsed.reason;
}

/** The enabled harness to edit: asked only when more than one takes a compaction point. */
async function pickHarness(session: Session, harnesses: readonly AdapterId[]): Promise<AdapterId | undefined> {
  const picked = harnesses.length === 1 ? harnesses[0] : await askChoice(session, harnesses, undefined);
  return harnesses.find((candidate) => candidate === picked);
}

/** One concrete model, then any recorded key the harness does not run, so that one can be cleared. */
async function pickModel(session: Session, models: ReadonlyMap<string, string[]>, recorded: Readonly<Record<string, number>>): Promise<string | null> {
  const choices = [...new Set([...models.keys(), ...Object.keys(recorded)])];
  const notes = Object.fromEntries(choices.map((model) => [model, modelNote(models.get(model), recorded[model])]));
  return askChoice(session, choices, undefined, notes);
}

/** Pick a harness that takes a compaction point, one of its models, then the token count.
 *  An empty count drops the pair, so that model launches on the harness's own default. */
export async function editCompaction(session: Session, offers: HarnessOffers, editing: EditingState, getenv: Machine["getenv"]): Promise<void> {
  const current = editTarget(session).current();
  const table = current.workers.compact_at_tokens;
  const enabled = current.enabled.adapters;
  const harnesses = (await offers(enabled)).filter((offer) => offer.compaction).map((offer) => offer.id);
  if (!harnesses.length) return cancelEdit(session, editing, "no enabled harness takes a compaction point");
  const id = await pickHarness(session, harnesses);
  if (id === undefined) return cancelEdit(session, editing);
  const recorded = table[id] ?? {};
  const models = await concreteModels(id, offers);
  if (!models.size) return cancelEdit(session, editing, `${id} lists no models`);
  const model = await pickModel(session, models, recorded);
  if (model === null) return cancelEdit(session, editing);
  const typed = await askValue(session, `${id} ${model} compacts at (tokens, empty for ${HARNESS_DEFAULT})`, String(recorded[model] ?? ""), undefined, tokensRefusal);
  if (typed === null) return cancelEdit(session, editing);
  return commitAndFlush(session, editing, withPair(table, id, model, typed.trim() ? Number(typed.trim()) : null), getenv);
}
