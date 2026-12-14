import { writeSettingsDefault, writeSettingsFullTree, writeSettingsModels, writeSettingsAllowedModels, writeSettingsPreferredModels, writeSettingsEnabled, writeSettingsRuntime } from "../settings/write.ts";
import { DEFAULT_RUNTIME, ORCH_RUNTIMES, type OrchRuntime } from "../runtime.ts";
import { signedOutFix } from "../shared/prerequisites.ts";
import { assertModelListed, isAllowedModel, modelNames } from "../policy/model.ts";
import { modelSpec, resolveThinking, splitThinkingSuffix } from "../policy/thinking.ts";
import { allowlistWithDefault } from "../settings/read.ts";
import { consolePrompter, type Prompter } from "./io.ts";
import { selectAdapters, selectDefaultAdapter, selectBackends, selectDefaultBackend, selectDefaultModel, selectAllowedModels, selectCouncilModels, selectMemberThinking, selectRuntime } from "./wizard.ts";
import { errorMessage } from "../util.ts";
import { die } from "../commands/target.ts";
import { SetupFlagError, validateSetupFlag } from "./flags.ts";
import type { SetupOptions } from "./flags.ts";
import { ADAPTER_IDS, type AdapterId } from "../types/adapter.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import { BACKEND_IDS, type BackendId } from "../types/backend.ts";
import type { ResultOf } from "../protocol/methods.ts";
import type { HarnessModelChoices } from "../types/command.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { ThinkingLevel } from "../types/policy.ts";
import type { SettingsManager } from "../types/services.ts";

/** Resolve the setup harness set from a comma-separated flag, the multi-select wizard, or exit. Null on cancel. */
export async function resolveProviderSet<Id extends string>(
  kind: string,
  flagName: string,
  flag: string | undefined,
  ids: readonly Id[],
  interactive: boolean,
  pick: (options: readonly Id[]) => Promise<Id[] | null>,
): Promise<Id[] | null> {
  if (flag !== undefined) {
    const list = [...new Set(flag.split(",").map((id) => id.trim()).filter(Boolean))];
    if (!list.length) die(`${flagName} needs at least one ${kind} id.`);
    return list.map((id) => validateSetupFlag(kind, id, ids));
  }
  if (interactive) {
    const picked = await pick(ids);
    if (picked === null) return null;
    if (!picked.length) die(`Select at least one ${kind}.`);
    return picked;
  }
  die(`orch setup needs ${flagName} <id[,id...]> in non-interactive mode. Supported ${kind}s: ${ids.join(", ")}.`);
}

/** Pick the active default from a selected set: the sole member, the flag/non-interactive first entry, or a prompt. Null on cancel. */
export async function resolveActiveDefault<Id extends string>(
  selected: readonly Id[],
  flagProvided: boolean,
  interactive: boolean,
  pick: (options: readonly Id[]) => Promise<Id | null>,
): Promise<Id | null> {
  const [first] = selected;
  if (selected.length === 1 || flagProvided || !interactive) return first ?? null;
  return pick(selected);
}

/** Resolve repeatable model flags to the selected harnesses without crossing vocabularies. */
export function resolveModelAssignments(flags: readonly string[], harnesses: readonly AdapterId[]): Map<AdapterId, string> {
  const assignments = new Map<AdapterId, string>();
  const bare = flags.filter((value) => !value.includes("="));
  if (bare.length > 0 && harnesses.length !== 1) {
    throw new SetupFlagError(`--model ${bare[0]} is ambiguous across selected harnesses; write --model <harness>=<spec> (selected: ${harnesses.join(", ")}).`);
  }
  for (const value of flags) {
    const separator = value.indexOf("=");
    if (separator === -1) {
      const harness = harnesses[0];
      if (harness !== undefined) assignments.set(harness, value);
      continue;
    }
    const harnessName = value.slice(0, separator);
    const model = value.slice(separator + 1);
    const harness = harnesses.find((id) => id === harnessName);
    if (harness === undefined) {
      throw new SetupFlagError(`--model ${value} names unselected harness "${harnessName}"; selectable harnesses: ${harnesses.join(", ")}.`);
    }
    if (!model) throw new SetupFlagError(`--model ${value} needs a model after "=".`);
    if (assignments.has(harness)) throw new SetupFlagError(`--model for harness ${harness} was provided more than once.`);
    assignments.set(harness, model);
  }
  return assignments;
}

/** Resolve a model flag for EVERY selected harness without crossing vocabularies.
 *  Explicit `harness=model` entries target only that harness; a bare model is used only
 *  when exactly one harness is selected. Null when the user cancels. */
