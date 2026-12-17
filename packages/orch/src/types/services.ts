import type { GlobalSettings, OrchSettings } from "./settings.ts";
import type { ProjectSettings } from "../settings/project.ts";
import type { Logger, OrchDir } from "./core.ts";
import type { Host } from "./host.ts";
import type { SettingsFilePath, TunedSettings } from "../settings/schema.ts";
import type { ModelCatalogue } from "./adapter.ts";
import type { Machine } from "../machine.ts";
import type { Here } from "../protocol/shapes/host.ts";

/** Which file a manager writes: the global file; one project directory's file over its global file's; or, for a view, the global file under a project's merged reads. */
export type SettingsScope =
  | { readonly kind: "global" }
  | { readonly kind: "project"; readonly directory: string; readonly global: SettingsManager }
  | { readonly kind: "view"; readonly directory: string; readonly global: SettingsManager };

/** Parsed settings for one process. `current()` is cheap after the first call:
 * the parsed value is held until `reload()`. The daemon's file watcher calls
 * `reload()`; the CLI never needs to. */
export interface SettingsManager {
  /** The settings file path, for messages and for watching its directory. */
  readonly file: SettingsFilePath;
  /** Which file `update` writes, and so which schema a write is validated with. */
  readonly scope: SettingsScope;
  /** Throws the "does not exist ... Run: orch setup" error when the file is absent. */
  current(): OrchSettings;
  /** Null when the file is absent. A malformed file still throws. */
  currentOrNull(): OrchSettings | null;
  /** The file's settings, or the defaults when there is no settings file. */
  effective(): TunedSettings;
  /** The text of the file `update` writes, as it stands; null when it is absent. */
  text(): string | null;
  /** Re-read storage and hold what it gives. Returns what `currentOrNull()` now returns. A file
   *  that will not load throws, and the value held before stays. */
  reload(): OrchSettings | null;
  /** Apply one text-level mutation under the storage lock, then drop the held value so the next
   * current() re-reads. Lock timings come from the lock group of the settings as they are before
   * the write; malformed files use the built-in lock policy. */
  update(mutate: (current: string | null) => string): void;
}

/** Everything a process is composed from. Built once per root (CLI, daemon,
 * extension registration), passed down, never rebuilt below a root. */
export interface Services {
  readonly machine: Machine;
  readonly orchDir: OrchDir;
  readonly settings: SettingsManager;
  readonly logger: Logger;
  readonly host: Host;
}

/** orchd's view of the global file: its global-only keys alone. orchd serves every project at
 *  once, so it holds no one merged value, and a read of a project key through it does not compile. */
export interface GlobalSettingsManager extends Pick<SettingsManager, "file" | "scope" | "update"> {
  current(): GlobalSettings;
  currentOrNull(): GlobalSettings | null;
  /** The file's settings, or the defaults when there is no settings file. */
  effective(): TunedSettings;
  reload(): GlobalSettings | null;
}

/** Which settings changed: the global file, which every project's settings rest on, or one
 *  project directory's file. */
export type SettingsChange =
  | { readonly kind: "global" }
  | { readonly kind: "project"; readonly directory: string };

/**
 * The base layer of orchd's runtime: settings held as state. It loads the global settings at
 * start and holds each project's settings from the first time the project is asked for. A
 * settings file's directory event is the one thing that changes that state; the new value takes
 * effect at once and every subscriber is told. Nothing above it reads a settings file.
 */
export interface SettingsHandler {
  /** The held settings of `directory`'s project file over the global file. Null: the global
   *  file alone, every key, for a read that serves no one project. */
  readonly forProject: (directory: string | null) => ProjectSettings;
  /** The global file's manager, for an edit of the file itself: its text as it stands, and a
   *  write. A read of a setting goes through `forProject`. */
  readonly editGlobal: () => SettingsManager;
  /** `directory`'s project file's manager, for an edit of that file: its text as it stands, and a
   *  write. Null where `directory` holds the global file, which has no project file. */
  readonly editProject: (directory: string) => SettingsManager | null;
  /** Be told of every change after it has taken effect. Returns the unsubscribe. */
  readonly subscribe: (listener: (change: SettingsChange) => void) => () => void;
  /** Follow the global file's directory events. orchd's root does it once; a handler over
   *  in-memory settings never does. */
  readonly followGlobal: () => void;
  /** True while the global file's events are followed. */
  readonly following: () => boolean;
  /** Load every settings file now, as an edit would: `orch reload` asks for it. */
  readonly reload: () => void;
  /** Stop every watch. */
  readonly stop: () => void;
}

/** orchd's services: a client's, with the global settings alone, the merged settings of any
 *  project directory, and the model catalogue only orchd builds, because it runs the harnesses
 *  to ask what they can run. */
export interface DaemonServices extends Omit<Services, "settings"> {
  readonly settings: GlobalSettingsManager;
  /** The settings handler every setting is served from. */
  readonly settingsHandler: SettingsHandler;
  /** The handler's `forProject`: the project file of `directory` over the global file, as
   *  held. Null: the global file alone. */
  readonly settingsFor: (directory: string | null) => ProjectSettings;
  readonly models: ModelCatalogue;
  /** This orchd's own host, read once at its root. */
  readonly here: Here;
}

/** What server code needs to reach orchd or a plexer: the root, the global settings, a logger. */
export type DaemonContext = Pick<DaemonServices, "orchDir" | "settings" | "logger" | "machine" | "here">;

export type SettingsService = Pick<Services, "settings">;
/** What a command needs to reach orchd: the root, the settings, and a logger. */
export type DaemonClient = Pick<Services, "orchDir" | "settings" | "logger" | "machine">;
