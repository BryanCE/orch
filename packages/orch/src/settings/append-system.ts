// The user's prompt entries: text orch puts in the header of every task it gives an agent, on
// every harness. Each settings level keeps its entries in one file, which
// `orchs.append_system_prompt` names. The project level wins over the global level.
import * as filesystem from "node:fs";
import * as path from "node:path";
import { errnoCode } from "../util.ts";
import { expandHome } from "../shared/home.ts";
import { SETTINGS_DEFAULTS } from "./schema.ts";
import { globalOnlySettings, managedProjectSettings, type ProjectSettings } from "./project.ts";
import { globalManagerOf } from "./manager.ts";
import { clearSettingsValue, writeSettingsValue } from "./write.ts";
import type { SettingsManager } from "../types/services.ts";
import type { Machine } from "../machine.ts";

export const APPEND_SYSTEM_KEY = "orchs.append_system_prompt";

/** One entry: trimmed, not empty, and with no blank line inside, because a blank line is what
 *  separates entries in the file. `promptEntry` is its only mint. */
export type PromptEntry = string & { readonly __brand: "PromptEntry" };

/** Text as one entry, its blank lines dropped. Null when nothing is left. */
export function promptEntry(text: string): PromptEntry | null {
  const lines = text.split("\n").map((line) => line.trimEnd()).filter((line) => line.trim() !== "");
  const entry = lines.join("\n").trim();
  return isPromptEntry(entry) ? entry : null;
}

function isPromptEntry(text: string): text is PromptEntry {
  return text !== "" && text === text.trim() && !/\n\s*\n/.test(text);
}

/** An absolute path to a prompt entries file. `promptPath` is its only mint. */
export type PromptPath = string & { readonly __brand: "PromptPath" };

/** `text` as an absolute path: `~` expanded, a relative path resolved against `base`. */
export function promptPath(base: string, text: string, getenv: Machine["getenv"]): PromptPath {
  const resolved = path.resolve(base, expandHome(text.trim(), getenv));
  if (!isPromptPath(resolved)) throw new Error(`${resolved} is not an absolute path.`);
  return resolved;
}

function isPromptPath(file: string): file is PromptPath {
  return path.isAbsolute(file);
}

/** The file a level reads. `default` is orch's own file beside the level's settings file, which
 *  clear deletes. `named` is a file the user named in the setting, which clear never deletes. */
export type PromptFile =
  | { readonly kind: "default"; readonly path: PromptPath }
  | { readonly kind: "named"; readonly path: PromptPath };

/** One level's file and the entries in it, in order. */
export interface PromptEntries {
  readonly file: PromptFile;
  readonly entries: readonly PromptEntry[];
}

/** A settings level: the directory its settings file sits in, and the file it reads. */
interface PromptLevel {
  readonly directory: string;
  readonly file: PromptFile;
}

function defaultFile(directory: string, getenv: Machine["getenv"]): PromptFile {
  return { kind: "default", path: promptPath(directory, SETTINGS_DEFAULTS.orchs.append_system_prompt, getenv) };
}

/** The level whose settings file is `settingsFile` and whose setting holds `named`. */
function promptLevel(settingsFile: string, named: string | undefined, getenv: Machine["getenv"]): PromptLevel {
  const directory = path.dirname(settingsFile);
  const file: PromptFile = named === undefined || named === SETTINGS_DEFAULTS.orchs.append_system_prompt
    ? defaultFile(directory, getenv)
    : { kind: "named", path: promptPath(directory, named, getenv) };
  return { directory, file };
}

/** The project's own level, or null when the project has no settings file of its own. */
function projectLevel(project: ProjectSettings, getenv: Machine["getenv"]): PromptLevel | null {
  return project.file === null ? null : promptLevel(project.file, project.values?.orchs?.append_system_prompt, getenv);
}

/** The global file's level. The merged value is the global file's whenever the project names no file. */
function globalLevel(project: ProjectSettings, globalFile: string, getenv: Machine["getenv"]): PromptLevel {
  return promptLevel(globalFile, project.settings.orchs.append_system_prompt, getenv);
}

function parseEntries(text: string): PromptEntry[] {
  return text.split(/\n\s*\n/).map(promptEntry).filter((entry): entry is PromptEntry => entry !== null);
}

function readEntries(file: PromptFile): PromptEntry[] {
  try {
    return parseEntries(filesystem.readFileSync(file.path, "utf8"));
  } catch (error: unknown) {
    if (errnoCode(error) === "ENOENT") return [];
    throw new Error(`${APPEND_SYSTEM_KEY}: cannot read ${file.path}: ${errnoCode(error) ?? String(error)}`);
  }
}

