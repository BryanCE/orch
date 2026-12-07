import { installManagerOf, projectSettingsManager } from "../settings/manager.ts";
import { installOnlySettings, projectFilePath, projectSettings, type ProjectSettings } from "../settings/project.ts";
import * as files from "node:fs";
import { allowedModelPatterns, allowlistWithDefault, resolveWithSource } from "../settings/read.ts";
import { NOTIFY_DEFAULT_ON, settingsPath, SETTINGS_DEFAULTS } from "../settings/schema.ts";
import { displaySetting, displayValue, layerLabel, SOURCE_LABELS } from "../settings/display.ts";
import { NOTIFY_STATES } from "../types/settings.ts";
import { buildSelectedNotifyEntries } from "../setup/notifiers.ts";
import { describeSkillPlacement, installSkills } from "../setup/skills.ts";
import { errorMessage, isRecord, valueAtPath } from "../util.ts";
import { validateSetupFlag } from "../setup/flags.ts";
import { parseCommand } from "./registry.ts";
import type { Invocation } from "../cli/spec.ts";
import { usageError } from "../cli/usage.ts";
import { recordHarnessModels, resolveHarnessModels } from "../setup/composition.ts";
import { askDaemon } from "./daemon.ts";
import { setupProbes, timeoutMs } from "./machine.ts";
import { isAdapterId } from "../shared/harness.ts";
import { ADAPTER_IDS, type AdapterId } from "../types/adapter.ts";
import { signedOutFix } from "../shared/prerequisites.ts";
import { BACKEND_IDS } from "../types/backend.ts";
import { isThinkingLevel } from "../policy/thinking.ts";
import { THINKING_LEVELS } from "../types/policy.ts";
import { die } from "./target.ts";
import { registerCaller, whoAmI } from "./self.ts";
import { WRITABLE_SETTINGS_KEY, guardSettingRefusal, agentMayWriteSetting, agentSettingRefusal, allowAgentSetting, disallowAgentSetting } from "../policy/agent-settings.ts";
import { nearestKeys } from "../settings/nearest.ts";
import { SETTINGS_REGISTRY, clearRegisteredSetting, writeNotifyEntries, writeRegisteredSetting } from "../settings/registry.ts";
import { parseSettingValue } from "../settings/parse.ts";
import { APPEND_SYSTEM_KEY, addPromptEntry, clearPromptEntries, promptEntries, promptEntry, removePromptEntry, type PromptEntries, type PromptEntry } from "../settings/append-system.ts";
import { runSettingsEditor } from "../settings/shell/index.ts";
import type { SaveMode } from "../settings/shell/state.ts";
import { UNCHOSEN, type SignerRow } from "../settings/shell/signer-row.ts";
import { currentSigning, setSigner } from "./signer.ts";
import type { NotifierChoice } from "../types/notify.ts";
import type { NotifyEntry, NotifyState, OrchSettings, SettingSource, SettingSpec } from "../types/settings.ts";
import type { DaemonClient, Services, SettingsManager } from "../types/services.ts";
import type { OrchDir } from "../types/core.ts";

/** The effective settings, or a plain-language exit. A load error (invalid settings, a
 *  legacy config.toml) must never reach the user as a stack trace or a partial table. */
function currentSettings(services: Pick<Services, "settings">): OrchSettings {
  try {
    return services.settings.current();
  } catch (error: unknown) {
    die(errorMessage(error));
  }
}

/** Read a raw nested setting so normalized defaults do not claim settings.json provenance. */
function rawSetting(orchDirPath: OrchDir, ...keys: string[]): unknown {
  try {
    let value: unknown = JSON.parse(files.readFileSync(settingsPath(orchDirPath), "utf8"));
    for (const key of keys) {
      if (!isRecord(value) || !(key in value)) return undefined;
      value = value[key];
    }
    return value;
  } catch {
    // Absent or invalid — loadSettings already surfaced any real error before this ran.
    return undefined;
  }
}

function formatValue(value: unknown): string {
  // Rule 11: NULL is not-applicable. An unset setting is not the literal "null" — the one
  // way this printing differs from every other place a settings value is shown.
  if (value === null) return "(none)";
  return displayValue(value);
}

/** One harness's model list as a settings row: its count and specs, or what empty means for it. */
function modelListRow(label: string, harness: string, models: readonly string[], empty: string): string {
  return `  ${`${label} (${harness})`.padEnd(20)}${models.length ? `${models.length}: ${models.join(", ")}` : empty}\n`;
}

function nearestSettingKeys(key: string): string {
  return nearestKeys(key, SETTINGS_REGISTRY.map((setting) => setting.key), 3).join(", ");
}

