import { afterEach, describe, expect, test } from "bun:test";
import { resolveSpawnNames } from "../src/commands/spawn/names.ts";
import { claimSpawnNames } from "../src/daemon/server/spawn/admission.ts";
import { parseSpawnFlags } from "../src/commands/spawn/flags.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { loadPresence, spawnedRecords } from "../src/presence/store.ts";
import { indexPresenceById } from "../src/shared/lookup.ts";
import { parseCommand } from "../src/commands/registry.ts";
import { UsageError } from "../src/cli/spec.ts";

import type { OrchDir } from "../src/types/core.ts";
import { TEST_HERE } from "./helpers/host.ts";
const dirs: OrchDir[] = [];
const SPAWN = parseCommand("spawn", []);
const oldDir = process.env.ORCH_DIR;

function makeDir(): OrchDir {
  const dir = tempOrchDir("orch-namelist-");
  dirs.push(dir);
  writeSettingsFixture(dir, {});
  process.env.ORCH_DIR = dir;
  return dir;
}

afterEach(() => {
  for (const dir of dirs.splice(0)) removeTempDir(dir);
  if (oldDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = oldDir;
});

// `orch spawn <name>` — naming is REQUIRED and there is no default name. Naming
// an agent is part of creating it, not an option alongside
// it: the names ARE the positional arguments, and how many you give is how many
// panes you get. A count is not a name, and an ordinal like `fix-1` says nothing
// about the slice that pane holds.
describe("spawn names every agent positionally, at creation", () => {
  test("the positional arguments are the names, one per pane", () => {
    expect(resolveSpawnNames(SPAWN, ["api", "worker", "checker"]))
      .toEqual(["api", "worker", "checker"]);
  });

  test("the pane count is how many names were given", () => {
    expect(resolveSpawnNames(SPAWN, ["only-one"]).length).toBe(1);
  });

  test("spawning with no name at all is refused with the spec's usage", () => {
    expect(() => resolveSpawnNames(SPAWN, [])).toThrow(UsageError);
    expect(() => resolveSpawnNames(SPAWN, [])).toThrow(/usage: orch spawn/);
  });

  test("a bare count is not a name and is refused", () => {
    expect(() => resolveSpawnNames(SPAWN, ["4"])).toThrow(/name/i);
  });

  test("the same name twice would collide, so it is refused before anything is created", () => {
    expect(() => resolveSpawnNames(SPAWN, ["api", "api"])).toThrow(/api/);
  });

  test("every name is validated, so one bad name creates nothing", () => {
    expect(() => resolveSpawnNames(SPAWN, ["api", "not a valid name!"])).toThrow(UsageError);
  });

  test("--name is gone: naming is positional, so the flag is an unknown flag", () => {
    expect(() => parseSpawnFlags(["--name", "api"])).toThrow("unknown flag --name");
  });

  test("claimSpawnNames takes the resolved names and asserts each is free", () => {
    const dir = makeDir();
    const views = spawnedRecords(dir);
    const presence = indexPresenceById(loadPresence(TEST_HERE, dir).values());
    expect(claimSpawnNames(views, presence, ["api", "worker"], "")).toEqual(["api", "worker"]);
  });
});
