import { SETTINGS_HELP } from "./help.ts";
import { schemaNode, jsonSchemaNode, type JsonSchemaNode } from "./schema-tree.ts";
import { clearSettingsValue, writeSettingsDefault, writeSettingsValue } from "./write.ts";
import { isGlobalOnlyKey, NOTIFY_DEFAULT_ON, NOTIFY_IDS, NOTIFY_SINK_FIELD, NotifyEntrySchema } from "./schema.ts";
import { isRecord, valueAtPath } from "../util.ts";
import { isAdapterId } from "../shared/harness.ts";
import { isBackendId } from "../shared/plexer.ts";
import { WRITABLE_SETTINGS_KEY, guardSettingRefusal } from "../policy/agent-settings.ts";
import { APPEND_SYSTEM_KEY, clearPromptEntries, writeAppendSystemPrompt } from "./append-system.ts";
import { AGENT_STATES } from "../agent-state.ts";
import type { OrchSettings, SettingKind, SettingSpec } from "../types/settings.ts";
import type { NotifyEntry } from "./schema.ts";
import type { SettingsManager } from "../types/services.ts";
import type { Machine } from "../machine.ts";


function choicesFor(key: string, node: JsonSchemaNode): readonly string[] {
  const values = node.enum;
  if (values === undefined || values.some((value) => typeof value !== "string")) {
    throw new Error(`settings schema has no string choices for ${key}`);
  }
  return values.filter((value): value is string => typeof value === "string");
}

const MODEL_KEYS: readonly string[] = ["defaults.models", "models.allowed"];

/** The kinds a key declares by name, because its schema shape alone does not say how to edit it. */
function namedKind(key: string): SettingKind | undefined {
  if (MODEL_KEYS.includes(key)) return { kind: "models" };
  if (key === "workers.compact_at_tokens") return { kind: "compaction" };
  if (key === "council.models") return { kind: "lineup" };
  if (key === APPEND_SYSTEM_KEY) return { kind: "prompt" };
  // Sinks are checked off a list; the ones that carry a value declare the field to ask for.
  if (key !== "notify") return undefined;
  return {
    kind: "sinks",
    choices: NOTIFY_IDS,
    fields: Object.fromEntries(Object.entries(NOTIFY_SINK_FIELD).map(([id, name]) => [id, { name }])),
    states: AGENT_STATES,
    defaultStates: NOTIFY_DEFAULT_ON,
  };
}

function numberKind(node: JsonSchemaNode): SettingKind {
  const whole = node.type === "integer";
  const min = node.minimum ?? (whole && node.exclusiveMinimum !== undefined ? node.exclusiveMinimum + 1 : undefined);
  const max = node.maximum;
  return { kind: "number", whole, ...(min === undefined ? {} : { min }), ...(max === undefined ? {} : { max }), ...(node.nullable ? { none: true } : {}) };
}

function kindFor(key: string): SettingKind {
  const named = namedKind(key);
  if (named !== undefined) return named;
  const node = schemaNode(key);
  if (node.enum !== undefined) return { kind: "choice", choices: choicesFor(key, node) };
  if (node.type === "boolean") return { kind: "boolean" };
  if (node.type === "integer" || node.type === "number") return numberKind(node);
  if (node.type === "array") {
    const item = jsonSchemaNode(node.items);
    if (item?.enum !== undefined) return { kind: "multi", choices: choicesFor(key, item) };
    return { kind: "list" };
  }
  if (node.type === "string") return { kind: "text" };
  return { kind: "list" };
}

function readAt(settings: OrchSettings, key: string): unknown {
  let current: unknown = settings;
  for (const segment of key.split(".")) {
    if (current === null || typeof current !== "object") return undefined;
    const record: Record<string, unknown> = {};
    for (const [name, value] of Object.entries(current)) record[name] = value;
    if (!(segment in record)) return undefined;
    current = record[segment];
  }
  return current;
}

type SettingWriter = (settings: SettingsManager, value: unknown, getenv: Machine["getenv"]) => void;

function writeDefaultAdapter(settings: SettingsManager, value: unknown): void {
  if (!isAdapterId(value)) throw new Error(`defaults.adapter must be a known adapter id`);
  writeSettingsDefault(settings, "adapter", value);
}

function writeDefaultBackend(settings: SettingsManager, value: unknown): void {
  if (!isBackendId(value)) throw new Error(`defaults.backend must be a known backend id`);
  writeSettingsDefault(settings, "backend", value);
}

function readNotifySinks(settings: OrchSettings): NotifyEntry[] {
  return settings.notify;
}

/** One picked sink, checked against the schema that owns its shape. */
function notifyEntry(candidate: unknown): NotifyEntry {
  if (!isRecord(candidate)) throw new Error(`each notify sink is an object with an id; choose from ${NOTIFY_IDS.join(", ")}`);
  const id: unknown = candidate.id;
  if (typeof id !== "string" || !NOTIFY_IDS.includes(id)) {
    throw new Error(`unknown notify sink ${JSON.stringify(id)}; choose from ${NOTIFY_IDS.join(", ")}`);
  }
  const field = NOTIFY_SINK_FIELD[id];
  const carried: unknown = field === undefined ? undefined : valueAtPath(candidate, [field]);
  if (field !== undefined && (carried === undefined || carried === "")) {
    throw new Error(`the ${id} sink needs a ${field}`);
  }
  const parsed = NotifyEntrySchema.safeParse(candidate);
  if (!parsed.success) throw new Error(`${id}: ${parsed.error.issues[0]?.message ?? "not a valid sink"}`);
  return parsed.data;
}

