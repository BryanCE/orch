import { afterEach, describe, expect, test } from "bun:test";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { createSettingsHandler } from "../src/settings/handler.ts";
import { fileSettingsManager } from "../src/settings/manager.ts";
import type { SettingsChange, SettingsHandler } from "../src/types/services.ts";
import type { OrchDir } from "../src/types/core.ts";
import { tempOrchDir as makeTempOrchDir, removeTempDir } from "./helpers/tempdir.ts";
import { writeProjectSettingsFixture, writeSettingsFixture } from "./helpers/settings.ts";

const orchDirs: OrchDir[] = [];
const projects: string[] = [];
const handlers: SettingsHandler[] = [];

function orchDir(): OrchDir {
  const directory = makeTempOrchDir("orch-settings-handler-");
  orchDirs.push(directory);
  return directory;
}

function projectDir(): string {
  const directory = mkdtempSync(path.join(tmpdir(), "orch-settings-project-"));
  projects.push(directory);
  return directory;
}

/** The next change the handler pushes, or null when none comes within `waitMs`. */
function nextChange(handler: SettingsHandler, waitMs = 2_000): Promise<SettingsChange | null> {
  return new Promise((resolve) => {
    const timer = setTimeout(() => { unsubscribe(); resolve(null); }, waitMs);
    const unsubscribe = handler.subscribe((change) => {
      clearTimeout(timer);
      unsubscribe();
      resolve(change);
    });
  });
}

function handlerOver(directory: OrchDir): SettingsHandler {
  const handler = createSettingsHandler(fileSettingsManager(directory), () => undefined);
  handlers.push(handler);
  return handler;
}

afterEach(() => {
  while (handlers.length > 0) handlers.pop()?.stop();
  while (orchDirs.length > 0) {
    const directory = orchDirs.pop();
    if (directory !== undefined) removeTempDir(directory);
  }
  while (projects.length > 0) {
    const directory = projects.pop();
    if (directory !== undefined) rmSync(directory, { recursive: true, force: true });
  }
});

describe("createSettingsHandler", () => {
  test("serves a project's settings from held state and pushes an edit to the project file", async () => {
    const install = orchDir();
    writeSettingsFixture(install, { fleet: { max_depth: 2 } });
    const project = projectDir();
    writeProjectSettingsFixture(project, { fleet: { max_depth: 3 } });
    const handler = handlerOver(install);
    expect(handler.forProject(project).settings.fleet.max_depth).toBe(3);

    const changed = nextChange(handler);
    writeProjectSettingsFixture(project, { fleet: { max_depth: 5 } });
    expect(await changed).toEqual({ kind: "project", directory: path.resolve(project) });
    expect(handler.forProject(project).settings.fleet.max_depth).toBe(5);
  });

  test("follows a project file whose directory does not exist yet", async () => {
    const install = orchDir();
    writeSettingsFixture(install, { fleet: { max_depth: 2 } });
    const project = projectDir();
    const handler = handlerOver(install);
    expect(handler.forProject(project).state.kind).toBe("none");

    const changed = nextChange(handler);
    writeProjectSettingsFixture(project, { fleet: { max_depth: 4 } });
    expect(await changed).toEqual({ kind: "project", directory: path.resolve(project) });
    expect(handler.forProject(project).settings.fleet.max_depth).toBe(4);
  });

  test("an install edit pushes an install change and re-merges every project over it", async () => {
    const install = orchDir();
    writeSettingsFixture(install, { fleet: { max_depth: 2, max_agents_per_tab: 4 } });
    const project = projectDir();
    writeProjectSettingsFixture(project, { fleet: { max_depth: 3 } });
    const handler = handlerOver(install);
    handler.followInstall();
    expect(handler.following()).toBe(true);
    expect(handler.forProject(project).settings.fleet.max_agents_per_tab).toBe(4);

    const changed = nextChange(handler);
    writeSettingsFixture(install, { fleet: { max_depth: 2, max_agents_per_tab: 7 } });
    expect(await changed).toEqual({ kind: "install" });
    const merged = handler.forProject(project).settings.fleet;
    expect(merged.max_agents_per_tab).toBe(7);
    expect(merged.max_depth).toBe(3);
  });

  test("reload pushes an install change without an edit", async () => {
    const install = orchDir();
    writeSettingsFixture(install, { fleet: { max_depth: 2 } });
    const handler = handlerOver(install);
    const changed = nextChange(handler);
    handler.reload();
    expect(await changed).toEqual({ kind: "install" });
  });

  test("stop ends every watch and every subscription", async () => {
    const install = orchDir();
    writeSettingsFixture(install, { fleet: { max_depth: 2 } });
    const project = projectDir();
    writeProjectSettingsFixture(project, { fleet: { max_depth: 3 } });
    const handler = handlerOver(install);
    handler.followInstall();
    handler.forProject(project);
    const changes: SettingsChange[] = [];
    handler.subscribe((change) => changes.push(change));
    handler.stop();
    expect(handler.following()).toBe(false);
    writeProjectSettingsFixture(project, { fleet: { max_depth: 6 } });
    writeSettingsFixture(install, { fleet: { max_depth: 6 } });
    expect(await nextChange(handler, 300)).toBeNull();
    expect(changes).toEqual([]);
  });
});
