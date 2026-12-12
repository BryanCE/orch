// The settings `orch settings` reads and writes, held as a copy of the files orchd owns: this
// machine's, or with --host a linked host's. Every writer runs against the copy, as it runs
// against a file; `save` then sends each changed file to orchd, which writes it.
import { projectSettingsManager, settingsManagerOver } from "../settings/manager.ts";
import { inMemorySettingsStorage, type HeldSettingsStorage } from "../settings/storage.ts";
import { reportedSettingsPath } from "../settings/schema.ts";
import { callDaemon } from "./daemon.ts";
import { registerCaller } from "./self.ts";
import type { ResultOf } from "../protocol/methods.ts";
import type { DaemonClient, SettingsManager } from "../types/services.ts";

/** One `orch settings` run's files. */
export interface SettingsSession {
  /** The linked host whose files these are, or null for this machine's. */
  readonly host: string | null;
  /** The install file every project inherits. */
  readonly install: SettingsManager;
  /** The project file of the directory this runs in, or null where there is none. */
  readonly local: SettingsManager | null;
  /** The settings in force here: the project's over the install's, or the install's alone. */
  readonly shown: SettingsManager;
  /** Run `write` against the copy, then have orchd write each file it changed. Throws the
   *  writer's or orchd's refusal; the copy then holds what orchd holds. */
  save(write: () => void): Promise<void>;
}

/** The project a client acts for: the directory its settings view reads, or none in the install's own. */
export function projectDirectoryOf(settings: SettingsManager): string | null {
  return settings.scope.kind === "install" ? null : settings.scope.directory;
}

interface HeldFile {
  readonly storage: HeldSettingsStorage;
  /** The project directory this file belongs to, or null for the install file. */
  readonly project: string | null;
}

/** The timeout of a call that crosses to a linked host: the link's own, not a local one. */
function callTimeout(services: DaemonClient, host: string | null): number | undefined {
  return host === null ? undefined : services.settings.current().links.deliver_timeout_ms;
}

/** Each file's change, written by orchd, the install file first. */
async function writeChanged(services: DaemonClient, host: string | null, files: readonly HeldFile[]): Promise<void> {
  for (const held of files) {
    const change = held.storage.change();
    if (change === null) continue;
    let answer: ResultOf<"settings-write">;
    try {
      answer = await callDaemon(services, "settings-write", { host, project: held.project, base: change.base, next: change.next }, {}, callTimeout(services, host));
    } catch (error: unknown) {
      held.storage.settle(change.base);
      throw error;
    }
    held.storage.settle(answer.text);
    for (const path of answer.rewrote) process.stdout.write(`rewrote ${path}${host === null ? "" : ` on ${host}`}\n`);
  }
}

/** Read the files from orchd: this machine's, or `host`'s. `project` is the directory whose
 *  project file to read too, or null for the install file alone. */
export async function openSettingsSession(services: DaemonClient, host: string | null, project: string | null): Promise<SettingsSession> {
  // orchd rules on who writes; it knows a raw terminal as the human only once it has a row.
  await registerCaller(services);
  const read = await callDaemon(services, "settings-read", { ...(host === null ? {} : { host }), ...(project === null ? {} : { project }) }, {}, callTimeout(services, host));
  const installStorage = inMemorySettingsStorage(read.install.text, reportedSettingsPath(read.install.file));
  const install = settingsManagerOver(installStorage);
  const files: HeldFile[] = [{ storage: installStorage, project: null }];
  let local: SettingsManager | null = null;
  if (read.project !== null) {
    const projectStorage = inMemorySettingsStorage(read.project.text, reportedSettingsPath(read.project.file));
    local = projectSettingsManager(read.project.directory, install, () => projectStorage);
    files.push({ storage: projectStorage, project: read.project.directory });
  }
  return {
    host: read.host,
    install,
    local,
    shown: local ?? install,
    save: async (write) => {
      try {
        write();
      } catch (error: unknown) {
        for (const held of files) {
          const change = held.storage.change();
          if (change !== null) held.storage.settle(change.base);
        }
        throw error;
      }
      await writeChanged(services, read.host, files);
    },
  };
}
