/** Parity of the settings handler: each scenario edits real settings files and records what the
 *  handler serves and pushes. The Go test runs the same scenarios and must record the same. */
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { printCalls, type ParityCall } from "../calls.ts";
import { createSettingsHandler } from "../../../src/settings/handler.ts";
import { fileSettingsManager } from "../../../src/settings/manager.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { SETTINGS_SCHEMA, settingsPath } from "../../../src/settings/schema.ts";
import type { SettingsChange, SettingsHandler } from "../../../src/types/services.ts";

/** How long a scenario waits for a change it caused before it records that none came. */
const CHANGE_WAIT_MS = 5_000;

interface Scene {
  readonly install: string;
  readonly project: string;
  readonly handler: SettingsHandler;
}

function writeJson(file: string, settings: Record<string, unknown>): void {
  mkdirSync(path.dirname(file), { recursive: true });
  writeFileSync(file, `${JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, ...settings }, null, 2)}\n`);
}

function writeInstall(scene: Scene, settings: Record<string, unknown>): void {
  writeJson(settingsPath(orchDirAt(scene.install)), { runtime: "node", ...settings });
}

function writeProject(scene: Scene, settings: Record<string, unknown>): void {
  writeJson(path.join(scene.project, ".orch", "settings.json"), settings);
}

/** The change as a scenario records it: the project directory by its role, not its temp path. */
function changeOf(scene: Scene, change: SettingsChange | null): unknown {
  if (change === null) return null;
  if (change.kind === "install") return { kind: "install" };
  return { kind: "project", directory: change.directory === path.resolve(scene.project) ? "<project>" : change.directory };
}

function nextChange(scene: Scene): Promise<unknown> {
  return new Promise((resolve) => {
    const timer = setTimeout(() => {
      unsubscribe();
      resolve(null);
    }, CHANGE_WAIT_MS);
    const unsubscribe = scene.handler.subscribe((change) => {
      clearTimeout(timer);
      unsubscribe();
      resolve(changeOf(scene, change));
    });
  });
}

async function scenario(fn: string, run: (scene: Scene) => Promise<unknown[]>, install: Record<string, unknown>): Promise<ParityCall> {
  const root = mkdtempSync(path.join(tmpdir(), "orch-parity-handler-"));
  const scene: Scene = { install: path.join(root, "orch"), project: path.join(root, "project"), handler: createSettingsHandler(fileSettingsManager(orchDirAt(path.join(root, "orch"))), () => undefined) };
  mkdirSync(scene.project, { recursive: true });
  writeInstall(scene, install);
  try {
    return { fn, args: [], result: await run(scene) };
  } finally {
    scene.handler.stop();
    rmSync(root, { recursive: true, force: true });
  }
}

const calls: ParityCall[] = [
  await scenario("ProjectEdit", async (scene) => {
    writeProject(scene, { fleet: { max_depth: 3 } });
    const before = scene.handler.forProject(scene.project).settings.fleet.max_depth;
    const changed = nextChange(scene);
    writeProject(scene, { fleet: { max_depth: 5 } });
    return [before, await changed, scene.handler.forProject(scene.project).settings.fleet.max_depth];
  }, { fleet: { max_depth: 2 } }),
  await scenario("ProjectDirectoryAppears", async (scene) => {
    const before = scene.handler.forProject(scene.project).state.kind;
    const changed = nextChange(scene);
    writeProject(scene, { fleet: { max_depth: 4 } });
    return [before, await changed, scene.handler.forProject(scene.project).settings.fleet.max_depth];
  }, { fleet: { max_depth: 2 } }),
  await scenario("InstallEdit", async (scene) => {
    writeProject(scene, { fleet: { max_depth: 3 } });
    scene.handler.followInstall();
    const following = scene.handler.following();
    const before = scene.handler.forProject(scene.project).settings.fleet.max_agents_per_tab;
    const changed = nextChange(scene);
    writeInstall(scene, { fleet: { max_depth: 2, max_agents_per_tab: 7 } });
    const change = await changed;
    const merged = scene.handler.forProject(scene.project).settings.fleet;
    return [following, before, change, merged.max_agents_per_tab, merged.max_depth];
  }, { fleet: { max_depth: 2, max_agents_per_tab: 4 } }),
  await scenario("MalformedInstallKeepsLastGood", (scene) => {
    writeProject(scene, { fleet: { max_depth: 3 } });
    scene.handler.followInstall();
    const before = [scene.handler.forProject(null).settings.fleet.max_agents_per_tab, scene.handler.forProject(scene.project).settings.fleet.max_depth];
    writeFileSync(settingsPath(orchDirAt(scene.install)), "{not json");
    scene.handler.reload();
    const after = [scene.handler.forProject(null).settings.fleet.max_agents_per_tab, scene.handler.forProject(scene.project).settings.fleet.max_depth];
    return Promise.resolve([before, after]);
  }, { fleet: { max_depth: 2, max_agents_per_tab: 4 } }),
  await scenario("Reload", async (scene) => {
    const changed = nextChange(scene);
    scene.handler.reload();
    return [scene.handler.following(), await changed];
  }, { fleet: { max_depth: 2 } }),
];

printCalls(calls);
