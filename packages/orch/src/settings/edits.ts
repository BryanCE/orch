// What one settings write changed, as the leaves it set and dropped. The CLI writes into its copy
// of a file; orchd takes the change as these edits and applies them to the file as it is now, so
// two writers of different keys keep each other's change, and orchd rules on exactly the keys
// that changed.
import { errorMessage, isRecord } from "../util.ts";
import { SETTINGS_REGISTRY } from "./registry.ts";
import { SCHEMA_VERSION_KEY } from "./schema.ts";
import type { SettingsRepair } from "../types/settings.ts";

/** One leaf a write set or dropped. */
export type SettingsEdit = Extract<SettingsRepair, { readonly kind: "set" | "drop" }>;

/** The JSON root of a settings file's text, or an empty root for a file that is not there. */
function rootOf(file: string, text: string | null): unknown {
  if (text === null) return {};
  try {
    return JSON.parse(text);
  } catch (error: unknown) {
    throw new Error(`${file} is not JSON, so orch cannot tell what changed in it: ${errorMessage(error)}`);
  }
}

function sameValue(left: unknown, right: unknown): boolean {
  return JSON.stringify(left) === JSON.stringify(right);
}

function walk(path: readonly string[], base: unknown, next: unknown, edits: SettingsEdit[]): void {
  if (isRecord(base) || isRecord(next)) {
    if (path.length > 0 && !isRecord(next) && next !== undefined) {
      edits.push({ kind: "set", path: path.join("."), value: next });
      return;
    }
    // An empty object has no leaves to walk, so it is set whole, or the write would drop it.
    if (path.length > 0 && isRecord(next) && Object.keys(next).length === 0 && !isRecord(base)) {
      edits.push({ kind: "set", path: path.join("."), value: next });
      return;
    }
    const before = isRecord(base) ? base : {};
    const after = isRecord(next) ? next : {};
    if (path.length > 0 && !isRecord(base) && base !== undefined) edits.push({ kind: "drop", path: path.join(".") });
    for (const key of new Set([...Object.keys(before), ...Object.keys(after)])) walk([...path, key], before[key], after[key], edits);
    return;
  }
  if (sameValue(base, next)) return;
  edits.push(next === undefined ? { kind: "drop", path: path.join(".") } : { kind: "set", path: path.join("."), value: next });
}

/** The leaves `next` sets or drops against `base`: the text a writer read and the text it made.
 *  The schema version is the file's own, so it is never an edit. */
export function settingsEdits(file: string, base: string | null, next: string): SettingsEdit[] {
  const edits: SettingsEdit[] = [];
  walk([], rootOf(file, base), rootOf(file, next), edits);
  return edits.filter((edit) => edit.path !== SCHEMA_VERSION_KEY);
}

/** The registry key an edited leaf belongs to, or the leaf's own path when no registered key
 *  holds it. */
export function editedKey(path: string): string {
  let held: string | null = null;
  for (const { key } of SETTINGS_REGISTRY) {
    if ((path === key || path.startsWith(`${key}.`)) && (held === null || key.length > held.length)) held = key;
  }
  return held ?? path;
}

/** Each key the edits change, once, in the order they first change it. */
export function editedKeys(edits: readonly SettingsEdit[]): string[] {
  return [...new Set(edits.map((edit) => editedKey(edit.path)))];
}