export async function resolveHarnessModels(
  ask: Prompter,
  settings: OrchSettings | null,
  offers: HarnessOffers,
  flags: readonly string[] | string | undefined,
  harnesses: readonly AdapterId[],
  interactive: boolean,
): Promise<(HarnessModelChoices & { readonly offers: Readonly<Record<string, HarnessOffer>> }) | null> {
  const choices: HarnessModelChoices = { defaults: {}, preferred: {}, allowed: {} };
  const readOffers: Record<string, HarnessOffer> = {};
  const modelFlags = typeof flags === "string" ? [flags] : flags ?? [];
  const assignments = resolveModelAssignments(modelFlags, harnesses);
  const listed = interactive ? announced(offers, ask) : offers;
  for (const id of harnesses) {
    const offer = await readHarnessCatalogue(id, listed);
    readOffers[id] = offer;
    const { models: offered, suggested } = offer;
    const targeted = assignments.get(id);
    const chosen = await resolveDefaultModel(ask, { flag: targeted, harnessId: id, suggested, offered, interactive, recorded: settings?.defaults.models[id] });
    if (chosen === null) return null;
    // Blank means the harness is not ready; leaving it unrecorded is what lets setup finish and
    // `orch settings models --harness=<id>` fill it in once the harness can enumerate.
    if (chosen) choices.defaults[id] = chosen;

    if (!interactive || !offered.length) continue;
    // ONE list per harness: the models it may spawn, which is also the quicklist its own
    // picker cycles. Asking for both was asking the same question twice. A prompted harness
    // records what it was given, empty included — that is how an operator clears a list.
    const allowed = await selectAllowedModels(ask, id, offered, settings?.models.allowed[id] ?? []);
    if (allowed === null) return null;
    choices.allowed[id] = allowed;
    choices.preferred[id] = allowed;
  }
  return { ...choices, offers: readOffers };
}

/** The two questions the council picker asks of one harness: which models sit, and the
 *  thinking level each one runs at. */
export interface CouncilPickers {
  readonly models: (harnessId: string, launchable: readonly HarnessModel[], recorded: readonly string[]) => Promise<string[] | null>;
  readonly thinking: (harnessId: string, model: string, current: ThinkingLevel) => Promise<ThinkingLevel | null>;
}

/** The council's two questions as the wizard asks them, through `ask`. */
export function councilPickers(ask: Prompter): CouncilPickers {
  return {
    models: (harnessId, launchable, recorded) => selectCouncilModels(ask, harnessId, launchable, recorded),
    thinking: (harnessId, model, current) => selectMemberThinking(ask, harnessId, model, current),
  };
}

/** Pick the council's lineup harness by harness: the members, from the models that harness
 *  lists and may launch, then each member's thinking level, which starts on the level recorded
 *  for it or on the one a launch of that harness would get. A harness with nothing to offer
 *  keeps what is recorded for it. Null when the user cancels. */
export async function resolveCouncilModels(
  settings: OrchSettings,
  offers: HarnessOffers,
  harnesses: readonly AdapterId[],
  pick: CouncilPickers,
): Promise<OrchSettings["council"]["models"] | null> {
  let lineup = settings.council.models;
  for (const id of harnesses) {
    const launchable = (await readHarnessCatalogue(id, offers)).models.filter((model) => isAllowedModel(settings, id, model));
    if (!launchable.length) continue;
    const recorded = new Map((lineup[id] ?? []).map((model) => {
      const { bare, thinking } = splitThinkingSuffix(model);
      return [bare, thinking];
    }));
    const picked = await pick.models(id, launchable, [...recorded.keys()]);
    if (picked === null) return null;
    const members: string[] = [];
    for (const spec of picked) {
      const names = modelNames(launchable.find((model) => model.spec === spec) ?? { spec });
      const suffix = names.map((name) => recorded.get(name)).find((thinking) => thinking !== undefined);
      const level = await pick.thinking(id, spec, resolveThinking({ modelSuffix: suffix, harness: id, settings }));
      if (level === null) return null;
      members.push(modelSpec(spec, level));
    }
    const { [id]: _replaced, ...others } = lineup;
    lineup = members.length ? { ...others, [id]: members } : others;
  }
  return lineup;
}

/** Tell the operator how to make an installed-but-signed-out harness usable, and what to
 *  run afterwards. Skipping the model prompt is silent otherwise: an empty list looks
 *  like orch forgot to ask. */
function emptyCatalogueHint(harnessId: string, signIn: string | null): string {
  return [
    `Hey - ${harnessId} is installed but lists no models, so it has nothing to spawn with.`,
    `It is not signed in yet, not configured, or its login went stale. No model was recorded for it.`,
    `To fix it: ${signedOutFix(harnessId, signIn)}`,
  ].join("\n");
}

