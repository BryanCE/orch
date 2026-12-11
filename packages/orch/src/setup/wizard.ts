import { intro, outro } from "@clack/prompts";
import { DEFAULT_RUNTIME, ORCH_RUNTIMES, type OrchRuntime } from "../runtimes.ts";
import { splitThinkingSuffix } from "../policy/thinking.ts";
import { modelNames } from "../policy/model.ts";
import { matchesModelPattern } from "../settings/read.ts";
import { THINKING_LEVELS, type ThinkingLevel } from "../types/policy.ts";
import { idOptions, logWarning, promptAutocomplete, promptAutocompleteMultiselect, promptSelect, promptMultiselect } from "./io.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { NotifierChoice } from "../protocol/shapes/machine.ts";
import type { CataloguePicker } from "../types/command.ts";

const MODEL_PICKER_MAX_ITEMS = 15;

/** Pick the JS runtime this install executes under. All three are supported: orch's code is
 * runtime-agnostic, so run it with whichever you have. The one real differentiator is deno's
 * sandbox — under deno the harness shims get scoped filesystem access, an enumerated env
 * allowlist, and no network at all. orch does NOT probe PATH here; the recorded value is
 * always a selection, never inferred from what happens to be installed. Null on cancel. */
export function selectRuntime(): Promise<OrchRuntime | null> {
  return promptSelect(
    "JS runtime for this orch install"
    + " - node: the default, most widely present;"
    + " deno: sandboxed shims (scoped fs + env, no network);"
    + " bun: fastest startup",
    idOptions(ORCH_RUNTIMES),
    DEFAULT_RUNTIME,
  );
}

export function setupIntro(): void {
  intro("orch setup");
}

export function setupOutro(message: string): void {
  outro(message);
}

/** Multi-select every harness to set up; null when the user cancels. */
export function selectAdapters<Id extends string>(adapters: readonly Id[]): Promise<Id[] | null> {
  return promptMultiselect("Select the harnesses you use (space to toggle)", adapters.map((id) => ({ value: id, label: id, hint: "", checked: false })));
}

/** Pick the default harness among the selected set; null when the user cancels. */
export function selectDefaultAdapter<Id extends string>(selected: readonly Id[]): Promise<Id | null> {
  return promptSelect("Default harness for new spawns", idOptions(selected));
}

/** Multi-select every backend to set up; null when the user cancels. */
/** Multi-select the backends in use, pre-checking those orchd found on this machine and the
 *  recommended ones. Null when the user cancels. */
export function selectBackends<Id extends string>(backends: readonly Id[], detected: ReadonlySet<string>, recommended: ReadonlySet<string>): Promise<Id[] | null> {
  return promptMultiselect("Select the backends you use (space to toggle)", backends.map((id) => ({
    value: id,
    label: id,
    hint: recommended.has(id) ? "recommended" : "",
    checked: detected.has(id) || recommended.has(id),
  })));
}

/** Pick the default backend among the selected set; null when the user cancels. */
export function selectDefaultBackend<Id extends string>(selected: readonly Id[], recommended: ReadonlySet<string>): Promise<Id | null> {
  return promptSelect("Default backend for new spawns", idOptions(selected), selected.find((id) => recommended.has(id)));
}

type ModelPicker = (
  mode: "select" | "autocomplete",
  message: string,
  offered: readonly HarnessModel[],
  initial: string,
  maxItems: number,
) => Promise<string | null>;

/** A model row: the harness's own name on every row, not only the focused one, then the spec. */
function modelOption(model: HarnessModel): { value: string; label: string } {
  return { value: model.spec, label: model.label ? `${model.label} · ${model.spec}` : model.spec };
}

const defaultModelPicker: ModelPicker = (mode, message, offered, initial, maxItems) =>
  mode === "autocomplete"
    ? promptAutocomplete(message, offered.map(modelOption), initial, maxItems)
    : promptSelect(message, offered.map(modelOption), initial);

/** Pick the model one harness's spawns launch on, from the models that harness reports it can
 *  run — the prompt names the harness because each has its own vocabulary. Callers must hold a
 *  non-empty catalogue; a harness enumerating nothing is warned about, never prompted for. Large
 *  catalogues use a searchable, bounded view; clearing the query browses them all. Null on cancel. */
export async function selectDefaultModel(
  harnessId: string,
  offered: readonly HarnessModel[],
  suggested: string | undefined,
  pick: ModelPicker = defaultModelPicker,
): Promise<string | null> {
  const specs = offered.map((model) => model.spec);
  const suggestedBare = suggested === undefined ? undefined : splitThinkingSuffix(suggested).bare;
  const initial = suggestedBare !== undefined && specs.includes(suggestedBare) ? suggestedBare : specs[0]!;
  const searchable = offered.length > MODEL_PICKER_MAX_ITEMS;
  const message = searchable
    ? `Default model for ${harnessId} spawns (${offered.length} available; type to search or browse)`
    : `Default model for ${harnessId} spawns`;
  const chosen = await pick(searchable ? "autocomplete" : "select", message, offered, initial, MODEL_PICKER_MAX_ITEMS);
  if (chosen === null) return null;
  return suggested !== undefined && suggestedBare === chosen ? suggested : chosen;
}