/** The editor a call opens on a TTY: editing the global file for a bare call, the local file for a
 *  bare `--local`. Null takes the print path, as every other flag and a pipe do. */
export function settingsEditorMode(args: readonly string[], isTTY = process.stdin.isTTY === true): SaveMode["kind"] | null {
  if (!isTTY) return null;
  if (args.length === 0) return "global";
  return args.length === 1 && args[0] === "--local" ? "local" : null;
}

/** A spawned agent or a harness session writes only what `agents.writable_settings` allows,
 *  and in a project only its local file: the global file every project inherits is the user's.
 *  The operator, a raw terminal, is the human. */
async function refuseAgentWrite(services: DaemonClient, key: string, local: boolean): Promise<void> {
  // orch settings skips registration, and orchd counts a raw terminal as the human only once it
  // has a row: a caller orch cannot place is a session, never the operator by default.
  await registerCaller(services);
  if ((await whoAmI(services)).kind === "operator") return;
  const settings = currentSettings(services);
  if (!agentMayWriteSetting(settings, key)) die(agentSettingRefusal(settings, key));
  if (!local && localManagerOf(services) !== null) die(`Without --local, orch settings writes the global file every project inherits, and that file is the user's. An agent writes its own project's file: orch settings ${key} <value> --local. Or ask the user to run: orch settings ${key} <value>`);
}

/** The registry entry for `key`, or an exit that names the nearest real keys. */
function writableSpec(key: string): SettingSpec {
  const spec = SETTINGS_REGISTRY.find((setting) => setting.key === key);
  if (spec === undefined) die(`Unknown setting ${JSON.stringify(key)}. Nearest valid keys: ${nearestSettingKeys(key)}.`);
  if (spec.write === undefined) die(`${key} is read-only; edit it with orch setup.`);
  return spec;
}

/** The project this command acts for: the directory its settings view reads. None when its
 *  settings are the install file's alone, as in the install's own directory. */
function projectDirectoryOf(services: Pick<Services, "settings">): string | null {
  const scope = services.settings.scope;
  return scope.kind === "install" ? null : scope.directory;
}

/** The project file this command shows: its project's, or none for the install file alone. */
function projectFileOf(services: Pick<Services, "settings">): ProjectSettings {
  const install = installManagerOf(services.settings);
  const directory = projectDirectoryOf(services);
  return directory === null ? installOnlySettings(install) : projectSettings(directory, install);
}

/** This directory's project file, or null in the install's own directory, where there is none. */
function localManagerOf(services: Pick<Services, "settings">): SettingsManager | null {
  const install = installManagerOf(services.settings);
  const directory = projectDirectoryOf(services);
  return directory === null || projectFilePath(directory, install) === null ? null : projectSettingsManager(directory, install);
}

/** This directory's project file for `--local`, or an exit in the install's own directory, where there is none. */
function requiredLocalManager(services: Pick<Services, "settings">): SettingsManager {
  let manager: SettingsManager | null;
  try { manager = localManagerOf(services); } catch (error: unknown) { die(errorMessage(error)); }
  if (manager === null) die(`This directory holds the global file, so it has no local file. Drop --local.`);
  return manager;
}

/** The file a write of `spec` lands in: the global file, or with `--local` this project's file. */
function settingsTarget(services: Pick<Services, "settings">, spec: SettingSpec, local: boolean): SettingsManager {
  if (!local) return installManagerOf(services.settings);
  if (spec.scope === "install") die(`${spec.key} is global only: it spans every project, so a project file cannot hold it. Drop --local.`);
  return requiredLocalManager(services);
}

/** The one key allow or disallow names: registered, writable, not the allow list itself, and the caller is the human. */
async function allowTarget(services: DaemonClient, invocation: Invocation): Promise<string> {
  const key = invocation.positional[0];
  if (key === undefined || invocation.positional.length !== 1) throw usageError(invocation);
  writableSpec(key);
  const refusal = guardSettingRefusal(key);
  if (refusal !== null) die(refusal);
  await refuseAgentWrite(services, WRITABLE_SETTINGS_KEY, false);
  return key;
}

function writeAgentWritable(services: Pick<Services, "settings">, keys: readonly string[]): void {
  try { writeRegisteredSetting(services.settings, WRITABLE_SETTINGS_KEY, keys); } catch (error: unknown) { die(errorMessage(error)); }
  process.stdout.write(`agents may write: ${keys.length ? keys.join(", ") : "(none)"}\n`);
}

