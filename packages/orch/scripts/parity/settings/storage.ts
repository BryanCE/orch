import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { call, printCalls } from "../calls.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { projectSettingsPath } from "../../../src/settings/schema.ts";
import {
  fileSettingsStorage, inMemorySettingsStorage, projectSettingsStorage,
  type SettingsLockPolicy,
} from "../../../src/settings/storage.ts";

const given = process.argv[2];
if (typeof given !== "string") throw new Error("the parity script takes the directory to work in as its argument");
const work = join(given, "ts");
rmSync(work, { recursive: true, force: true });
mkdirSync(work, { recursive: true });

const POLICY: SettingsLockPolicy = { retries: 2, interval_ms: 1, stale_ms: 3_600_000 };
const projectFile = join(work, "project", ".orch", "settings.json");
const file = fileSettingsStorage(orchDirAt(join(work, "orch")));

/** The storages the calls act on, each named by what the call records. The two held ones keep
 *  their state from one call to the next. */
const stores = {
  file,
  project: projectSettingsStorage(projectSettingsPath(projectFile)),
  held: inMemorySettingsStorage("one\n", projectSettingsPath("/orch/settings.json")),
  empty: inMemorySettingsStorage(null, projectSettingsPath("/orch/settings.json")),
};
type StoreName = keyof typeof stores;

/** A message with the working directory taken out, so it reads the same wherever the test runs. */
function scrubbed(text: string): string {
  return text.split(work).join("<dir>");
}

const read = (name: StoreName): string | null => stores[name].read();

/** Lands `next` under the lock and answers the text the callback saw and the text read afterwards. */
function lock(name: StoreName, next: string): { seen: string | null; after: string | null } {
  let seen: string | null = null;
  stores[name].withLock(POLICY, (current) => {
    seen = current;
    return next;
  });
  return { seen, after: stores[name].read() };
}

/** The same write when a fresh lock file is held by another process: the write is refused. */
function lockHeld(name: "file" | "project"): string {
  const lockFile = `${stores[name].file}.lock`;
  writeFileSync(lockFile, "1");
  try {
    stores[name].withLock(POLICY, () => "never\n");
    return "wrote";
  } catch (error: unknown) {
    return scrubbed(error instanceof Error ? error.message : String(error));
  } finally {
    rmSync(lockFile, { force: true });
  }
}

/** The change a held storage reports, as base and next, or null. */
function change(name: "held" | "empty"): { base: string | null; next: string } | null {
  const found = stores[name].change();
  return found === null ? null : { base: found.base, next: found.next };
}

/** Takes `text` as the new start of a held storage and answers what it then reads. */
function settle(name: "held" | "empty", text: string | null): string | null {
  stores[name].settle(text);
  return stores[name].read();
}

printCalls([
  call("FileSettingsStorage.Read", read, "file"),
  call("FileSettingsStorage.WithLock", lock, "file", "first\n"),
  call("FileSettingsStorage.WithLock", lock, "file", "second\n"),
  call("FileSettingsStorage.Read", read, "file"),
  call("FileSettingsStorage.WithLock held", lockHeld, "file"),
  call("FileSettingsStorage.Read", read, "file"),
  call("ProjectSettingsStorage.Read", read, "project"),
  call("ProjectSettingsStorage.WithLock", lock, "project", "project\n"),
  call("ProjectSettingsStorage.WithLock held", lockHeld, "project"),
  call("InMemorySettingsStorage.Read", read, "held"),
  call("InMemorySettingsStorage.Change", change, "held"),
  call("InMemorySettingsStorage.WithLock", lock, "held", "two\n"),
  call("InMemorySettingsStorage.Change", change, "held"),
  call("InMemorySettingsStorage.WithLock", lock, "held", "one\n"),
  call("InMemorySettingsStorage.Change", change, "held"),
  call("InMemorySettingsStorage.Settle", settle, "held", "three\n"),
  call("InMemorySettingsStorage.Change", change, "held"),
  call("InMemorySettingsStorage.Read", read, "empty"),
  call("InMemorySettingsStorage.Change", change, "empty"),
  call("InMemorySettingsStorage.WithLock", lock, "empty", "made\n"),
  call("InMemorySettingsStorage.Change", change, "empty"),
  call("InMemorySettingsStorage.Settle", settle, "empty", null),
  call("InMemorySettingsStorage.Change", change, "empty"),
]);