const defaultCataloguePicker: CataloguePicker = (mode, message, options, maxItems) =>
  mode === "autocomplete"
    ? promptAutocompleteMultiselect(message, [...options], maxItems)
    : promptMultiselect(message, options.map((option) => ({ ...option, hint: option.hint ?? "" })));

/** The recorded entries that name no model the harness lists, under any of its names. */
function unlistedEntries(offered: readonly HarnessModel[], already: readonly string[]): string[] {
  return already.filter((entry) => !offered.some((model) => modelNames(model).some((name) => matchesModelPattern([entry], name))));
}

/** One multi-select over a harness's catalogue, pre-checking what is already recorded under
 *  any of a model's names, and naming a recorded entry the harness no longer lists. Large
 *  catalogues get the searchable bounded view; clearing the query browses them all. Null on cancel. */
function pickFromCatalogue(
  harnessId: string,
  message: string,
  offered: readonly HarnessModel[],
  already: readonly string[],
  pick: CataloguePicker,
): Promise<string[] | null> {
  const unlisted = unlistedEntries(offered, already);
  if (unlisted.length) logWarning(`${harnessId} no longer lists ${unlisted.join(", ")}. Pick its current name below; this pick replaces the old one.`);
  const checked = new Set(already);
  const options = offered.map((model) => ({ ...modelOption(model), checked: modelNames(model).some((name) => checked.has(name)) }));
  const searchable = offered.length > MODEL_PICKER_MAX_ITEMS;
  return pick(searchable ? "autocomplete" : "multiselect", message, options, MODEL_PICKER_MAX_ITEMS);
}

/** How a catalogue multi-select is driven, which depends on its size. */
function howToPick(offered: readonly HarnessModel[]): string {
  return offered.length > MODEL_PICKER_MAX_ITEMS ? `${offered.length} available; type to search or browse` : "space to toggle";
}

/** Multi-select the models a harness may launch, which is also the quicklist its own picker
 *  cycles. Empty means every model that harness offers stays allowed — orch ships no built-in
 *  restriction. A harness that enumerates nothing has nothing to choose from, so it is
 *  skipped. Null on cancel. */
export function selectAllowedModels(
  harnessId: string,
  offered: readonly HarnessModel[],
  already: readonly string[],
  pick: CataloguePicker = defaultCataloguePicker,
): Promise<string[] | null> {
  return pickFromCatalogue(harnessId, `Models ${harnessId} may spawn, and cycle in its own picker (${howToPick(offered)}, none = allow all)`, offered, already, pick);
}

/** Multi-select the models of one harness that sit on a council, one member per model. The
 *  caller offers only what that harness may launch. Empty seats nobody from it. Null on cancel. */
export function selectCouncilModels(
  harnessId: string,
  offered: readonly HarnessModel[],
  already: readonly string[],
  pick: CataloguePicker = defaultCataloguePicker,
): Promise<string[] | null> {
  return pickFromCatalogue(harnessId, `Council members on ${harnessId}, one per model (${howToPick(offered)}, none = no member on ${harnessId})`, offered, already, pick);
}

/** Pick the thinking effort one council member runs at, starting on the level it has now.
 *  Null on cancel. */
export function selectMemberThinking(
  harnessId: string,
  model: string,
  current: ThinkingLevel,
  pick: typeof promptSelect<ThinkingLevel> = promptSelect,
): Promise<ThinkingLevel | null> {
  return pick(`Thinking level for the ${model} member on ${harnessId}`, idOptions(THINKING_LEVELS), current);
}

/** Multi-select which missing prerequisites to install; null when the user cancels, [] when none are missing. */
export function chooseInstalls(missing: readonly { bin: string; cmd: string }[]): Promise<string[] | null> {
  return promptMultiselect("Select installations", missing.map(({ bin, cmd }) => ({ value: bin, label: bin, hint: cmd })));
}

/** Build notifier rows; unavailable integrations stay visible but cannot be selected. */
export function notifierPromptOptions(choices: readonly NotifierChoice[]): {
  value: string;
  label: string;
  hint: string;
  checked: false;
  disabled?: boolean;
}[] {
  return choices.map((choice) => choice.available
    ? { value: choice.id, label: choice.label, hint: "", checked: false }
    : { value: choice.id, label: `${choice.label} (unavailable)`, hint: choice.remediation, checked: false, disabled: true });
}

/** Multi-select notifiers to configure (none pre-checked); null on cancel. */
export function selectNotifiers(choices: readonly NotifierChoice[]): Promise<string[] | null> {
  return promptMultiselect("Configure notifiers (space to toggle)", notifierPromptOptions(choices));
}