function writeNotifySinks(settings: SettingsManager, value: unknown): void {
  if (!Array.isArray(value)) throw new Error("notify must be a list of sinks");
  writeNotifyEntries(settings, value.map(notifyEntry));
}

/** Persist whole notify entries - `orch settings notify add`'s writer, and this row's.
 *  A REPLACE: unchecking a sink and `notify remove` both have to be able to take one away,
 *  which setup's additive `writeSettingsNotify` cannot say. */
export function writeNotifyEntries(settings: SettingsManager, entries: readonly NotifyEntry[]): void {
  writeSettingsValue(settings, "notify", [...entries]);
}


/** The allow list names registry keys, so a typo fails here and never at an agent's write.
 *  The allow list itself and a read-only key are refused: neither is an agent's to change. */
function writeAgentWritableSettings(settings: SettingsManager, value: unknown): void {
  if (!Array.isArray(value) || value.some((entry) => typeof entry !== "string")) {
    throw new Error(`${WRITABLE_SETTINGS_KEY} must be a list of setting keys`);
  }
  const keys = value.filter((entry): entry is string => typeof entry === "string");
  for (const key of keys) {
    const refusal = guardSettingRefusal(key);
    if (refusal !== null) throw new Error(refusal);
    const spec = SETTINGS_REGISTRY.find((entry) => entry.key === key);
    if (spec === undefined) throw new Error(`${WRITABLE_SETTINGS_KEY}: unknown setting ${JSON.stringify(key)}`);
    if (spec.write === undefined) throw new Error(`${WRITABLE_SETTINGS_KEY}: ${key} is read-only and cannot be allowed`);
  }
  writeSettingsValue(settings, WRITABLE_SETTINGS_KEY, keys);
}

function writerFor(key: string): SettingWriter | undefined {
  if (key === "defaults.adapter") return writeDefaultAdapter;
  if (key === "defaults.backend") return writeDefaultBackend;
  if (key === "notify") return writeNotifySinks;
  if (key === WRITABLE_SETTINGS_KEY) return writeAgentWritableSettings;
  if (key === APPEND_SYSTEM_KEY) return writeAppendSystemPrompt;
  return undefined;
}

function readerFor(key: string): ((settings: OrchSettings) => unknown) | undefined {
  if (key === "notify") return readNotifySinks;
  return undefined;
}

type SettingClearer = (settings: SettingsManager, getenv: Machine["getenv"]) => void;

function clearerFor(key: string): SettingClearer | undefined {
  if (key === APPEND_SYSTEM_KEY) return clearPromptEntries;
  return undefined;
}

function setting(key: string, group: string, help: string, writable = true, writer?: SettingWriter, clearer?: SettingClearer): SettingSpec {
  return {
    key,
    group,
    help,
    type: kindFor(key),
    scope: isGlobalOnlyKey(key) ? "global" : "project",
    read: readerFor(key) ?? ((settings) => readAt(settings, key)),
    ...(writable ? {
      write: writer ?? ((settings: SettingsManager, value: unknown) => writeSettingsValue(settings, key, value)),
      clear: clearer ?? ((settings: SettingsManager) => clearSettingsValue(settings, key)),
    } : {}),
  };
}



/** `runtime` is the one declared setting orch will not rewrite: it names how orch
 *  itself is executed, so changing it from inside a running orch is not honourable. */
const READ_ONLY_KEYS: readonly string[] = ["runtime"];

export const SETTINGS_REGISTRY: readonly SettingSpec[] = Object.entries(SETTINGS_HELP).map(([key, help]) =>
  setting(key, key.split(".")[0] ?? key, help, !READ_ONLY_KEYS.includes(key), writerFor(key), clearerFor(key)));

/** Find one declared setting or throw a plain settings error. */
export function registeredSetting(key: string): SettingSpec {
  const found = SETTINGS_REGISTRY.find((entry) => entry.key === key);
  if (found === undefined) throw new Error(`unknown setting ${JSON.stringify(key)}`);
  return found;
}

/** Persist a value through the declaration that owns the setting. */
export function writeRegisteredSetting(settings: SettingsManager, key: string, value: unknown, getenv: Machine["getenv"]): void {
  const spec = registeredSetting(key);
  if (spec.write === undefined) throw new Error(`${key} is read-only`);
  spec.write(settings, value, getenv);
}

/** Clear a setting through its declaration: most keys leave settings.json so the next level
 *  wins. A read-only setting has no clear and is refused. */
export function clearRegisteredSetting(settings: SettingsManager, key: string, getenv: Machine["getenv"]): void {
  const spec = registeredSetting(key);
  if (spec.clear === undefined) throw new Error(`${key} is read-only`);
  spec.clear(settings, getenv);
}