/** `orch settings allow <key>`: let an agent write that setting. */
async function settingsAllow(services: DaemonClient, invocation: Invocation): Promise<void> {
  const key = await allowTarget(services, invocation);
  writeAgentWritable(services, allowAgentSetting(currentSettings(services), key));
}

/** `orch settings disallow <key>`: the human alone writes that setting again. */
async function settingsDisallow(services: DaemonClient, invocation: Invocation): Promise<void> {
  const key = await allowTarget(services, invocation);
  writeAgentWritable(services, disallowAgentSetting(currentSettings(services), key));
}

/** The writable key a set or a clear names, the caller cleared to write it, and the file it lands in, labelled. */
async function writeScope(services: DaemonClient, key: string, local: boolean): Promise<{ readonly spec: SettingSpec; readonly target: SettingsManager; readonly where: string }> {
  const spec = writableSpec(key);
  await refuseAgentWrite(services, key, local);
  const target = settingsTarget(services, spec, local);
  return { spec, target, where: `${layerLabel(target)} ${target.file}` };
}

async function setSingleSetting(services: DaemonClient, key: string, input: string, local: boolean): Promise<void> {
  const { spec, target, where } = await writeScope(services, key, local);
  const parsed = parseSettingValue(spec, input);
  if (!parsed.ok) die(`${key}: ${parsed.reason}.`);
  try { writeRegisteredSetting(target, key, parsed.value); } catch (error: unknown) { die(errorMessage(error)); }
  process.stdout.write(`${key} = ${formatValue(parsed.value)} in ${where}\n`);
}

/** `orch settings <key> --clear`: remove the key so it falls back to the next file, then the default. */
async function clearSingleSetting(services: DaemonClient, key: string, local: boolean): Promise<void> {
  const { target, where } = await writeScope(services, key, local);
  try { clearRegisteredSetting(target, key); } catch (error: unknown) { die(errorMessage(error)); }
  process.stdout.write(`${key} cleared in ${where}\n`);
}

function switchDefault(services: Pick<Services, "settings">, key: "adapter" | "backend", value: string): void {
  try {
    if (key === "adapter") writeRegisteredSetting(services.settings, "defaults.adapter", validateSetupFlag(key, value, ADAPTER_IDS));
    else writeRegisteredSetting(services.settings, "defaults.backend", validateSetupFlag(key, value, BACKEND_IDS));
  } catch (error: unknown) {
    die(errorMessage(error));
  }
  process.stdout.write(`default ${key} = ${value}\n`);
}

/**
 * Re-run the per-harness model pickers against the installed set and record the result.
 * Every harness names models in its own vocabulary, so this walks them one at a time: the
 * default it launches on, then the one list that is both what it may launch and what its
 * own picker cycles.
 */
async function settingsModels(services: Services, { flags }: Invocation): Promise<void> {
  const settings = currentSettings(services);
  const enabled = settings.enabled.adapters;
  if (!enabled.length) die("no harnesses are installed - run: orch setup");
  const only = flags.value("--harness");
  const targets = only === undefined ? enabled : [validateSetupFlag("harness", only, enabled)];
  const interactive = process.stdout.isTTY === true;
  const model = flags.value("--model");
  // With no terminal to pick on, only a named model is written; orch never picks one for the user.
  if (!interactive && model === undefined) die("orch settings models needs a terminal to pick on; without one, name the model: --model <harness>=<model>");

  // Catalogues are stored and refreshed on a cycle, so an operator who just installed a model
  // needs a way to say "ask again now" rather than picking from yesterday's list.
  if (flags.has("--refresh")) await askDaemon(services, "catalogue-refresh", undefined, settings.timeouts.adapter_command_ms);
  const chosen = await resolveHarnessModels(settings, setupProbes(services).offers, model, targets, interactive);
  if (chosen === null) return;
  recordHarnessModels(services.settings, settings, chosen);
  printHarnessModels(targets, chosen);
}

type ChosenHarnessModels = NonNullable<Awaited<ReturnType<typeof resolveHarnessModels>>>;

/** Print each harness's recorded default and model list, or why it is unchanged. */
function printHarnessModels(targets: readonly AdapterId[], chosen: ChosenHarnessModels): void {
  for (const id of targets) {
    const recorded = chosen.defaults[id];
    if (!recorded) {
      process.stdout.write(`  ${id}: unchanged - ${id} listed no models; ${signedOutFix(id, chosen.offers[id]?.signIn ?? null)}\n`);
      continue;
    }
    const allowed = allowlistWithDefault(chosen.allowed[id] ?? [], recorded);
    process.stdout.write(
      `  ${id}: default ${recorded}`
      + `, models ${allowed.length ? allowed.join(", ") : "(all offered)"}\n`,
    );
  }
}

