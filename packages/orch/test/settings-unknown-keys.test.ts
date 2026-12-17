import { afterEach, describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { parseSettingsText } from "../src/settings/read.ts";
import { writeSettingsValue } from "../src/settings/write.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { checkSettingsKeys, withKeys, type UnknownKey } from "../src/settings/unknown-keys.ts";
import { valueAtPath } from "../src/util.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import type { OrchDir } from "../src/types/core.ts";

const directories: OrchDir[] = [];

function tempDir(): OrchDir {
  const directory = tempOrchDir("orch-settings-unknown-");
  directories.push(directory);
  return directory;
}

afterEach(() => {
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("unknown settings keys", () => {
  test("withKeys restores keys where their parent exists without changing the root", () => {
    const root: unknown = { queue: { max_retries: 2 } };
    const keys: UnknownKey[] = [
      { at: ["queue", "future"], value: 7 },
      { at: ["gone", "future"], value: 8 },
      { at: ["top"], value: "x" },
    ];
    expect(withKeys(root, keys)).toEqual({ queue: { max_retries: 2, future: 7 }, top: "x" });
    expect(root).toEqual({ queue: { max_retries: 2 } });
  });

  test("valueAtPath walks objects and arrays", () => {
    const root = { a: { b: [10, 20] } };
    expect(valueAtPath(root, ["a", "b", "1"])).toBe(20);
    expect(valueAtPath(root, ["a", "missing", "x"])).toBeUndefined();
    expect(valueAtPath(root, [])).toBe(root);
  });

  test("checkSettingsKeys sorts typos from ignored keys", () => {
    const check = checkSettingsKeys({ retentoin: { queue_days: 3 }, zzzz_key_from_a_newer_build: 1 });
    expect(check.typos).toHaveLength(1);
    expect(check.typos[0]).toMatchObject({ meant: "retention", key: { at: ["retentoin"] } });
    expect(check.ignored).toHaveLength(1);
    expect(check.ignored[0]?.at).toEqual(["zzzz_key_from_a_newer_build"]);
  });

  test("checkSettingsKeys finds nothing in a file of declared keys", () => {
    const check = checkSettingsKeys({});
    expect(check.typos).toEqual([]);
    expect(check.ignored).toEqual([]);
  });
});

describe("a key this build does not declare", () => {
  test("a key another build wrote is ignored on read", () => {
    const file = writeSettingsFixture(tempDir(), { fleet: { max_depth: 2, spawn_cap: 3 }, future_section: { on: true } });
    const parsed = parseSettingsText(readFileSync(file, "utf8"), file);
    expect(parsed.settings.fleet?.max_depth).toBe(2);
    expect(parsed.ignored.map((key) => key.at.join(".")).sort()).toEqual(["fleet.spawn_cap", "future_section"]);
  });

  test("a typo is refused and names the key it misspells", () => {
    const file = writeSettingsFixture(tempDir(), { lockd_commands: ["bun test"] });
    expect(() => parseSettingsText(readFileSync(file, "utf8"), file)).toThrow("lockd_commands (did you mean locked_commands?)");
  });

  test("a bad value on a declared key still fails", () => {
    const file = writeSettingsFixture(tempDir(), { fleet: { max_depth: "deep" }, future_section: {} });
    expect(() => parseSettingsText(readFileSync(file, "utf8"), file)).toThrow("invalid values");
  });

  test("a write keeps the keys another build wrote on disk", () => {
    const directory = tempDir();
    const file = writeSettingsFixture(directory, { fleet: { spawn_cap: 3 }, future_section: { on: true } });
    writeSettingsValue(fileSettingsManager(directory, Date.now), "fleet.max_depth", 4);
    const written: unknown = JSON.parse(readFileSync(file, "utf8"));
    expect(written).toMatchObject({ fleet: { max_depth: 4, spawn_cap: 3 }, future_section: { on: true } });
  });
});
