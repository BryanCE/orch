import { globalOnlySettings, managedProjectSettings, type ProjectSettings } from "../settings/project.ts";
import { allowedModelPatterns, allowlistWithDefault, resolveWithSource } from "../settings/read.ts";
import { NOTIFY_DEFAULT_ON, SETTINGS_DEFAULTS } from "../settings/schema.ts";
import { displaySetting, displayValue, layerLabel, SOURCE_LABELS } from "../settings/display.ts";
import { AGENT_STATES, isAgentState, type AgentState } from "../agent-state.ts";
import { buildSelectedNotifyEntries } from "../setup/notifiers.ts";

import { commaList, errorMessage, isRecord, valueAtPath } from "../util.ts";
import { validateSetupFlag } from "../setup/flags.ts";
import { parseCommand } from "./registry.ts";
import type { Invocation } from "../cli/spec.ts";
import { usageError } from "../cli/usage.ts";
import { recordHarnessModels, resolveHarnessModels } from "../setup/composition.ts";
import { consolePrompter } from "../setup/io.ts";
import { askDaemon, callDaemon, writeRpc } from "./daemon.ts";
import { setupProbes, timeoutMs } from "./machine.ts";
import { isAdapterId } from "../shared/harness.ts";
import { ADAPTER_IDS, type AdapterId } from "../types/adapter.ts";
import { signedOutFix } from "../shared/prerequisites.ts";
import { BACKEND_IDS } from "../types/backend.ts";
import { isThinkingLevel } from "../policy/thinking.ts";
import { THINKING_LEVELS, type ThinkingLevel } from "../types/policy.ts";
import { die } from "./target.ts";
import { WRITABLE_SETTINGS_KEY, guardSettingRefusal, agentMayWriteSetting, allowAgentSetting, disallowAgentSetting } from "../policy/agent-settings.ts";
import { openSettingsSession, projectDirectoryOf, type SettingsSession } from "./settings-session.ts";
import { nearestKeys } from "../settings/nearest.ts";
import { SETTINGS_REGISTRY, clearRegisteredSetting, writeNotifyEntries, writeRegisteredSetting } from "../settings/registry.ts";
import { parseSettingValue } from "../settings/parse.ts";
import { APPEND_SYSTEM_KEY, promptEntry, type PromptEntry } from "../settings/append-system.ts";
import { runSettingsEditor } from "../settings/shell/index.ts";
import type { SaveMode, SettingsLayers } from "../settings/shell/state.ts";
import { UNCHOSEN, type SignerRow } from "../settings/shell/signer-row.ts";
import { currentSigning, setSigner } from "./signer.ts";
import type { NotifierChoice } from "../protocol/shapes/machine.ts";
import type { OrchSettings, SettingSource, SettingSpec } from "../types/settings.ts";
import type { NotifyEntry } from "../settings/schema.ts";
import type { DaemonClient, Services, SettingsManager } from "../types/services.ts";
import type { ResultOf } from "../protocol/methods.ts";
import type { PromptChange } from "../protocol/shapes/reports.ts";
import { SETTINGS_NOTIFY_OUTPUT } from "../protocol/output/settings.ts";
import type { z } from "zod";
import type { Machine } from "../machine.ts";

/** The effective settings, or a plain-language exit. A load error (invalid settings, a
 *  legacy config.toml) must never reach the user as a stack trace or a partial table. */
function currentSettings(session: SettingsSession): OrchSettings {
  try {
    return session.shown.current();
  } catch (error: unknown) {
    die(errorMessage(error));
  }
}