function readSkillsFlags(invocation: Invocation): { readonly storeFlag: string | undefined; readonly install: boolean | undefined; readonly link: string[] | undefined } {
  const { flags } = invocation;
  const storeFlag = flags.value("--store");
  const linkFlag = flags.value("--link");
  const install = flags.has("--skills") ? true : flags.has("--no-skills") ? false : undefined;
  const link = linkFlag?.split(",").map((root) => root.trim()).filter(Boolean);
  if (install === undefined && storeFlag === undefined && link === undefined) throw usageError(invocation);
  if (storeFlag !== undefined && !storeFlag.trim()) die("--store needs a directory.");
  if (linkFlag !== undefined && !link?.length) die("--link needs at least one directory.");
  return { storeFlag, install, link };
}

function writeSkillsSettings(services: Services, install: boolean | undefined, storeFlag: string | undefined, link: string[] | undefined): { readonly wanted: boolean; readonly roots: Pick<OrchSettings["skills"], "store" | "link"> } {
  const current = currentSettings(services).skills;
  const wanted = install ?? current.install;
  writeRegisteredSetting(services.settings, "skills.install", wanted);
  if (storeFlag !== undefined) writeRegisteredSetting(services.settings, "skills.store", storeFlag.trim());
  if (link !== undefined) writeRegisteredSetting(services.settings, "skills.link", link);
  const roots = { store: storeFlag?.trim() ?? current.store, link: link ?? current.link };
  return { wanted, roots };
}

function printInstalledSkills(wanted: boolean, roots: Pick<OrchSettings["skills"], "store" | "link">): void {
  process.stdout.write(
    `skills.install = ${wanted}\nskills.store   = ${roots.store}\nskills.link    = ${roots.link.join(", ")}\n`,
  );
  if (!wanted) return;
  for (const placed of installSkills(roots)) process.stdout.write(`  ${describeSkillPlacement(placed)}\n`);
}

/**
 * Turn skill installation on or off, and re-point the store or the harness links.
 * `--skills` writes every packaged skill straight away, so the setting and what is on
 * disk never disagree; `--no-skills` records the refusal and leaves whatever the user
 * has there alone, since those files are theirs to remove.
 */
function settingsSkills(services: Services, invocation: Invocation): void {
  const { storeFlag, install, link } = readSkillsFlags(invocation);
  const { wanted, roots } = writeSkillsSettings(services, install, storeFlag, link);
  printInstalledSkills(wanted, roots);
}

/** Every notifier declares the config fields it needs, so no sink's fields are named here. */
function pickDeclaredFields(
  fields: NotifierChoice["requiredFields"],
  read: (name: string) => unknown,
): Record<string, unknown> {
  const config: Record<string, unknown> = {};
  for (const field of fields) {
    const value = read(field.name);
    if (value !== undefined) config[field.name] = value;
  }
  return config;
}

/** Exit on a flag this sink never declared, rather than silently recording nothing for it. */
function rejectUndeclaredFlags(given: ReadonlyMap<string, string | true>, fields: NotifierChoice["requiredFields"]): void {
  const declared = fields.map((field) => `--${field.name}`);
  const undeclared = [...given.keys()].filter((name) => !declared.includes(name));
  if (undeclared.length) die(`Unknown flag ${undeclared.join(", ")}. This sink takes: ${["--only", ...declared].join(" ")}.`);
}

/** The value of one sink field flag, or undefined when it was not given. A bare flag is no value. */
function sinkFieldValue(given: ReadonlyMap<string, string | true>, name: string): string | undefined {
  const held = given.get(`--${name}`);
  return held === true ? undefined : held;
}

/** Read `--only=<state,...>` as the states this sink fires on, or exit naming the supported set. */
function readNotifyStates(flag: string | undefined): NotifyState[] | undefined {
  if (flag === undefined) return undefined;
  const states = flag.split(",").map((state) => state.trim()).filter(Boolean);
  const isNotifyState = (state: string): state is NotifyState => NOTIFY_STATES.some((known) => known === state);
  const unsupported = states.filter((state) => !isNotifyState(state));
  if (!states.length || unsupported.length) die(`--only takes a comma-separated list of: ${NOTIFY_STATES.join(", ")}.`);
  return states.filter(isNotifyState);
}

function notifyEntryTarget(entry: NotifyEntry): string {
  if ("command" in entry) return formatValue(entry.command);
  if ("url" in entry) return entry.url;
  return "";
}

function notifyEntryRow(entry: NotifyEntry): string {
  return `  ${entry.id.padEnd(8)}  ${(entry.on ?? NOTIFY_DEFAULT_ON).join(",").padEnd(26)}  ${notifyEntryTarget(entry)}\n`;
}