/** Write the entries back. A default file left with no entries is deleted. */
function writeEntries(file: PromptFile, entries: readonly PromptEntry[]): PromptEntries {
  if (entries.length === 0 && file.kind === "default") {
    filesystem.rmSync(file.path, { force: true });
  } else {
    filesystem.mkdirSync(path.dirname(file.path), { recursive: true });
    filesystem.writeFileSync(file.path, entries.length === 0 ? "" : `${entries.join("\n\n")}\n`);
  }
  return { file, entries };
}

/**
 * The entries for this project's agents. A project that names a file, or has entries in its
 * default file, decides. Otherwise the global level does. Empty when neither has any.
 */
export function appendedEntries(project: ProjectSettings, globalFile: string, getenv: Machine["getenv"]): readonly PromptEntry[] {
  const own = projectLevel(project, getenv);
  const entries = own === null ? [] : readEntries(own.file);
  if (own !== null && (entries.length > 0 || own.file.kind === "named")) return entries;
  return readEntries(globalLevel(project, globalFile, getenv).file);
}

/** The level this manager writes. A view writes the global file. */
function managedLevel(settings: SettingsManager, getenv: Machine["getenv"]): PromptLevel {
  const scope = settings.scope;
  switch (scope.kind) {
    case "global":
    case "view": {
      const global = globalManagerOf(settings);
      return globalLevel(globalOnlySettings(global), global.file, getenv);
    }
    case "project": {
      const project = managedProjectSettings(settings, scope);
      return projectLevel(project, getenv) ?? globalLevel(project, scope.global.file, getenv);
    }
    default: {
      const exhaustive: never = scope;
      return exhaustive;
    }
  }
}

/** This level's file and its entries. */
export function promptEntries(settings: SettingsManager, getenv: Machine["getenv"]): PromptEntries {
  const { file } = managedLevel(settings, getenv);
  return { file, entries: readEntries(file) };
}

/** Add one entry at the end. An entry the level already holds is not added again. */
export function addPromptEntry(settings: SettingsManager, entry: PromptEntry, getenv: Machine["getenv"]): PromptEntries {
  const { file, entries } = promptEntries(settings, getenv);
  return entries.includes(entry) ? { file, entries } : writeEntries(file, [...entries, entry]);
}

/** Remove the entry at `position`, counted from 1 as `orch settings prompt` lists them. */
export function removePromptEntry(settings: SettingsManager, position: number, getenv: Machine["getenv"]): PromptEntries {
  const { file, entries } = promptEntries(settings, getenv);
  if (position < 1 || position > entries.length) throw new Error(`No prompt entry ${position} in ${file.path}: it holds ${entries.length}.`);
  return writeEntries(file, entries.filter((_, index) => index !== position - 1));
}

/** Drop every entry this level adds: delete its default file, and stop reading a file the user
 *  named, which stays on disk. A project level then falls back to the global level. */
export function clearPromptEntries(settings: SettingsManager, getenv: Machine["getenv"]): PromptEntries {
  const { directory, file } = managedLevel(settings, getenv);
  if (file.kind === "named") clearSettingsValue(settings, APPEND_SYSTEM_KEY);
  return writeEntries(defaultFile(directory, getenv), []);
}

function isFile(file: PromptPath): boolean {
  return filesystem.statSync(file, { throwIfNoEntry: false })?.isFile() === true;
}

/** Make `file` this level's file. A missing file is made empty. */
export function namePromptFile(settings: SettingsManager, file: PromptPath): void {
  filesystem.mkdirSync(path.dirname(file), { recursive: true });
  filesystem.appendFileSync(file, "");
  writeSettingsValue(settings, APPEND_SYSTEM_KEY, file);
}

/** The registry's writer. A file that exists becomes the setting, as an absolute path. Any other
 *  text is one entry. One word that names no file is refused: it is a mistyped path. */
export function writeAppendSystemPrompt(settings: SettingsManager, value: unknown, getenv: Machine["getenv"]): void {
  return writeAppendSystemPromptFrom(settings, value, process.cwd(), getenv);
}

export function writeAppendSystemPromptFrom(settings: SettingsManager, value: unknown, base: string, getenv: Machine["getenv"]): void {
  if (typeof value !== "string" || value.trim() === "") throw new Error(`${APPEND_SYSTEM_KEY} takes a file path or the text of one entry`);
  const named = promptPath(base, value, getenv);
  if (isFile(named)) return namePromptFile(settings, named);
  const entry = promptEntry(value);
  if (entry === null || !/\s/.test(entry)) throw new Error(`${APPEND_SYSTEM_KEY}: ${value.trim()} names no file. Give a file that exists, or the text of one entry.`);
  addPromptEntry(settings, entry, getenv);
}
