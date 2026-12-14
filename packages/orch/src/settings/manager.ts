import type { SettingsManager } from "../types/services.ts";
import type { OrchDir } from "../types/core.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { SettingsFilePath, TunedSettings } from "./schema.ts";
import { fileSettingsStorage, inMemorySettingsStorage, projectSettingsStorage, type SettingsLockPolicy, type SettingsStorage } from "./storage.ts";
import { absentSettingsMessage, parseSettingsText, settingsFromFile } from "./read.ts";
import { SETTINGS_DEFAULTS, projectSettingsPath } from "./schema.ts";
import { projectFilePath, projectSettings } from "./project.ts";

/** What `effective` reads: the current settings, or when the read throws the last good ones this manager gave, or the defaults. Never throws. */
function effectiveOf(currentOrNull: () => OrchSettings | null): () => TunedSettings {
  let good: TunedSettings = SETTINGS_DEFAULTS;
  return () => {
    try {
      good = currentOrNull() ?? SETTINGS_DEFAULTS;
    } catch {
      // A malformed file keeps the last good settings.
    }
    return good;
  };
}

/** One parse per process until `reload()`. A malformed file throws from `currentOrNull`
 * every time it is asked, never caches the failure, so the next call after a fix succeeds.
 * A `reload()` that meets a malformed file throws and keeps the value held before it. */
export function settingsManagerOver(storage: SettingsStorage): SettingsManager {
  let held: { value: OrchSettings | null } | undefined;
  const load = (): OrchSettings | null => {
    const text = storage.read();
    return text === null ? null : settingsFromFile(storage.file, parseSettingsText(text, storage.file).settings);
  };
  const currentOrNull = (): OrchSettings | null => {
    held ??= { value: load() };
    return held.value;
  };
  return {
    file: storage.file,
    scope: { kind: "global" },
    currentOrNull,
    effective: effectiveOf(currentOrNull),
    text: () => storage.read(),
    current: () => {
      const value = currentOrNull();
      if (value === null) throw new Error(absentSettingsMessage(storage.file));
      return value;
    },
    reload: () => {
      held = { value: load() };
      return held.value;
    },
    update: (mutate) => {
      const text = storage.read();
      let policy: SettingsLockPolicy = SETTINGS_DEFAULTS.lock;
      if (text !== null) {
        try {
          policy = settingsFromFile(storage.file, parseSettingsText(text, storage.file).settings).lock;
        } catch {
          // The repair path writes a malformed file whose policy is unknowable.
        }
      }
      storage.withLock(policy, mutate);
      held = undefined;
    },
  };
}

export function fileSettingsManager(orchDir: OrchDir): SettingsManager {
  return settingsManagerOver(fileSettingsStorage(orchDir));
}

export function inMemorySettingsManager(text: string | null, file: SettingsFilePath): SettingsManager {
  return settingsManagerOver(inMemorySettingsStorage(text, file));
}

/** One project directory's file over its global file's. A read gives the merged settings, read now
 *  with no cache. A write lands in the project file, validated as a project file, under the
 *  global file's lock policy; the first write creates the file and its directory. */
export function projectSettingsManager(directory: string, global: SettingsManager, storageOf: (file: SettingsFilePath) => SettingsStorage = projectSettingsStorage): SettingsManager {
  const resolved = projectFilePath(directory, global);
  if (resolved === null) throw new Error(`${directory} is the directory that holds ${global.file}, so it has no project file. Write the global file.`);
  const storage = storageOf(projectSettingsPath(resolved));
  const read = (): string | null => storage.read();
  const merged = (): OrchSettings | null => global.currentOrNull() === null ? null : projectSettings(directory, global, read).settings;
  return {
    file: storage.file,
    scope: { kind: "project", directory, global },
    currentOrNull: merged,
    effective: effectiveOf(merged),
    text: read,
    current: () => {
      global.current();
      return projectSettings(directory, global, read).settings;
    },
    reload: () => {
      global.reload();
      return merged();
    },
    update: (mutate) => storage.withLock(global.current().lock, mutate),
  };
}

/** The settings of a process that acts for one project, the CLI or an agent's own process: a
 *  read gives the merged settings of `directory`, read once and held until `reload()` or a write;
 *  a write goes to the global file. */
export function projectViewSettingsManager(directory: string, global: SettingsManager): SettingsManager {
  let held: OrchSettings | undefined;
  const hold = (): OrchSettings => (held ??= projectSettings(directory, global).settings);
  const merged = (): OrchSettings | null => global.currentOrNull() === null ? null : hold();
  return {
    file: global.file,
    scope: { kind: "view", directory, global },
    currentOrNull: merged,
    effective: effectiveOf(merged),
    text: () => global.text(),
    current: () => {
      global.current();
      return hold();
    },
    reload: () => {
      global.reload();
      held = undefined;
      return merged();
    },
    update: (mutate) => {
      global.update(mutate);
      held = undefined;
    },
  };
}

/** The global file's own manager behind `settings`: itself, or the global a project manager or a view reads under. */
export function globalManagerOf(settings: SettingsManager): SettingsManager {
  return settings.scope.kind === "global" ? settings : settings.scope.global;
}