function printNotifyEntries(services: Services, json: boolean): void {
  const configured = currentSettings(services).notify;
  if (json) {
    process.stdout.write(JSON.stringify(configured, null, 2) + "\n");
    return;
  }
  process.stdout.write(`notify  ${services.settings.file}\n\n`);
  if (!configured.length) {
    process.stdout.write("  (none configured)\n");
    return;
  }
  process.stdout.write(`  ${"sink".padEnd(8)}  ${"on".padEnd(26)}  target\n`);
  for (const entry of configured) process.stdout.write(notifyEntryRow(entry));
}

/** Record one sink over whatever it already had, so a re-add changes only what the flags name. */
async function addNotifyEntry(services: Services, invocation: Invocation): Promise<void> {
  const { flags, positional, undeclared } = invocation;
  const id = positional[0];
  if (id === undefined || positional.length !== 1) throw usageError(invocation);
  const { choices } = await askDaemon(services, "notifier-probe", undefined, timeoutMs(services, "machine_ms"));
  const choice = choices.find((notifier) => notifier.id === id);
  if (!choice) die(`Unknown notify sink "${id}". Supported: ${choices.map((notifier) => notifier.id).join(", ")}.`);
  rejectUndeclaredFlags(undeclared, choice.requiredFields);

  const recorded = currentSettings(services).notify.find((entry) => entry.id === id);
  const recordedFields: Record<string, unknown> = {};
  if (recorded !== undefined) {
    for (const [key, value] of Object.entries(recorded)) recordedFields[key] = value;
  }
  const config = {
    ...pickDeclaredFields(choice.requiredFields, (name) => recordedFields[name]),
    ...pickDeclaredFields(choice.requiredFields, (name) => sinkFieldValue(undeclared, name)),
    on: readNotifyStates(flags.value("--only")) ?? recorded?.on,
  };

  const written = buildSelectedNotifyEntries([{ id, requiredFields: choice.requiredFields, config }]);
  const missing = written.errors.flatMap((error) => error.missing);
  if (missing.length) die(`${id} needs ${missing.map((field) => `--${field}=<value>`).join(" ")}.`);

  const configured = currentSettings(services).notify;
  const replacement = written.entries[0];
  if (replacement === undefined) die(`${id} produced no settings entry.`);
  const merged = configured.some((entry) => entry.id === id)
    ? configured.map((entry) => entry.id === id ? replacement : entry)
    : [...configured, replacement];
  writeNotifyEntries(services.settings, merged);
  process.stdout.write(`notify  ${services.settings.file}\n\n`);
  for (const entry of written.entries) process.stdout.write(notifyEntryRow(entry));
  if (!choice.available) process.stdout.write(`\n  ${choice.remediation}\n`);
  process.stdout.write("\nverify delivery with: orch doctor\n");
}

function removeNotifyEntry(services: Services, invocation: Invocation): void {
  const id = invocation.positional[0];
  if (id === undefined || invocation.positional.length !== 1) throw usageError(invocation);
  const configured = currentSettings(services).notify;
  const entry = configured.find((candidate) => candidate.id === id);
  if (!entry) die(`No "${id}" notify sink is configured. Configured: ${configured.map((candidate) => candidate.id).join(", ") || "(none)"}.`);
  writeNotifyEntries(services.settings, configured.filter((candidate) => candidate.id !== entry.id));
  process.stdout.write(`removed notify sink ${id} from ${services.settings.file}\n`);
}

/** List, add, or remove the settings.json `notify` sinks the daemon delivers through. */
async function settingsNotify(services: Services, invocation: Invocation): Promise<void> {
  switch (invocation.command.name) {
    case "add": return addNotifyEntry(services, invocation);
    case "remove": return removeNotifyEntry(services, invocation);
    default:
      if (invocation.positional.length) throw usageError(invocation);
      printNotifyEntries(services, invocation.flags.has("--json"));
  }
}

/** One level's prompt entries, numbered as `remove` takes them. */
function printPromptEntries(listed: PromptEntries, layer: string): void {
  process.stdout.write(`prompt entries  ${listed.file.path} (${layer})\n\n`);
  if (listed.entries.length === 0) {
    process.stdout.write("  (none)\n");
    return;
  }
  listed.entries.forEach((entry, index) => process.stdout.write(`  ${index + 1}. ${entry.replaceAll("\n", "\n     ")}\n`));
}