/** What one harness offers, as orchd reports it: the models it lists, the one it suggests, and
 *  whether it takes a compaction point. */
export type HarnessOffer = ResultOf<"harness-catalogues">["catalogues"][number];

/** Ask orchd, which runs the adapters, what these harnesses offer. */
export type HarnessOffers = (harnesses: readonly AdapterId[]) => Promise<readonly HarnessOffer[]>;

/** Ask a harness what it can run, ONCE per setup run — both model prompts read this one answer,
 *  so they can never disagree about what the harness offers. orchd resolves it against the
 *  stored catalogue, so a harness asked before answers without shelling out at all. */
export async function readHarnessCatalogue(harnessId: AdapterId, offers: HarnessOffers): Promise<HarnessOffer> {
  const [offer] = await offers([harnessId]);
  if (offer === undefined) throw new Error(`orchd reported nothing for ${harnessId}`);
  return offer;
}

/** `offers`, saying on the guide rail what it asks and what came back. A harness that lists
 *  nothing is told how to sign in: a model prompt skipped in silence looks like orch forgot to ask. */
export function announced(offers: HarnessOffers, tell: Pick<Prompter, "step" | "warn">): HarnessOffers {
  return async (harnesses) => {
    for (const id of harnesses) tell.step(`asking ${id} which models it can run...`);
    const listed = await offers(harnesses);
    for (const offer of listed) {
      if (offer.models.length) tell.step(`${offer.id} lists ${offer.models.length} models`);
      else tell.warn(emptyCatalogueHint(offer.id, offer.signIn));
    }
    return listed;
  };
}

/** The model spawns of ONE harness launch on: `--model=`, else a pick from what that harness
 * reports it can run, else its own default when non-interactive. The pick opens on the recorded
 * default, so Enter keeps it. orch decides and records; the harness only enumerates. Null when
 * the user cancels, empty when the harness offers nothing and the operator named nothing either. */
interface DefaultModelRequest {
  readonly flag: string | undefined;
  readonly harnessId: AdapterId;
  readonly suggested: string | null;
  readonly offered: readonly HarnessModel[];
  readonly interactive: boolean;
  readonly recorded: string | undefined;
}

async function resolveDefaultModel(
  ask: Prompter,
  { flag, harnessId, suggested: offeredDefault, offered, interactive, recorded }: DefaultModelRequest,
): Promise<string | null> {
  // A harness listing nothing is not signed in. readHarnessCatalogue already said so; asking for
  // a model it cannot resolve would only record a broken one.
  if (flag === undefined && !offered.length) return "";
  const suggested = offeredDefault ?? undefined;
  const chosen = flag ?? (interactive ? await selectDefaultModel(ask, harnessId, offered, recorded ?? suggested) : suggested ?? offered[0]?.spec);
  if (chosen === null) return null;
  if (!chosen) return "";
  try {
    assertModelListed(harnessId, offered, chosen);
  } catch (error: unknown) {
    die(errorMessage(error));
  }
  return chosen;
}

/** Record what a model pick chose. Each map merges over what settings.json holds, so a harness
 *  the pick never asked about keeps every list it had. */
export function recordHarnessModels(settings: SettingsManager, current: OrchSettings, chosen: HarnessModelChoices): void {
  writeSettingsModels(settings, { ...current.defaults.models, ...chosen.defaults });
  writeSettingsPreferredModels(settings, { ...current.models.preferred, ...chosen.preferred });
  writeSettingsAllowedModels(settings, { ...current.models.allowed, ...chosen.allowed });
}

/** Resolve the declared JS runtime from `--runtime`, the wizard, or the no-preference value.
 * Never inferred from PATH or from the runtime orch itself is executing under. Null on cancel. */
export async function resolveRuntime(
  flag: string | undefined,
  interactive: boolean,
  pick: () => Promise<OrchRuntime | null> = selectRuntime,
): Promise<OrchRuntime | null> {
  if (flag !== undefined) return validateSetupFlag("runtime", flag, ORCH_RUNTIMES);
  // Non-interactive expresses no preference, and the recorded value for no preference is node.
  if (!interactive) return DEFAULT_RUNTIME;
  return pick();
}

/** What each of a harness's two model lists was recorded as: the quicklist its own picker
 *  shows, and the gate its spawns are held to. Neither is the other, so both are named. */
function modelListsNote(preferred: readonly string[] | undefined, allowed: readonly string[] | undefined): string {
  const quicklist = preferred?.length ?? 0;
  const gate = allowed?.length ?? 0;
  return `  picker: ${quicklist || "none"}, allowed: ${gate || "all offered"}`;
}

