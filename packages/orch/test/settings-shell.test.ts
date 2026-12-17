import { projectSettingsStorage } from "../src/settings/storage.ts";
import type { OrchDir } from "../src/types/core.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { readFileSync } from "node:fs";
import { PassThrough } from "node:stream";

import { join } from "node:path";
import { fileSettingsManager, projectSettingsManager } from "../src/settings/manager.ts";
import { settingsEditorMode } from "../src/commands/settings.ts";
import { SETTINGS_REGISTRY, writeRegisteredSetting } from "../src/settings/registry.ts";
import { editorReducer } from "../src/settings/editor.ts";
import { loadEntries, localRefusal, openSession, resetFocused, screenOf, toggleAgentWritable, writeCommitted, type SaveMode, type Session, type SettingsLayers } from "../src/settings/shell/state.ts";
import type { BrowsingState } from "../src/types/settings.ts";
import type { SettingsManager } from "../src/types/services.ts";
import { writeProjectSettingsFixture, writeSettingsFixture } from "./helpers/settings.ts";
import { GRANT_SIGNER_KEY, SIGNER_FIXED, type SignerRow } from "../src/settings/shell/signer-row.ts";

const writeNow = (write: () => void): Promise<void> => { write(); return Promise.resolve(); };

const dirs: OrchDir[] = [];

function tempDir(prefix: string): OrchDir {
  const directory = tempOrchDir(prefix);
  dirs.push(directory);
  return directory;
}

