import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { existsSync, mkdirSync, readFileSync, utimesSync, writeFileSync } from "node:fs";
import { join } from "node:path";

import { fileSettingsManager, inMemorySettingsManager, projectViewSettingsManager } from "../src/settings/manager.ts";
import { SETTINGS_DEFAULTS, SETTINGS_SCHEMA, settingsPath } from "../src/settings/schema.ts";
import { settingsFixtureText, writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";

const tempDirs: OrchDir[] = [];

function tempDir(): OrchDir {
  const dir = tempOrchDir("orch-settings-manager-");
  tempDirs.push(dir);
  return dir;
}

afterEach(() => {
  for (const dir of tempDirs.splice(0)) removeTempDir(dir);
});

describe("settings manager", () => {
  test("currentOrNull returns null and current reports an absent file", () => {
    const manager = inMemorySettingsManager(null, settingsPath(tempDir()));

    expect(manager.currentOrNull()).toBeNull();
    expect(() => manager.current()).toThrow(/does not exist.*orch setup/s);
    expect(() => manager.current()).toThrow(manager.file);
  });

  test("parses valid fixture text", () => {
    const manager = inMemorySettingsManager(settingsFixtureText({ defaults: { adapter: "pi" } }), settingsPath(tempDir()));

    const settings = manager.current();
    expect(settings.runtime).toBe("node");
    expect(settings.enabled.adapters).toEqual(["pi"]);
  });

  test("holds one parsed object until reload", () => {
    const manager = inMemorySettingsManager(settingsFixtureText(), settingsPath(tempDir()));

    expect(manager.current()).toBe(manager.current());
  });

  test("does not cache malformed text as a value", () => {
    const manager = inMemorySettingsManager("{not json", settingsPath(tempDir()));

    expect(() => manager.currentOrNull()).toThrow(/expected valid JSON/);
    expect(() => manager.currentOrNull()).toThrow(/expected valid JSON/);
  });

  test("reloads file settings after the file changes", () => {
    const dir = tempDir();
    writeSettingsFixture(dir, { defaults: { adapter: "pi" } });
    const manager = fileSettingsManager(dir, Date.now);

    expect(manager.current().defaults.adapter).toBe("pi");
    writeSettingsFixture(dir, { defaults: { adapter: "claude" } });
    expect(manager.current().defaults.adapter).toBe("pi");
    expect(manager.reload()?.defaults.adapter).toBe("claude");
    expect(manager.current().defaults.adapter).toBe("claude");
  });

  test("a reload that meets a malformed file throws and keeps the value held before", () => {
    const dir = tempDir();
    writeSettingsFixture(dir, { defaults: { adapter: "pi" } });
    const manager = fileSettingsManager(dir, Date.now);

    expect(manager.current().defaults.adapter).toBe("pi");
    writeFileSync(settingsPath(dir), "{not json");
    expect(() => manager.reload()).toThrow(/expected valid JSON/);
    expect(manager.current().defaults.adapter).toBe("pi");
  });

  test("effective sees an update on the next read", () => {
    const manager = inMemorySettingsManager(settingsFixtureText({ fleet: { max_depth: 3 } }), settingsPath(tempDir()));

    expect(manager.effective().fleet.max_depth).toBe(3);
    manager.update(() => settingsFixtureText({ fleet: { max_depth: 5 } }));
    expect(manager.effective().fleet.max_depth).toBe(5);
  });

  test("effective keeps the last good value when the file becomes malformed", () => {
    const manager = inMemorySettingsManager(settingsFixtureText({ fleet: { max_depth: 3 } }), settingsPath(tempDir()));

    expect(manager.effective().fleet.max_depth).toBe(3);
    manager.update(() => "{not json");
    expect(manager.effective().fleet.max_depth).toBe(3);
    expect(() => manager.currentOrNull()).toThrow(/expected valid JSON/);
  });

  test("effective of a malformed first read is the defaults", () => {
    const manager = inMemorySettingsManager("{not json", settingsPath(tempDir()));

    expect(manager.effective().fleet.max_depth).toBe(SETTINGS_DEFAULTS.fleet.max_depth);
  });

  test("a project view holds its merged settings until reload", () => {
    const dir = tempDir();
    const project = tempDir();
    writeSettingsFixture(dir, { fleet: { max_depth: 2 } });
    const writeProject = (depth: number): void => {
      mkdirSync(join(project, ".orch"), { recursive: true });
      writeFileSync(join(project, ".orch", "settings.json"), JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, fleet: { max_depth: depth } }));
    };
    writeProject(3);
    const view = projectViewSettingsManager(project, fileSettingsManager(dir, Date.now));

    expect(view.current().fleet.max_depth).toBe(3);
    writeProject(5);
    expect(view.current().fleet.max_depth).toBe(3);
    expect(view.reload()?.fleet.max_depth).toBe(5);
  });

  describe("update", () => {
    test("file manager lands text and current reflects it without reload", () => {
      const dir = tempDir();
      writeSettingsFixture(dir);
      const manager = fileSettingsManager(dir, Date.now);

      manager.update((current) => {
        if (current === null) throw new Error("settings file is absent");
        return current.replace('"runtime": "node"', '"runtime": "bun"');
      });

      expect(manager.current().runtime).toBe("bun");
    });

    test("in-memory manager lands text and current reflects it", () => {
      const manager = inMemorySettingsManager(settingsFixtureText(), settingsPath(tempDir()));

      manager.update((current) => {
        if (current === null) throw new Error("settings file is absent");
        return current.replace('"runtime": "node"', '"runtime": "bun"');
      });

      expect(manager.current().runtime).toBe("bun");
    });

    test("removes a stale lock before updating", () => {
      const dir = tempDir();
      writeSettingsFixture(dir, { lock: { stale_ms: 10_000 } });
      const manager = fileSettingsManager(dir, Date.now);
      const lockFile = `${settingsPath(dir)}.lock`;
      writeFileSync(lockFile, "stale");
      const staleAt = new Date(Date.now() - 60_000);
      utimesSync(lockFile, staleAt, staleAt);

      manager.update((current) => {
        if (current === null) throw new Error("settings file is absent");
        return current.replace('"runtime": "node"', '"runtime": "bun"');
      });

      expect(manager.current().runtime).toBe("bun");
      expect(existsSync(lockFile)).toBe(false);
    });

    test("refuses a held lock and leaves settings and lock untouched", () => {
      const dir = tempDir();
      writeSettingsFixture(dir, { lock: { retries: 2, interval_ms: 1, stale_ms: 60_000 } });
      const manager = fileSettingsManager(dir, Date.now);
      const lockFile = `${settingsPath(dir)}.lock`;
      writeFileSync(lockFile, "held");
      const before = readFileSync(settingsPath(dir), "utf8");

      expect(() => manager.update((current) => {
        if (current === null) throw new Error("settings file is absent");
        return current.replace('"runtime": "node"', '"runtime": "bun"');
      })).toThrow(/locked by another orch process/);

      expect(readFileSync(settingsPath(dir), "utf8")).toBe(before);
      expect(existsSync(lockFile)).toBe(true);
    });
  });
});