/** Change one level's entries through the same gate as every settings write, then list them. */
async function changePromptEntries(services: Services, invocation: Invocation, change: (target: SettingsManager) => PromptEntries): Promise<void> {
  const { target } = await writeScope(services, APPEND_SYSTEM_KEY, invocation.flags.has("--local"));
  let changed: PromptEntries;
  try { changed = change(target); } catch (error: unknown) { die(errorMessage(error)); }
  printPromptEntries(changed, layerLabel(target));
}

function listPromptEntries(services: Services, invocation: Invocation): void {
  if (invocation.positional.length) throw usageError(invocation);
  const target = invocation.flags.has("--local") ? requiredLocalManager(services) : installManagerOf(services.settings);
  printPromptEntries(promptEntries(target), layerLabel(target));
}

/** `remove <n>`, or a refusal: an entry number is a whole number from 1. */
function readEntryNumber(invocation: Invocation, value: string | undefined): number {
  const parsed = Number(value);
  if (!Number.isSafeInteger(parsed) || parsed < 1) throw usageError(invocation, `remove needs an entry number from 1, got "${value ?? ""}"`);
  return parsed;
}

/** The words after `add` as one entry, or a refusal when they hold no text. */
function readEntry(invocation: Invocation, words: readonly string[]): PromptEntry {
  const entry = promptEntry(words.join(" "));
  if (entry === null) throw usageError(invocation, "add needs the text of an entry");
  return entry;
}

/** List, add, remove or clear the entries orch puts in the header of every task. */
async function settingsPrompt(services: Services, invocation: Invocation): Promise<void> {
  const { positional } = invocation;
  switch (invocation.command.name) {
    case "add":
      return changePromptEntries(services, invocation, (target) => addPromptEntry(target, readEntry(invocation, positional)));
    case "remove":
      if (positional.length !== 1) throw usageError(invocation);
      return changePromptEntries(services, invocation, (target) => removePromptEntry(target, readEntryNumber(invocation, positional[0])));
    case "clear":
      if (positional.length) throw usageError(invocation);
      return changePromptEntries(services, invocation, clearPromptEntries);
    default:
      return listPromptEntries(services, invocation);
  }
}

/** The grant signer's row, read from orchd; null when orchd does not answer, and the editor shows
 *  every other row. */
async function signerRow(services: Services): Promise<SignerRow | null> {
  let current;
  try {
    current = await currentSigning(services);
  } catch {
    return null;
  }
  const row: SignerRow = {
    shown: current?.kind ?? UNCHOSEN,
    set: async (to) => {
      const changed = await setSigner(services, to);
      row.shown = (await currentSigning(services))?.kind ?? UNCHOSEN;
      return changed;
    },
  };
  return row;
}

async function launchSettingsEditor(services: Services, mode: SaveMode["kind"]): Promise<void> {
  const save: SaveMode = mode === "local" ? { kind: "local", local: requiredLocalManager(services) } : { kind: "global" };
  try {
    await runSettingsEditor({ install: installManagerOf(services.settings), project: localManagerOf(services), signer: await signerRow(services) }, save, setupProbes(services).offers);
  } catch (error: unknown) {
    die(errorMessage(error));
  }
}

function switchSettingsDefaults(services: Pick<Services, "settings">, harness: string | undefined, plexer: string | undefined): boolean {
  if (harness !== undefined) switchDefault(services, "adapter", harness);
  if (plexer !== undefined) switchDefault(services, "backend", plexer);
  if (harness !== undefined || plexer !== undefined) return true;
  return false;
}

interface ProvenanceRow {
  readonly key: string;
  readonly value: unknown;
  readonly source: SettingSource;
  readonly display: string;
  /** Whether `agents.writable_settings` lets an agent write this key. */
  readonly agentWritable: boolean;
}

function collectSettingsProvenance(services: Pick<Services, "orchDir">, settings: OrchSettings, project: ProjectSettings): ProvenanceRow[] {
  // One model row per installed harness: each names models in its own vocabulary,
  // so there is no single "the model" to report.
  const modelRows = settings.enabled.adapters.map((harness) => {
    const resolved = resolveWithSource<string>({ install: settings.defaults.models[harness], fallback: "(none)" });
    return { key: `model (${harness})`, ...resolved, display: formatValue(resolved.value), agentWritable: false };
  });

  const provenance: ProvenanceRow[] = [];
  // Every declared setting, in the registry's own declaration order. The registry
  // is the single source of truth for a setting, and
  // that includes whether the CLI shows it at all and what it is called. The
  // hand-written switch that used to stand here dropped 23 of the 42 declared
  // keys out of both the table and --json — every retention.*, every workers.*,
  // logging.level, fleet.max_agents_per_pack, locked_commands — and gave two of them a
  // second name. A setting nobody can print is a setting nobody can find.
  for (const spec of SETTINGS_REGISTRY) {
    const configured = spec.read(settings);
    const raw = rawSetting(services.orchDir, ...spec.key.split("."));
    const value = configured ?? null;
    const inProject = project.values !== null && valueAtPath(project.values, spec.key.split(".")) !== undefined;
    const source = inProject ? "project" : raw !== undefined ? "install" : "default";
    provenance.push({
      key: spec.key, value, source,
      display: value === null ? "(none)" : displaySetting(value, spec.type),
      agentWritable: agentMayWriteSetting(settings, spec.key),
    });
  }
  provenance.push(...modelRows);
  return provenance;
}