/** Persist the composition selections (runtime, installed sets, active defaults) to settings.json. */
export function recordComposition(
  settings: SettingsManager,
  runtime: OrchRuntime,
  adapters: AdapterId[],
  defaultAdapter: AdapterId,
  backends: BackendId[],
  defaultBackend: BackendId,
  models: HarnessModelChoices,
): void {
  // Record the runtime FIRST: it is a required key with no default, so no other write can
  // produce a valid file until it is present. Re-recording the same value is a no-op change.
  writeSettingsRuntime(settings, runtime);
  // Then the installed sets — writeSettingsDefault validates the default against them.
  writeSettingsEnabled(settings, { adapters, backends });
  writeSettingsDefault(settings, "adapter", defaultAdapter);
  writeSettingsDefault(settings, "backend", defaultBackend);
  // Every launch path resolves its harness's model from here. Recording them is not
  // optional: an install without one fails at the first spawn, including setup's own smoke.
  writeSettingsModels(settings, models.defaults);
  // Two independent lists, two writers: the quicklist a harness shows in its own picker,
  // and the gate its spawns are held to. Neither may stand in for the other.
  writeSettingsPreferredModels(settings, models.preferred);
  writeSettingsAllowedModels(settings, models.allowed);
  // Seed the complete live settings tree only after composition writes have landed.
  writeSettingsFullTree(settings);
  process.stdout.write(
    `Selection recorded in ${settings.file}:\n` +
    `  runtime           = ${runtime}${runtime === "deno" ? "  (sandboxed shims)" : ""}\n` +
    `  adapters          = ${adapters.join(", ")}\n` +
    `  default adapter   = ${defaultAdapter}\n` +
    `  backends          = ${backends.join(", ")}\n` +
    `  default backend   = ${defaultBackend}\n` +
    adapters.map((id) => `  model (${id})${" ".repeat(Math.max(0, 11 - id.length))} = ${models.defaults[id] ?? "(none)"}${modelListsNote(models.preferred[id], allowlistWithDefault(models.allowed[id] ?? [], models.defaults[id]))}\n`).join(""),
  );
}

export interface SetupComposition {
  runtime: OrchRuntime;
  adapters: AdapterId[];
  defaultAdapter: AdapterId;
  backends: BackendId[];
  defaultBackend: BackendId;
  models: HarnessModelChoices;
}

/** What the setup wizard asks orchd: what each harness offers, and which plexers are on this machine. */
export interface SetupProbes {
  readonly offers: HarnessOffers;
  readonly plexers: () => Promise<{ readonly available: ReadonlySet<string>; readonly recommended: ReadonlySet<string> }>;
}

export async function resolveSetupComposition(settings: OrchSettings | null, probes: SetupProbes, options: SetupOptions): Promise<SetupComposition | null> {
  const runtime = await resolveRuntime(options.runtimeFlag, options.interactive);
  if (runtime === null) return null;
  const adapters = await resolveProviderSet("adapter", "--harness", options.adapterFlag, ADAPTER_IDS, options.interactive, selectAdapters);
  if (adapters === null) return null;
  const defaultAdapter = await resolveActiveDefault(adapters, options.adapterFlag !== undefined, options.interactive, selectDefaultAdapter);
  if (defaultAdapter === null) return null;
  let plexerProbe: ReturnType<SetupProbes["plexers"]> | undefined;
  const readPlexers = () => (plexerProbe ??= probes.plexers());
  const pickBackends = async (ids: readonly BackendId[]): Promise<BackendId[] | null> => {
    const { available, recommended } = await readPlexers();
    return selectBackends(ids, available, recommended);
  };
  const backends = await resolveProviderSet("backend", "--plexer", options.backendFlag, BACKEND_IDS, options.interactive, pickBackends);
  if (backends === null) return null;
  const defaultBackend = await resolveActiveDefault(backends, options.backendFlag !== undefined, options.interactive,
    async (ids) => selectDefaultBackend(ids, (await readPlexers()).recommended));
  if (defaultBackend === null) return null;
  const models = await resolveHarnessModels(consolePrompter, settings, probes.offers, options.modelFlags, adapters, options.interactive);
  return models === null ? null : { runtime, adapters, defaultAdapter, backends, defaultBackend, models };
}

/** True while setup has never recorded a harness selection. The caller passes
 * `services.settings.currentOrNull()` because an absent file means "run the wizard", not an error. */
export function compositionUnrecorded(settings: OrchSettings | null): boolean {
  return !settings?.defaults.adapter;
}
