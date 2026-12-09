import { readFileSync } from "node:fs";
import type { SettingsDefect } from "../types/settings.ts";
import { errorMessage, errnoCode, valueAtPath } from "../util.ts";
import { pinnedSchemaValue } from "./schema-tree.ts";
import { checkSettingsKeys } from "./unknown-keys.ts";

type RawSettings = { readonly found: false } | { readonly found: true; readonly parsed: unknown } | { readonly found: true; readonly broken: string };

function rawSettingsOf(text: string | null): RawSettings {
  if (text === null) return { found: false };
  try {
    return { found: true, parsed: JSON.parse(text) };
  } catch (error: unknown) {
    return { found: true, broken: errorMessage(error) };
  }
}

function readSettingsText(file: string): string | null {
  try {
    return readFileSync(file, "utf8");
  } catch (error: unknown) {
    if (errnoCode(error) === "ENOENT") return null;
    throw error;
  }
}

function readRawSettings(file: string): RawSettings {
  return rawSettingsOf(readSettingsText(file));
}

/** What this build cannot read in a settings file's text, null for no file. */
export function settingsDefectsIn(text: string | null): readonly SettingsDefect[] {
  const raw = rawSettingsOf(text);
  if (!raw.found) return [];
  if ("broken" in raw) return [{ path: "", value: undefined, problem: `not valid JSON: ${raw.broken}` }];
  const { result, typos } = checkSettingsKeys(raw.parsed);
  const misspelled = typos.map((typo): SettingsDefect => ({ path: typo.key.at.join("."), value: typo.key.value, problem: "not a settings key", suggestion: typo.meant }));
  if (result.success) return misspelled;
  return [...misspelled, ...result.error.issues.map((issue): SettingsDefect => {
    const path = issue.path.join(".");
    const expected = pinnedSchemaValue(path);
    return { path, value: valueAtPath(raw.parsed, issue.path), problem: issue.message, ...(expected === undefined ? {} : { expected }) };
  })];
}

/** What this build cannot read: bad JSON, a misspelled key, or a bad value. A key another build wrote is not a defect. */
export function settingsDefects(file: string): readonly SettingsDefect[] {
  return settingsDefectsIn(readSettingsText(file));
}

/** The keys another build wrote, newer or older: this build keeps them on disk and ignores them. */
export function ignoredSettingsKeys(file: string): string[] {
  const raw = readRawSettings(file);
  if (!raw.found || "broken" in raw) return [];
  return checkSettingsKeys(raw.parsed).ignored.map((key) => key.at.join("."));
}