afterEach(() => {
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

function sessionOver(layers: SettingsLayers, save: SaveMode = { kind: "global" }): Session {
  return openSession(layers, save, { input: new PassThrough(), output: new PassThrough() });
}

function focusOn(session: Session, key: string): void {
  session.state = { ...session.state, focusedIndex: session.state.settings.findIndex((entry) => entry.spec.key === key) };
}

/** Open the focused row and commit `value` through the reducer. */
function committedEdit(session: Session, value: unknown): BrowsingState {
  const opened = editorReducer(session.state, { type: "open" });
  if (opened.mode !== "editing") throw new Error("the focused row did not open");
  const committed = editorReducer(opened, { type: "commit", value });
  if (committed.mode !== "browsing") throw new Error("the reducer refused the value");
  return committed;
}

/** A global file, a project with `local` as its local file, and the two managers. */
function layered(globalValues: Record<string, unknown>, local: Record<string, unknown> | null): { global: SettingsManager; project: SettingsManager; signer: null; save: (write: () => void) => Promise<void>; prompts: SettingsLayers["prompts"] } {
  const directory = tempDir("orch-settings-shell-");
  const project = tempDir("orch-settings-project-");
  writeSettingsFixture(directory, globalValues);
  if (local !== null) writeProjectSettingsFixture(project, local);
  const global = fileSettingsManager(directory, Date.now);
  return { global, project: projectSettingsManager(project, global, (file) => projectSettingsStorage(file, Date.now)), signer: null, save: writeNow, prompts: (): Promise<never> => Promise.reject(new Error("prompts are orchd's")) };
}

describe("one editor, two files", () => {
  test("both editors show the same rows, and a local value names the global value it replaces", () => {
    const layers = layered({ workers: { verify_commands: ["go vet"] } }, { workers: { verify_commands: ["bunx oxlint"] } });
    const global = sessionOver(layers);
    const local = sessionOver(layers, { kind: "local", local: layers.project });
    expect(local.state.settings).toEqual(global.state.settings);
    const verify = global.state.settings.find((row) => row.spec.key === "workers.verify_commands");
    expect(verify?.value).toEqual(["bunx oxlint"]);
    expect(verify?.source).toEqual({ kind: "project", overrides: ["go vet"] });
    expect(screenOf(global).editing).toBe("global");
    expect(screenOf(local).editing).toBe("local");
  });

  test("orch settings saves to the global file, and every project without a local value gets it", async () => {
    const layers = layered({}, null);
    const session = sessionOver(layers);
    focusOn(session, "council.rounds");

    await writeCommitted(session, committedEdit(session, 5), "council.rounds", (name) => process.env[name]);

    expect(session.status).toBe(`council.rounds saved to global ${layers.global.file}`);
    expect(layers.global.current().council.rounds).toBe(5);
    expect(projectSettingsManager(tempDir("orch-settings-project-"), layers.global, (file) => projectSettingsStorage(file, Date.now)).current().council.rounds).toBe(5);
  });

  test("a global save under a local value says the local value still applies", async () => {
    const layers = layered({ council: { rounds: 4 } }, { council: { rounds: 2 } });
    const session = sessionOver(layers);
    focusOn(session, "council.rounds");

    await writeCommitted(session, committedEdit(session, 6), "council.rounds", (name) => process.env[name]);

    expect(layers.global.current().council.rounds).toBe(6);
    expect(session.status).toContain("The local value still applies here");
    expect(session.state.settings[session.state.focusedIndex]?.value).toBe(2);
  });

  test("orch settings --local saves and clears in the local file and leaves the global file alone", async () => {
    const layers = layered({ council: { rounds: 4 } }, null);
    const session = sessionOver(layers, { kind: "local", local: layers.project });
    focusOn(session, "council.rounds");

    await writeCommitted(session, committedEdit(session, 2), "council.rounds", (name) => process.env[name]);
    expect(session.status).toBe(`council.rounds saved to local ${layers.project.file}`);
    expect(layers.project.current().council.rounds).toBe(2);
    expect(layers.global.current().council.rounds).toBe(4);

    await resetFocused(session, (name) => process.env[name]);
    expect(session.status).toBe("council.rounds: local value cleared, the global value applies");
    expect(session.state.settings[session.state.focusedIndex]?.source).toEqual({ kind: "global" });
    expect(layers.global.current().council.rounds).toBe(4);
  });

  test("orch settings --local refuses a global-only key", async () => {
    const layers = layered({}, null);
    const session = sessionOver(layers, { kind: "local", local: layers.project });
    focusOn(session, "daemon.tcp_port");
    const row = session.state.settings[session.state.focusedIndex];
    if (row === undefined) throw new Error("no daemon.tcp_port row");
    expect(localRefusal(session, row.spec)).toContain("global only");
    await resetFocused(session, (name) => process.env[name]);
    expect(session.status).toContain("global only");
  });

  test("ctrl+d in orch settings clears the global value", async () => {
    const layers = layered({ council: { rounds: 4 } }, null);
    const session = sessionOver(layers);
    focusOn(session, "council.rounds");

    await resetFocused(session, (name) => process.env[name]);

    expect(session.status).toBe("council.rounds: global value cleared, the default applies");
    expect(session.state.settings[session.state.focusedIndex]?.source).toEqual({ kind: "default" });
  });
});

describe("settings shell decisions", () => {
  test("non-TTY takes the print path", () => {
    expect(settingsEditorMode([], false)).toBeNull();
    expect(settingsEditorMode(["--local"], false)).toBeNull();
    expect(settingsEditorMode(["--json"], true)).toBeNull();
    expect(settingsEditorMode(["--local", "--json"], true)).toBeNull();
    expect(settingsEditorMode([], true)).toBe("global");
    expect(settingsEditorMode(["--local"], true)).toBe("local");
  });

  test("registered writes use the registry entry", () => {
    const directory = tempDir("orch-settings-shell-");
    writeSettingsFixture(directory, { defaults: { adapter: "pi", backend: "headless" } });
    writeRegisteredSetting(fileSettingsManager(directory, Date.now), "fleet.max_depth", 4, (name) => process.env[name]);
    expect(fileSettingsManager(directory, Date.now).current().fleet.max_depth).toBe(4);
    const text = readFileSync(join(directory, "settings.json"), "utf8");
    expect(text).toContain('"max_depth": 4');
  });

  test("a committed choice shows its saved value on the next screen", async () => {
    const directory = tempDir("orch-settings-shell-");
    writeSettingsFixture(directory, { mail: { to_spawner: "prompt" } });
    const manager = fileSettingsManager(directory, Date.now);
    const session = sessionOver({ global: manager, project: null, signer: null, save: writeNow, prompts: (): Promise<never> => Promise.reject(new Error("prompts are orchd's")) });
    focusOn(session, "mail.to_spawner");
    await writeCommitted(session, committedEdit(session, "prompt-unless-focused"), "mail.to_spawner", (name) => process.env[name]);

    expect(session.status).toBe(`mail.to_spawner saved to global ${manager.file}`);
    expect(session.state.settings[session.state.focusedIndex]?.value).toBe("prompt-unless-focused");
    expect(manager.current().mail.to_spawner).toBe("prompt-unless-focused");
  });

  test("the a key flips whether an agent may write the focused row", async () => {
    const directory = tempDir("orch-settings-shell-");
    writeSettingsFixture(directory, { defaults: { adapter: "pi", backend: "headless" } });
    const manager = fileSettingsManager(directory, Date.now);
    const session = sessionOver({ global: manager, project: null, signer: null, save: writeNow, prompts: (): Promise<never> => Promise.reject(new Error("prompts are orchd's")) });

    focusOn(session, "fleet.max_depth");
    expect(session.state.settings[session.state.focusedIndex]?.agentWritable).toBe(false);
    await toggleAgentWritable(session, (name) => process.env[name]);
    expect(session.status).toBe(`fleet.max_depth: an agent may write it (global ${manager.file})`);
    expect(session.state.settings[session.state.focusedIndex]?.agentWritable).toBe(true);
    expect(manager.current().agents.writable_settings).toEqual(["workers.verify_commands", "locked_commands.commands", "fleet.max_depth"]);

    await toggleAgentWritable(session, (name) => process.env[name]);
    expect(session.status).toBe(`fleet.max_depth: the human alone writes it (global ${manager.file})`);
    expect(manager.current().agents.writable_settings).toEqual(["workers.verify_commands", "locked_commands.commands"]);

    focusOn(session, "runtime");
    await toggleAgentWritable(session, (name) => process.env[name]);
    expect(session.status).toBe("runtime is read-only; nobody writes it");

    focusOn(session, "agents.writable_settings");
    await toggleAgentWritable(session, (name) => process.env[name]);
    expect(session.status).toBe("agents.writable_settings guards what agents may do: only you write it, and no agent is ever allowed to write it.");
  });

  test("registry exposes writable subcommand entries", () => {
    for (const key of ["defaults.models", "models.allowed", "skills.install", "skills.store", "skills.link", "notify", "defaults.thinking", "defaults.thinking_by_harness"]) {
      expect(SETTINGS_REGISTRY.find((entry) => entry.key === key)?.write, key).toBeDefined();
    }
  });
});

describe("the grant signer row", () => {
  test("the signer shows first among the grants rows, as orchd holds it", () => {
    const directory = tempDir("orch-settings-shell-");
    writeSettingsFixture(directory, {});
    const manager = fileSettingsManager(directory, Date.now);
    const signer: SignerRow = { shown: "tpm", set: () => Promise.resolve("set") };
    const entries = loadEntries({ global: manager, project: null, signer, save: writeNow, prompts: (): Promise<never> => Promise.reject(new Error("prompts are orchd's")) });
    const signerIndex = entries.findIndex((entry) => entry.spec.key === GRANT_SIGNER_KEY);
    const firstOtherGrantIndex = entries.findIndex((entry) => entry.spec.key !== GRANT_SIGNER_KEY && entry.spec.key.startsWith("grants."));
    expect(entries[signerIndex]?.value).toBe("tpm");
    expect(signerIndex).toBe(firstOtherGrantIndex - 1);
  });

  test("with orchd silent, there is no signer row", () => {
    const directory = tempDir("orch-settings-shell-");
    writeSettingsFixture(directory, {});
    const manager = fileSettingsManager(directory, Date.now);
    expect(loadEntries({ global: manager, project: null, signer: null, save: writeNow, prompts: (): Promise<never> => Promise.reject(new Error("prompts are orchd's")) }).some((entry) => entry.spec.key === GRANT_SIGNER_KEY)).toBe(false);
  });

  test("the signer row takes no reset and is never agent-writable", async () => {
    const directory = tempDir("orch-settings-shell-");
    writeSettingsFixture(directory, {});
    const manager = fileSettingsManager(directory, Date.now);
    const signer: SignerRow = { shown: "tpm", set: () => Promise.resolve("set") };
    const session = sessionOver({ global: manager, project: null, signer, save: writeNow, prompts: (): Promise<never> => Promise.reject(new Error("prompts are orchd's")) });
    focusOn(session, GRANT_SIGNER_KEY);
    await resetFocused(session, (name) => process.env[name]);
    expect(session.status).toBe(SIGNER_FIXED);
    await toggleAgentWritable(session, (name) => process.env[name]);
    expect(session.status).toBe(SIGNER_FIXED);
    expect(manager.current().agents.writable_settings).not.toContain(GRANT_SIGNER_KEY);
  });
});
