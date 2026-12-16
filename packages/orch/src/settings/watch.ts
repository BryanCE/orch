import * as filesystem from "node:fs";
import * as path from "node:path";
import { ensurePrivateDir, errorMessage, isDirectory } from "../util.ts";
import { namesFile } from "./schema.ts";
import type { GlobalSettings, SettingsWatch, SettingsWatchOptions } from "../types/settings.ts";
import type { SettingsManager } from "../types/services.ts";

/** What a file watch loads and hands on. */
export interface FileWatchOptions<T> {
  /** Read the file now. A throw keeps the last value and warns once per distinct failure. */
  load: () => T;
  onChange: (value: T) => void;
  onWarn?: (message: string) => void;
  /** The highest directory the watch may stand in. While a directory between it and the file is
   *  missing, the watch stands in the deepest one that exists and moves down as each appears. */
  floor: string;
  /** The floor itself is gone: the watch has stopped. */
  onGone?: () => void;
}

/**
 * The ONE file watch every settings file goes through: the global file and each project file.
 * Event driven only: a directory event is the one trigger, with no timer behind it.
 *
 * It watches a DIRECTORY, not the file: a settings file is written tmp+rename, so a file watch
 * follows the old inode and goes deaf after the first write. It stands in the file's directory,
 * or, while that is missing, in the deepest existing directory at or below `floor`, and moves as
 * directories appear and go.
 *
 * One save raises several directory events. Each reloads at once; an event for a file whose
 * signature the last load already read is skipped, so a save publishes once. An invalid file
 * keeps the last-good value and warns once per distinct failure: a file saved broken mid-edit
 * must not spam the log on every keystroke. The first load is the caller's, unguarded.
 */
export function watchFile<T>(file: string, opts: FileWatchOptions<T>): SettingsWatch {
  const target = path.resolve(file);
  const floor = path.resolve(opts.floor);
  const name = path.basename(target);
  let stopped = false;
  let watcher: filesystem.FSWatcher | undefined;
  let loadedStat = statSignature(target);
  let badState: string | undefined;

  // Keeping the last-good value is the absence of a call, not a cached copy: a failed load never
  // reaches onChange, so the caller still holds the last value that loaded cleanly.
  const reload = (): void => {
    if (stopped) return;
    const { stat, outcome } = stableLoad(target, opts.load);
    if (outcome.ok) {
      loadedStat = stat;
      badState = undefined;
      opts.onChange(outcome.value);
      return;
    }
    const message = errorMessage(outcome.error);
    const state = `${stat}:${message}`;
    if (state !== badState) {
      badState = state;
      opts.onWarn?.(message);
    }
  };

  const onEvent = (): void => {
    if (statSignature(target) !== loadedStat) reload();
  };

  const stop = (): void => {
    if (stopped) return;
    stopped = true;
    watcher?.close();
    watcher = undefined;
  };

  const arm = (): void => {
    watcher?.close();
    watcher = undefined;
    if (stopped) return;
    const standing = deepestDirectory(path.dirname(target), floor);
    if (standing === null) {
      stop();
      opts.onGone?.();
      return;
    }
    const atFile = standing === path.dirname(target);
    const next = atFile ? name : path.relative(standing, target).split(path.sep)[0] ?? name;
    const moved = (): void => {
      arm();
      onEvent();
    };
    try {
      watcher = filesystem.watch(standing, { persistent: false }, (_event, filename) => {
        if (stopped) return;
        if (!isDirectory(standing)) moved();
        else if (atFile) { if (namesFile(name, filename)) onEvent(); }
        else if (filename?.toString() === next && isDirectory(path.join(standing, next))) moved();
      });
    } catch (error: unknown) {
      opts.onWarn?.(errorMessage(error));
      return;
    }
    watcher.on("error", (error: Error) => {
      if (stopped) return;
      if (isDirectory(standing)) opts.onWarn?.(errorMessage(error));
      moved();
    });
  };

  arm();
  return { stop, reload };
}

/** Watches the global file the manager reads, from its directory, which it makes private.
 *  Taking the manager, not a path, is what keeps an orch dir from being handed in as the file:
 *  the watch then guards the dir's parent. */
export function watchSettings<T extends GlobalSettings>(settings: Pick<SettingsManager, "file">, opts: SettingsWatchOptions<T>): SettingsWatch {
  const directory = path.dirname(settings.file);
  ensurePrivateDir(directory);
  // The first load is deliberately unguarded: settings that cannot be read at startup is fatal
  // to the caller, not something to warn about and continue on.
  const initial = opts.load();
  const watch = watchFile(settings.file, {
    load: opts.load,
    onChange: opts.onChange,
    floor: directory,
    ...(opts.onWarn === undefined ? {} : { onWarn: opts.onWarn }),
    onGone: () => opts.onWarn?.(`${directory} is gone: settings changes are no longer followed`),
  });
  opts.onChange(initial);
  return watch;
}

/** The deepest existing directory from `start` up to `floor`, or null when even `floor` is gone
 *  or `start` is not under it. */
export function deepestDirectory(start: string, floor: string): string | null {
  const relative = path.relative(floor, start);
  if (relative === ".." || relative.startsWith(`..${path.sep}`) || path.isAbsolute(relative)) return null;
  let directory = start;
  for (;;) {
    if (isDirectory(directory)) return directory;
    if (directory === floor) return null;
    directory = path.dirname(directory);
  }
}

/** The loads of a file that writes keep replacing. */
const STABLE_LOAD_ATTEMPTS = 3;

type LoadOutcome<T> = { readonly ok: true; readonly value: T } | { readonly ok: false; readonly error: unknown };

function loadOnce<T>(load: () => T): LoadOutcome<T> {
  try {
    return { ok: true, value: load() };
  } catch (error: unknown) {
    return { ok: false, error };
  }
}

/** The file loaded with the signature of what it loaded: a write that lands between the signature and the
 *  load makes the load run again, so one broken write warns once. */
function stableLoad<T>(target: string, load: () => T): { stat: string; outcome: LoadOutcome<T> } {
  let stat = statSignature(target);
  let outcome = loadOnce(load);
  for (let attempt = 1; attempt < STABLE_LOAD_ATTEMPTS; attempt++) {
    const after = statSignature(target);
    if (after === stat) break;
    stat = after;
    outcome = loadOnce(load);
  }
  return { stat, outcome };
}

function statSignature(file: string): string {
  try {
    const stat = filesystem.statSync(file);
    return `${stat.mtimeMs}:${stat.size}:${stat.ino}`;
  } catch {
    return "missing";
  }
}
