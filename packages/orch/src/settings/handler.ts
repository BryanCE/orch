import * as path from "node:path";
import { errorMessage, isDirectory } from "../util.ts";
import { absentSettingsMessage } from "./read.ts";
import { installOnlySettings, projectFilePath, projectSettings, validProjectSettings, type ProjectSettings } from "./project.ts";
import { projectSettingsManager } from "./manager.ts";
import { watchFile, watchSettings } from "./watch.ts";
import type { SettingsChange, SettingsHandler, SettingsManager } from "../types/services.ts";
import type { SettingsWatch } from "../types/settings.ts";

/** One project held: its settings as last loaded, and the watch that keeps them current. */
interface HeldProject {
  value: ProjectSettings;
  readonly watch: SettingsWatch;
}

/**
 * The settings handler over `install`: see {@link SettingsHandler}. `onWarn` hears a settings
 * file that failed to load (the last good value stays) and a subscriber that threw.
 */
export function createSettingsHandler(install: SettingsManager, onWarn: (message: string) => void): SettingsHandler {
  const listeners = new Set<(change: SettingsChange) => void>();
  const projects = new Map<string, HeldProject>();
  let installWatch: SettingsWatch | undefined;
  let stopped = false;

  const emit = (change: SettingsChange): void => {
    for (const listener of [...listeners]) {
      try {
        listener(change);
      } catch (error: unknown) {
        onWarn(`a settings subscriber failed on a ${change.kind} change: ${errorMessage(error)}`);
      }
    }
  };

  /** The install settings moved, so every project's merge and file path may have: drop them all.
   *  Each is held again, from the new install settings, the next time it is asked for. */
  const dropProjects = (): void => {
    for (const held of projects.values()) held.watch.stop();
    projects.clear();
  };

  const holdProject = (directory: string): ProjectSettings => {
    const key = path.resolve(directory);
    const held = projects.get(key);
    if (held !== undefined) return held.value;
    const file = projectFilePath(key, install);
    const value = projectSettings(key, install);
    // A project directory that is not there has nothing to follow: its value is served as read.
    if (file === null || stopped || !isDirectory(key)) return value;
    const entry: HeldProject = {
      value,
      watch: watchFile(file, {
        // A file that will not parse, such as one caught mid-save, keeps the last good value.
        load: () => {
          const next = projectSettings(key, install);
          validProjectSettings(next);
          return next;
        },
        onChange: (next) => {
          entry.value = next;
          emit({ kind: "project", directory: key });
        },
        onWarn,
        floor: key,
        onGone: () => {
          projects.delete(key);
          emit({ kind: "project", directory: key });
        },
      }),
    };
    projects.set(key, entry);
    return entry.value;
  };

  return {
    forProject: (directory) => directory === null ? installOnlySettings(install) : holdProject(directory),
    editInstall: () => install,
    editProject: (directory) => projectFilePath(directory, install) === null ? null : projectSettingsManager(directory, install),
    subscribe: (listener) => {
      listeners.add(listener);
      return () => { listeners.delete(listener); };
    },
    followInstall: () => {
      if (installWatch !== undefined || stopped) return;
      let started = false;
      installWatch = watchSettings(install, {
        load: () => {
          const next = install.reload();
          if (next === null) throw new Error(absentSettingsMessage(install.file));
          return next;
        },
        onChange: () => {
          // The first load is the start, not a change.
          if (!started) {
            started = true;
            return;
          }
          dropProjects();
          emit({ kind: "install" });
        },
        onWarn,
      });
    },
    following: () => installWatch !== undefined,
    reload: () => {
      if (installWatch !== undefined) {
        installWatch.reload();
        return;
      }
      install.reload();
      dropProjects();
      emit({ kind: "install" });
    },
    stop: () => {
      stopped = true;
      installWatch?.stop();
      installWatch = undefined;
      dropProjects();
      listeners.clear();
    },
  };
}