/** The last table column: who may write the row. Blank is the human alone. */
const AGENT_COLUMN = "agent";

function printSettingsJson(settings: OrchSettings, provenance: readonly ProvenanceRow[], project: ProjectSettings): void {
  const enabledSet = settings.enabled.adapters.length > 0 || settings.enabled.backends.length > 0;
  const out: Record<string, unknown> = {};
  for (const { key, value, source, agentWritable } of provenance) out[key] = { value, source, agentWritable };
  out.enabled = { value: settings.enabled, source: enabledSet ? "install" : "default", agentWritable: false };
  out.project_file = { value: project.file, source: project.state.kind, agentWritable: false };
  if (project.state.kind === "invalid") out.project_error = { value: project.state.message, source: "invalid", agentWritable: false };
  process.stdout.write(JSON.stringify(out, null, 2) + "\n");
}

/** The files the table reads: the global one, then the local one over it, and the local one's error. */
function printSettingsFiles(services: Pick<Services, "settings">, project: ProjectSettings): void {
  process.stdout.write(`${SOURCE_LABELS.install}  ${installManagerOf(services.settings).file}\n`);
  if (project.file !== null) process.stdout.write(`${SOURCE_LABELS.project}   ${project.file}${project.state.kind === "none" ? " (none yet)" : ""}\n`);
  if (project.state.kind === "invalid") process.stdout.write(`\n  ${project.state.message}\n  The global settings apply until it is fixed, and a write to it is refused.\n`);
}

/** The settings table: the files, then each row with its value and source. */
function printSettingsRows(services: Pick<Services, "settings">, provenance: readonly ProvenanceRow[], project: ProjectSettings): void {
  const width = Math.max(...provenance.map((row) => row.key.length));
  const valueWidth = Math.max(...provenance.map((row) => row.display.length));
  const sourceWidth = Math.max(...provenance.map((row) => SOURCE_LABELS[row.source].length));
  printSettingsFiles(services, project);
  process.stdout.write("\n");
  for (const { key, display, source, agentWritable } of provenance) {
    process.stdout.write(`  ${key.padEnd(width)}  ${display.padEnd(valueWidth)}  ${SOURCE_LABELS[source].padEnd(sourceWidth)}  ${agentWritable ? AGENT_COLUMN : ""}\n`);
  }
  process.stdout.write(`\n  ${AGENT_COLUMN}: an agent may write that row. Change it: orch settings allow|disallow <key>\n`);
}

/** The install-wide summary under the table: what is enabled, each harness's model lists, and the counts. */
function printInstallSummary(settings: OrchSettings): void {
  process.stdout.write("\n");
  process.stdout.write(`  enabled.adapters  ${settings.enabled.adapters.join(", ") || "(none)"}\n`);
  process.stdout.write(`  enabled.backends  ${settings.enabled.backends.join(", ") || "(none)"}\n`);
  for (const harness of settings.enabled.adapters) {
    // Two lists, never conflated: the quicklist that harness's own picker shows, then the
    // gate its spawns are held to. A model missing from the first is still launchable.
    process.stdout.write(modelListRow("picker", harness, settings.models.preferred[harness] ?? [], "(none)"));
    process.stdout.write(modelListRow("allowed", harness, allowedModelPatterns(settings, harness), "(all offered)"));
  }
  process.stdout.write(`  hosts               ${Object.keys(settings.hosts).length}\n`);
  process.stdout.write(`  spaces              ${Object.keys(settings.spaces).length}\n`);
  process.stdout.write(`  notify              ${settings.notify.length}\n`);
}