/** Read a raw nested setting so normalized defaults do not claim settings.json provenance. */
function rawSetting(global: Pick<SettingsManager, "text">, ...keys: string[]): unknown {
  try {
    const text = global.text();
    if (text === null) return undefined;
    let value: unknown = JSON.parse(text);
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

/** Run one write against the session's files and have orchd write them, or exit with the refusal. */
async function save(session: SettingsSession, write: () => void): Promise<void> {
  try { await session.save(write); } catch (error: unknown) { die(errorMessage(error)); }
}

/** Where a write landed, for its message: the host, when it is not this machine. */
function onHost(session: SettingsSession): string {
  return session.host === null ? "" : ` on ${session.host}`;
}

function formatValue(value: unknown): string {
  // Rule 11: NULL is not-applicable. An unset setting is not the literal "null" — the one
  // way this printing differs from every other place a settings value is shown.
  if (value === null) return "(none)";
  return displayValue(value);
}

/** One harness's model allowlist as a settings row: its count and specs, or "(all offered)". */
function allowedModelsRow(harness: string, models: readonly string[]): string {
  return `  ${`allowed (${harness})`.padEnd(20)}${models.length ? `${models.length}: ${models.join(", ")}` : "(all offered)"}\n`;
}

function nearestSettingKeys(key: string): string {
  return nearestKeys(key, SETTINGS_REGISTRY.map((setting) => setting.key), 3).join(", ");
}

/** The args without a --host flag and its value: --host picks whose file the editor opens. */
function withoutHost(args: readonly string[]): string[] {
  return args.filter((arg, index) => arg !== "--host" && args[index - 1] !== "--host" && !arg.startsWith("--host="));
}

/** The editor a call opens on a TTY: editing the global file for a bare call, the local file for a
 *  bare `--local`. Null takes the print path, as every other flag and a pipe do. */
export function settingsEditorMode(args: readonly string[], isTTY = process.stdin.isTTY === true): SaveMode["kind"] | null {
  if (!isTTY) return null;
  const editorArgs = withoutHost(args);
  if (editorArgs.length === 0) return "global";
  return editorArgs.length === 1 && editorArgs[0] === "--local" ? "local" : null;
}

/** The registry entry for `key`, or an exit that names the nearest real keys. */
function writableSpec(key: string): SettingSpec {
  const spec = SETTINGS_REGISTRY.find((setting) => setting.key === key);
  if (spec === undefined) die(`Unknown setting ${JSON.stringify(key)}. Nearest valid keys: ${nearestSettingKeys(key)}.`);
  if (spec.write === undefined) die(`${key} is read-only; edit it with orch setup.`);
  return spec;
}

/** The project file this command shows: its project's, or none for the global file alone. */
function projectFileOf(session: SettingsSession): ProjectSettings {
  const local = session.local;
  if (local?.scope.kind === "project") return managedProjectSettings(local, local.scope);
  return globalOnlySettings(session.global);
}

function requiredLocalManager(session: SettingsSession): SettingsManager {
  if (session.local === null) die("This directory holds the global file, so it has no local file. Drop --local.");
  return session.local;
}

/** The file a write of `spec` lands in: the global file, or with `--local` this project's file. */
function settingsTarget(session: SettingsSession, spec: SettingSpec, local: boolean): SettingsManager {
  if (!local) return session.global;
  if (spec.scope === "global") die(`${spec.key} is global only: it spans every project, so a project file cannot hold it. Drop --local.`);
  return requiredLocalManager(session);
}

/** The one key allow or disallow names: registered, writable, and not the allow list itself. */
function allowTarget(invocation: Invocation): string {
  const key = invocation.positional[0];
  if (key === undefined || invocation.positional.length !== 1) throw usageError(invocation);
  writableSpec(key);
  const refusal = guardSettingRefusal(key);
  if (refusal !== null) die(refusal);
  return key;
}

async function writeAgentWritable(session: SettingsSession, keys: readonly string[], getenv: Machine["getenv"]): Promise<void> {
  await save(session, () => writeRegisteredSetting(session.global, WRITABLE_SETTINGS_KEY, keys, getenv));
  process.stdout.write(`agents may write: ${keys.length ? keys.join(", ") : "(none)"}\n`);
}

/** `orch settings allow <key>`: let an agent write that setting. */
async function settingsAllow(session: SettingsSession, invocation: Invocation, getenv: Machine["getenv"]): Promise<void> {
  const key = allowTarget(invocation);
  await writeAgentWritable(session, allowAgentSetting(currentSettings(session), key), getenv);
}

/** `orch settings disallow <key>`: the human alone writes that setting again. */
async function settingsDisallow(session: SettingsSession, invocation: Invocation, getenv: Machine["getenv"]): Promise<void> {
  const key = allowTarget(invocation);
  await writeAgentWritable(session, disallowAgentSetting(currentSettings(session), key), getenv);
}

/** The writable key a set or a clear names, and the file it lands in, labelled. orchd rules on who may write it. */
function writeScope(session: SettingsSession, key: string, local: boolean): { readonly spec: SettingSpec; readonly target: SettingsManager; readonly where: string } {
  const spec = writableSpec(key);
  const target = settingsTarget(session, spec, local);
  return { spec, target, where: `${layerLabel(target)} ${target.file}${onHost(session)}` };
}

async function setSingleSetting(services: DaemonClient, session: SettingsSession, key: string, input: string, local: boolean): Promise<void> {
  if (key === APPEND_SYSTEM_KEY) {
    const listed = await promptChange(services, session, local, { kind: "set", value: input, base: session.host === null ? process.cwd() : null });
    process.stdout.write(`${key} = ${listed.file.path}${onHost(session)}\n`);
    return;
  }
  const { spec, target, where } = writeScope(session, key, local);
  const parsed = parseSettingValue(spec, input);
  if (!parsed.ok) die(`${key}: ${parsed.reason}.`);
  await save(session, () => writeRegisteredSetting(target, key, parsed.value, services.machine.getenv));
  process.stdout.write(`${key} = ${formatValue(parsed.value)} in ${where}\n`);
}

/** `orch settings <key> --clear`: remove the key so it falls back to the next file, then the default. */
async function clearSingleSetting(services: DaemonClient, session: SettingsSession, key: string, local: boolean): Promise<void> {
  if (key === APPEND_SYSTEM_KEY) {
    await promptChange(services, session, local, { kind: "clear" });
    process.stdout.write(`${key} cleared${onHost(session)}\n`);
    return;
  }
  const { target, where } = writeScope(session, key, local);
  await save(session, () => clearRegisteredSetting(target, key, services.machine.getenv));
  process.stdout.write(`${key} cleared in ${where}\n`);
}

async function switchDefault(session: SettingsSession, key: "adapter" | "backend", value: string, getenv: Machine["getenv"]): Promise<void> {
  await save(session, () => {
    if (key === "adapter") writeRegisteredSetting(session.global, "defaults.adapter", validateSetupFlag(key, value, ADAPTER_IDS), getenv);
    else writeRegisteredSetting(session.global, "defaults.backend", validateSetupFlag(key, value, BACKEND_IDS), getenv);
  });
  process.stdout.write(`default ${key} = ${value}\n`);
}

/**
 * Re-run the per-harness model pickers against the installed set and record the result.
 * Every harness names models in its own vocabulary, so this walks them one at a time: the
 * default it launches on, then the one list that is both what it may launch and what its
 * own picker cycles.
 */
async function settingsModels(services: Services, session: SettingsSession, { flags }: Invocation): Promise<void> {
  const settings = currentSettings(session);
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
  if (flags.has("--refresh")) await askDaemon(services, "catalogue-refresh", { host: session.host }, settings.timeouts.adapter_command_ms);
  const chosen = await resolveHarnessModels(consolePrompter, settings, setupProbes(services, session.host).offers, model, targets, interactive);
  if (chosen === null) return;
  await save(session, () => recordHarnessModels(session.global, settings, chosen));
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
  const link = linkFlag === undefined ? undefined : commaList(linkFlag);
  if (install === undefined && storeFlag === undefined && link === undefined) throw usageError(invocation);
  if (storeFlag !== undefined && !storeFlag.trim()) die("--store needs a directory.");
  if (linkFlag !== undefined && !link?.length) die("--link needs at least one directory.");
  return { storeFlag, install, link };
}

async function writeSkillsSettings(session: SettingsSession, install: boolean | undefined, storeFlag: string | undefined, link: string[] | undefined, getenv: Machine["getenv"]): Promise<{ readonly wanted: boolean; readonly roots: Pick<OrchSettings["skills"], "store" | "link"> }> {
  const current = currentSettings(session).skills;
  const wanted = install ?? current.install;
  await save(session, () => {
    writeRegisteredSetting(session.global, "skills.install", wanted, getenv);
    if (storeFlag !== undefined) writeRegisteredSetting(session.global, "skills.store", storeFlag.trim(), getenv);
    if (link !== undefined) writeRegisteredSetting(session.global, "skills.link", link, getenv);
  });
  const roots = { store: storeFlag?.trim() ?? current.store, link: link ?? current.link };
  return { wanted, roots };
}

function printInstalledSkills(wanted: boolean, roots: Pick<OrchSettings["skills"], "store" | "link">, placed: readonly string[]): void {
  process.stdout.write(
    `skills.install = ${wanted}\nskills.store   = ${roots.store}\nskills.link    = ${roots.link.join(", ")}\n`,
  );
  if (wanted) for (const line of placed) process.stdout.write(`  ${line}\n`);
}

/**
 * Turn skill installation on or off, and re-point the store or the harness links.
 * `--skills` writes every packaged skill straight away, so the setting and what is on
 * disk never disagree; `--no-skills` records the refusal and leaves whatever the user
 * has there alone, since those files are theirs to remove.
 */
async function settingsSkills(services: DaemonClient, session: SettingsSession, invocation: Invocation): Promise<void> {
  const { storeFlag, install, link } = readSkillsFlags(invocation);
  const { wanted, roots } = await writeSkillsSettings(session, install, storeFlag, link, services.machine.getenv);
  const placed = wanted ? (await writeRpc(services, "skills-install", { host: session.host, store: roots.store, link: [...roots.link] })).placed : [];
  printInstalledSkills(wanted, roots, placed);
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
function readNotifyStates(flag: string | undefined): AgentState[] | undefined {
  if (flag === undefined) return undefined;
  const states = commaList(flag);
  const unsupported = states.filter((state) => !isAgentState(state));
  if (!states.length || unsupported.length) die(`--only takes a comma-separated list of: ${AGENT_STATES.join(", ")}.`);
  return states.filter(isAgentState);
}

function notifyEntryTarget(entry: NotifyEntry): string {
  if ("command" in entry) return formatValue(entry.command);
  if ("url" in entry) return entry.url;
  return "";
}

function notifyEntryRow(entry: NotifyEntry): string {
  return `  ${entry.id.padEnd(8)}  ${(entry.on ?? NOTIFY_DEFAULT_ON).join(",").padEnd(26)}  ${notifyEntryTarget(entry)}\n`;
}

function printNotifyEntries(session: SettingsSession, json: boolean): void {
  const configured = currentSettings(session).notify;
  if (json) {
    const output: z.infer<typeof SETTINGS_NOTIFY_OUTPUT> = configured;
    process.stdout.write(JSON.stringify(output, null, 2) + "\n");
    return;
  }
  process.stdout.write(`notify  ${session.global.file}${onHost(session)}\n\n`);
  if (!configured.length) {
    process.stdout.write("  (none configured)\n");
    return;
  }
  process.stdout.write(`  ${"sink".padEnd(8)}  ${"on".padEnd(26)}  target\n`);
  for (const entry of configured) process.stdout.write(notifyEntryRow(entry));
}

/** Record one sink over whatever it already had, so a re-add changes only what the flags name. */
async function addNotifyEntry(services: Services, session: SettingsSession, invocation: Invocation): Promise<void> {
  const { flags, positional, undeclared } = invocation;
  const id = positional[0];
  if (id === undefined || positional.length !== 1) throw usageError(invocation);
  const { choices } = await askDaemon(services, "notifier-probe", { host: session.host }, timeoutMs(services, "machine_ms"));
  const choice = choices.find((notifier) => notifier.id === id);
  if (!choice) die(`Unknown notify sink "${id}". Supported: ${choices.map((notifier) => notifier.id).join(", ")}.`);
  rejectUndeclaredFlags(undeclared, choice.requiredFields);

  const recorded = currentSettings(session).notify.find((entry) => entry.id === id);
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

  const configured = currentSettings(session).notify;
  const replacement = written.entries[0];
  if (replacement === undefined) die(`${id} produced no settings entry.`);
  const merged = configured.some((entry) => entry.id === id)
    ? configured.map((entry) => entry.id === id ? replacement : entry)
    : [...configured, replacement];
  await save(session, () => writeNotifyEntries(session.global, merged));
  process.stdout.write(`notify  ${session.global.file}${onHost(session)}\n\n`);
  for (const entry of written.entries) process.stdout.write(notifyEntryRow(entry));
  if (!choice.available) process.stdout.write(`\n  ${choice.remediation}\n`);
  process.stdout.write("\nverify delivery with: orch doctor\n");
}

async function removeNotifyEntry(session: SettingsSession, invocation: Invocation): Promise<void> {
  const id = invocation.positional[0];
  if (id === undefined || invocation.positional.length !== 1) throw usageError(invocation);
  const configured = currentSettings(session).notify;
  const entry = configured.find((candidate) => candidate.id === id);
  if (!entry) die(`No "${id}" notify sink is configured. Configured: ${configured.map((candidate) => candidate.id).join(", ") || "(none)"}.`);
  await save(session, () => writeNotifyEntries(session.global, configured.filter((candidate) => candidate.id !== entry.id)));
  process.stdout.write(`removed notify sink ${id} from ${session.global.file}${onHost(session)}\n`);
}

/** List, add, or remove the settings.json `notify` sinks the daemon delivers through. */
async function settingsNotify(services: Services, session: SettingsSession, invocation: Invocation): Promise<void> {
  switch (invocation.command.name) {
    case "add": return addNotifyEntry(services, session, invocation);
    case "remove": return removeNotifyEntry(session, invocation);
    default:
      if (invocation.positional.length) throw usageError(invocation);
      printNotifyEntries(session, invocation.flags.has("--json"));
  }
}

/** Ask orchd to list or change one level's prompt entries: the global file, or with --local this project's. */
async function promptChange(services: DaemonClient, session: SettingsSession, local: boolean, change: PromptChange): Promise<ResultOf<"prompt-entries">> {
  const scope = local ? requiredLocalManager(session).scope : null;
  return await writeRpc(services, "prompt-entries", { host: session.host, project: scope?.kind === "project" ? scope.directory : null, change });
}

function printPromptEntries(listed: ResultOf<"prompt-entries">, layer: string): void {
  process.stdout.write(`prompt entries  ${listed.file.path}${listed.host === null ? "" : ` on ${listed.host}`} (${layer})\n\n`);
  if (listed.entries.length === 0) {
    process.stdout.write("  (none)\n");
    return;
  }
  listed.entries.forEach((entry, index) => process.stdout.write(`  ${index + 1}. ${entry.replaceAll("\n", "\n     ")}\n`));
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
async function settingsPrompt(services: DaemonClient, session: SettingsSession, invocation: Invocation): Promise<void> {
  const local = invocation.flags.has("--local");
  const { positional } = invocation;
  switch (invocation.command.name) {
    case "add":
      return printPromptEntries(await promptChange(services, session, local, { kind: "add", entry: readEntry(invocation, positional) }), local ? "local" : "global");
    case "remove":
      if (positional.length !== 1) throw usageError(invocation);
      return printPromptEntries(await promptChange(services, session, local, { kind: "remove", position: readEntryNumber(invocation, positional[0]) }), local ? "local" : "global");
    case "clear":
      if (positional.length) throw usageError(invocation);
      return printPromptEntries(await promptChange(services, session, local, { kind: "clear" }), local ? "local" : "global");
    default:
      if (positional.length) throw usageError(invocation);
      return printPromptEntries(await promptChange(services, session, local, { kind: "list" }), local ? "local" : "global");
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

async function launchSettingsEditor(services: Services, session: SettingsSession, mode: SaveMode["kind"]): Promise<void> {
  const saveMode: SaveMode = mode === "local" ? { kind: "local", local: requiredLocalManager(session) } : { kind: "global" };
  const project = saveMode.kind === "local" && saveMode.local.scope.kind === "project" ? saveMode.local.scope.directory : null;
  const layers: SettingsLayers = {
    global: session.global,
    project: session.local,
    signer: session.host === null ? await signerRow(services) : null,
    save: (write) => session.save(write),
    prompts: async (change) => await callDaemon(services, "prompt-entries", { host: session.host, project, change: change.kind === "set" && session.host !== null ? { ...change, base: null } : change }),
  };
  try {
    await runSettingsEditor(layers, saveMode, setupProbes(services, session.host).offers, { input: process.stdin, output: process.stdout }, services.machine.getenv);
  } catch (error: unknown) {
    die(errorMessage(error));
  }
}

async function switchSettingsDefaults(session: SettingsSession, harness: string | undefined, plexer: string | undefined, getenv: Machine["getenv"]): Promise<boolean> {
  if (harness !== undefined) await switchDefault(session, "adapter", harness, getenv);
  if (plexer !== undefined) await switchDefault(session, "backend", plexer, getenv);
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

function collectSettingsProvenance(session: SettingsSession, settings: OrchSettings, project: ProjectSettings): ProvenanceRow[] {
  // One model row per installed harness: each names models in its own vocabulary,
  // so there is no single "the model" to report.
  const modelRows = settings.enabled.adapters.map((harness) => {
    const resolved = resolveWithSource<string>({ global: settings.defaults.models[harness], fallback: "(none)" });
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
    const raw = rawSetting(session.global, ...spec.key.split("."));
    const value = configured ?? null;
    const inProject = project.values !== null && valueAtPath(project.values, spec.key.split(".")) !== undefined;
    const source = inProject ? "project" : raw !== undefined ? "global" : "default";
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
  out.enabled = { value: settings.enabled, source: enabledSet ? "global" : "default", agentWritable: false };
  out.project_file = { value: project.file, source: project.state.kind, agentWritable: false };
  if (project.state.kind === "invalid") out.project_error = { value: project.state.message, source: "invalid", agentWritable: false };
  process.stdout.write(JSON.stringify(out, null, 2) + "\n");
}

/** The files the table reads: the global one, then the local one over it, and the local one's error. */
function printSettingsFiles(session: SettingsSession, project: ProjectSettings): void {
  process.stdout.write(`${SOURCE_LABELS.global}  ${session.global.file}${onHost(session)}\n`);
  if (project.file !== null) process.stdout.write(`${SOURCE_LABELS.project}   ${project.file}${project.state.kind === "none" ? " (none yet)" : ""}\n`);
  if (project.state.kind === "invalid") process.stdout.write(`\n  ${project.state.message}\n  The global settings apply until it is fixed, and a write to it is refused.\n`);
}

/** The settings table: the files, then each row with its value and source. */
function printSettingsRows(session: SettingsSession, provenance: readonly ProvenanceRow[], project: ProjectSettings): void {
  const width = Math.max(...provenance.map((row) => row.key.length));
  const valueWidth = Math.max(...provenance.map((row) => row.display.length));
  const sourceWidth = Math.max(...provenance.map((row) => SOURCE_LABELS[row.source].length));
  printSettingsFiles(session, project);
  process.stdout.write("\n");
  for (const { key, display, source, agentWritable } of provenance) {
    process.stdout.write(`  ${key.padEnd(width)}  ${display.padEnd(valueWidth)}  ${SOURCE_LABELS[source].padEnd(sourceWidth)}  ${agentWritable ? AGENT_COLUMN : ""}\n`);
  }
  process.stdout.write(`\n  ${AGENT_COLUMN}: an agent may write that row. Change it: orch settings allow|disallow <key>\n`);
}

/** The global summary under the table: what is enabled, each harness's model allowlist, and the counts. */
function printInstallSummary(settings: OrchSettings): void {
  process.stdout.write("\n");
  process.stdout.write(`  enabled.adapters  ${settings.enabled.adapters.join(", ") || "(none)"}\n`);
  process.stdout.write(`  enabled.backends  ${settings.enabled.backends.join(", ") || "(none)"}\n`);
  for (const harness of settings.enabled.adapters) {
    process.stdout.write(allowedModelsRow(harness, allowedModelPatterns(settings, harness)));
  }
  process.stdout.write(`  hosts               ${Object.keys(settings.hosts).length}\n`);
  process.stdout.write(`  spaces              ${Object.keys(settings.spaces).length}\n`);
  process.stdout.write(`  notify              ${settings.notify.length}\n`);
}

/** Print each resolvable setting with its winning source, set one, or switch the active default via --harness/--plexer. */
async function settingsRoot(services: DaemonClient, session: SettingsSession, invocation: Invocation): Promise<void> {
  const { flags, positional } = invocation;
  const [key, input] = positional;
  const local = flags.has("--local");
  if (flags.has("--clear")) {
    if (key === undefined || positional.length !== 1) throw usageError(invocation);
    return clearSingleSetting(services, session, key, local);
  }
  if (key !== undefined && input !== undefined && positional.length === 2) return setSingleSetting(services, session, key, input, local);
  if (positional.length) throw usageError(invocation);
  let project: ProjectSettings;
  try { project = projectFileOf(session); } catch (error: unknown) { die(errorMessage(error)); }
  const settings = project.settings;
  if (await switchSettingsDefaults(session, flags.value("--harness"), flags.value("--plexer"), services.machine.getenv)) return;
  const provenance = collectSettingsProvenance(session, settings, project).filter((row) => !local || row.source === "project");
  if (flags.has("--json")) return printSettingsJson(settings, provenance, project);
  printSettingsRows(session, provenance, project);
  if (!local) printInstallSummary(settings);
}

/** `orch settings` and every subcommand under it, then each harness file the settings build is brought in step. */
export async function cmdSettings(services: Services, args: string[]): Promise<void> {
  await runSettingsVerb(services, args);
}

/** A bare call on a TTY opens the editor. */
async function runSettingsVerb(services: Services, args: string[]): Promise<void> {
  const mode = settingsEditorMode(args);
  const invocation = parseCommand("settings", args);
  const host = invocation.flags.value("--host") ?? null;
  if (host !== null && (invocation.flags.has("--local") || mode === "local")) die("--local acts on this directory's project file, on this machine. Drop --local: orch settings --host reads and writes that host's global file.");
  let session: SettingsSession;
  try {
    session = await openSettingsSession(services, host, host === null ? projectDirectoryOf(services.settings) : null);
  } catch (error: unknown) {
    die(errorMessage(error));
  }
  if (mode !== null) return launchSettingsEditor(services, session, mode);
  switch (invocation.path[1]) {
    case "models": return settingsModels(services, session, invocation);
    case "thinking": return settingsThinking(session, invocation, services.machine.getenv);
    case "skills": return settingsSkills(services, session, invocation);
    case "notify": return settingsNotify(services, session, invocation);
    case "prompt": return settingsPrompt(services, session, invocation);
    case "allow": return settingsAllow(session, invocation, services.machine.getenv);
    case "disallow": return settingsDisallow(session, invocation, services.machine.getenv);
    default: return settingsRoot(services, session, invocation);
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
async function settingsThinking(session: SettingsSession, invocation: Invocation, getenv: Machine["getenv"]): Promise<void> {
  const { flags, positional } = invocation;
  const harness = thinkingHarness(flags.value("--harness"));
  const level = positional[0];
  if (positional.length > 1) throw usageError(invocation);
  if (flags.has("--clear")) return clearThinkingOverride(session, harness, getenv);
  if (level === undefined) return printThinking(session);
  if (!isThinkingLevel(level)) {
    throw new Error(`unknown thinking level ${JSON.stringify(level)}; valid levels: ${THINKING_LEVELS.join(", ")}`);
  }
  return setThinking(session, harness, level, getenv);
}

/** The harness a thinking setting names with --harness, refused unless orch knows it. */
function thinkingHarness(flag: string | undefined): AdapterId | undefined {
  if (flag === undefined || isAdapterId(flag)) return flag;
  throw new Error(`unknown harness ${JSON.stringify(flag)}; known harnesses: ${ADAPTER_IDS.join(", ")}`);
}

/** Remove one harness's thinking override: the global default always has a value. */
async function clearThinkingOverride(session: SettingsSession, harness: AdapterId | undefined, getenv: Machine["getenv"]): Promise<void> {
  if (harness === undefined) throw new Error("--clear needs --harness <harness>: the global default always has a value");
  const byHarness = { ...currentSettings(session).defaults.thinking_by_harness };
  delete byHarness[harness];
  await save(session, () => writeRegisteredSetting(session.global, "defaults.thinking_by_harness", byHarness, getenv));
  process.stdout.write(`cleared the thinking override for ${harness}\n`);
}

/** Print the global thinking default and each harness's override. */
function printThinking(session: SettingsSession): void {
  const settings = currentSettings(session);
  process.stdout.write(`thinking  ${settings.defaults.thinking ?? SETTINGS_DEFAULTS.defaults.thinking}\n`);
  for (const [harness, value] of Object.entries(settings.defaults.thinking_by_harness ?? {})) {
    process.stdout.write(`thinking (${harness})  ${String(value)}\n`);
  }
}

/** Set the global thinking default, or with a harness, that harness's override. */
async function setThinking(session: SettingsSession, harness: AdapterId | undefined, level: ThinkingLevel, getenv: Machine["getenv"]): Promise<void> {
  if (harness === undefined) {
    await save(session, () => writeRegisteredSetting(session.global, "defaults.thinking", level, getenv));
    process.stdout.write(`thinking  ${level}\n`);
    return;
  }
  const current = currentSettings(session).defaults.thinking_by_harness ?? {};
  await save(session, () => writeRegisteredSetting(session.global, "defaults.thinking_by_harness", { ...current, [harness]: level }, getenv));
  process.stdout.write(`thinking (${harness})  ${level}\n`);
}