/** Print each resolvable setting with its winning source, set one, or switch the active default via --harness/--plexer. */
async function settingsRoot(services: Services, invocation: Invocation): Promise<void> {
  const { flags, positional } = invocation;
  const [key, input] = positional;
  const local = flags.has("--local");
  if (flags.has("--clear")) {
    if (key === undefined || positional.length !== 1) throw usageError(invocation);
    return clearSingleSetting(services, key, local);
  }
  if (key !== undefined && input !== undefined && positional.length === 2) return setSingleSetting(services, key, input, local);
  if (positional.length) throw usageError(invocation);
  let project: ProjectSettings;
  try { project = projectFileOf(services); } catch (error: unknown) { die(errorMessage(error)); }
  const settings = project.settings;
  if (switchSettingsDefaults(services, flags.value("--harness"), flags.value("--plexer"))) return;
  const provenance = collectSettingsProvenance(services, settings, project).filter((row) => !local || row.source === "project");
  if (flags.has("--json")) return printSettingsJson(settings, provenance, project);
  printSettingsRows(services, provenance, project);
  if (!local) printInstallSummary(settings);
}

/** `orch settings` and every subcommand under it, then each harness file the settings build is brought in step. */
export async function cmdSettings(services: Services, args: string[]): Promise<void> {
  await runSettingsVerb(services, args);
  await syncHarnessFiles(services);
}

/** A harness reads its file only at launch, so a setting it holds takes effect with no doctor run.
 *  orchd writes the files, from settings.json as this command left it. */
async function syncHarnessFiles(services: Pick<Services, "settings" | "orchDir" | "logger">): Promise<void> {
  try {
    const { written } = await askDaemon(services, "harness-files-sync", undefined);
    for (const path of written) process.stderr.write(`rewrote ${path}\n`);
  } catch (error: unknown) {
    die(`${errorMessage(error)}. Workers launch on the old file until it is fixed.`);
  }
}

/** A bare call on a TTY opens the editor. */
async function runSettingsVerb(services: Services, args: string[]): Promise<void> {
  const mode = settingsEditorMode(args);
  if (mode !== null) return launchSettingsEditor(services, mode);
  const invocation = parseCommand("settings", args);
  switch (invocation.path[1]) {
    case "models": return settingsModels(services, invocation);
    case "thinking": return settingsThinking(services, invocation);
    case "skills": return settingsSkills(services, invocation);
    case "notify": return settingsNotify(services, invocation);
    case "prompt": return settingsPrompt(services, invocation);
    case "allow": return settingsAllow(services, invocation);
    case "disallow": return settingsDisallow(services, invocation);
    default: return settingsRoot(services, invocation);
  }
}

/**
 * Set the thinking effort a launch uses when nothing overrides it.
 *
 * Thinking is its own axis, configurable through orch rather
 * than by hand-editing settings.json, and it applies to any model and any harness.
 * A bare level sets the global default; `--harness <harness>` sets that harness's override,
 * and `--clear` with `--harness` removes it.
 */
function settingsThinking(services: Services, invocation: Invocation): void {
  const { flags, positional } = invocation;
  const harnessFlag = flags.value("--harness");
  const clear = flags.has("--clear");
  const level = positional[0];
  if (positional.length > 1) throw usageError(invocation);

  if (harnessFlag !== undefined && !isAdapterId(harnessFlag)) {
    throw new Error(`unknown harness ${JSON.stringify(harnessFlag)}; known harnesses: ${ADAPTER_IDS.join(", ")}`);
  }
  if (clear) {
    if (harnessFlag === undefined) throw new Error("--clear needs --harness <harness>: the global default always has a value");
    const current = currentSettings(services).defaults.thinking_by_harness ?? {};
    const byHarness = { ...current };
    delete byHarness[harnessFlag];
    writeRegisteredSetting(services.settings, "defaults.thinking_by_harness", byHarness);
    process.stdout.write(`cleared the thinking override for ${harnessFlag}\n`);
    return;
  }
  if (level === undefined) {
    const settings = currentSettings(services);
    process.stdout.write(`thinking  ${settings.defaults.thinking ?? SETTINGS_DEFAULTS.defaults.thinking}\n`);
    for (const [harness, value] of Object.entries(settings.defaults.thinking_by_harness ?? {})) {
      process.stdout.write(`thinking (${harness})  ${String(value)}\n`);
    }
    return;
  }
  if (!isThinkingLevel(level)) {
    throw new Error(`unknown thinking level ${JSON.stringify(level)}; valid levels: ${THINKING_LEVELS.join(", ")}`);
  }
  if (harnessFlag === undefined) {
    writeRegisteredSetting(services.settings, "defaults.thinking", level);
    process.stdout.write(`thinking  ${level}\n`);
  } else {
    const current = currentSettings(services).defaults.thinking_by_harness ?? {};
    writeRegisteredSetting(services.settings, "defaults.thinking_by_harness", { ...current, [harnessFlag]: level });
    process.stdout.write(`thinking (${harnessFlag})  ${level}\n`);
  }
}
