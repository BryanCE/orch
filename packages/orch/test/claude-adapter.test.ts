import { placeHere } from "../src/process-place.ts";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { rmSync, mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { afterAll, afterEach, beforeEach, describe, expect, test } from "bun:test";
import { recordAgentStatus } from "../src/presence/store.ts";
import { upsertRun } from "../src/store/run-rows.ts";
import { seedAgent } from "./helpers/agent.ts";
import { testDaemonServices } from "./helpers/services.ts";
import type { OrchDir } from "../src/types/core.ts";
import type { ModelCatalogue } from "../src/types/adapter.ts";
import type { ThinkingLevel } from "../src/types/policy.ts";
// Imported FIRST on purpose, and for its evaluation order alone: reaching
// adapters/claude.ts as the ENTRY point makes it the head of the pre-existing
// config.ts -> runtime.ts -> adapters/registry.ts -> claude.ts import cycle, and
// registry.ts then reads `claudeAdapter` inside its own TDZ. Entering at the
// registry evaluates claude.ts as one of its dependencies instead.
import "../src/adapters/registry.ts";
import { claudeAdapter, diagnoseClaudeShim } from "../src/adapters/claude.ts";
import { removeTempDir, tempOrchDir } from "../test/helpers/tempdir.ts";
import { writeSettingsFixture, writeClaudeGlobalSettings } from "./helpers/settings.ts";
import { claudeSettingsPath, claudePluginDir, claudeUserSettingsPath, claudeMarketplaceDir, CLAUDE_MOD_FILE } from "../src/adapters/claude-plugin.ts";
import { CLAUDE_HOOK_EVENTS, claudeHooksSettingsPath } from "../src/adapters/claude-hooks.ts";
import { z } from "zod";
import * as fs from "node:fs";
import * as path from "node:path";
import { testLaunch } from "./helpers/launch.ts";
import { settingsFromFile } from "../src/settings/read.ts";
import { SETTINGS_FILE_SCHEMA, SETTINGS_SCHEMA } from "../src/settings/schema.ts";
import { recordingLogger } from "./helpers/logger.ts";
import { TEST_HERE } from "./helpers/host.ts";

const orchDir: OrchDir = tempOrchDir("orch-claude-adapter-");
writeSettingsFixture(orchDir, { daemon: { report_timeout_ms: 2000 } });
const previousOrchDir = process.env.ORCH_DIR;
const previousAgentKey = process.env[LAUNCH_ENV];
writeClaudeGlobalSettings(orchDir);

function agentDir(key: string): string {
  const directory = join(orchDir, "agents", key);
  mkdirSync(directory, { recursive: true });
  return directory;
}

function restoreEnvironment(): void {
  if (previousOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = previousOrchDir;
  if (previousAgentKey === undefined) delete process.env[LAUNCH_ENV];
  else process.env[LAUNCH_ENV] = previousAgentKey;
}

beforeEach(() => {
  process.env.ORCH_DIR = orchDir;
  // Hook launches state identity explicitly; the adapter test session has none.
  delete process.env[LAUNCH_ENV];
});

afterEach(() => {
  rmSync(join(orchDir, "agents"), { recursive: true, force: true });
  restoreEnvironment();
});

afterAll(() => {
  removeTempDir(orchDir);
  restoreEnvironment();
});

describe("Claude adapter", () => {
  test("declares its identity, and composes only the roles it fully implements", () => {
    expect(claudeAdapter.id).toBe("claude");
    expect(claudeAdapter.sessionView).not.toBeNull();
    expect(claudeAdapter.extensions.map((extension) => extension.id)).toEqual(["mod", "hooks"]);
    const [mod, hooks] = claudeAdapter.extensions;
    expect(mod.bridge?.asks).toBe("turn");
    for (const action of ["dispatch", "message", "answer"] as const) expect(mod.bridge?.takes).toContain(action);
    expect(mod.hooks).toBeNull();
    expect(hooks?.bridge).toBeNull();
    expect(hooks?.hooks?.reports).toEqual(["start", "prompt"]);
    expect(claudeAdapter.modelControl).toBeNull();
    // A reset is `/clear`; Claude has no in-session reload or restart.
    expect(claudeAdapter.lifecycleControl?.lifecycleCmd("reset")).toEqual({ text: "/clear" });
    expect(claudeAdapter.lifecycleControl?.lifecycleCmd("reload")).toBeUndefined();
    expect(claudeAdapter.lifecycleControl?.lifecycleCmd("restart")).toBeUndefined();
  });

  test("lists the models Claude Code reports in its initialize control response", () => {
    const initialize = JSON.stringify({ type: "control_response", response: { subtype: "success", request_id: "models", response: { models: [
      { value: "opus", resolvedModel: "claude-opus-5-5", displayName: "Opus 5.5" },
      { value: "claude-opus-5", displayName: "Opus 5" },
      { value: "haiku" },
      { displayName: "no value" },
    ] } } });
    const asked: { bin: string; argv: readonly string[]; stdin?: string }[] = [];
    const catalogue: ModelCatalogue = {
      ...testDaemonServices({ orchDir }).models,
      read: (bin, argv, stdin) => { asked.push({ bin, argv, stdin }); return `{"type":"system"}\n${initialize}\n`; },
    };
    expect(claudeAdapter.models.listModels(catalogue)).toEqual([
      { spec: "opus", label: "Opus 5.5", resolved: "claude-opus-5-5" },
      { spec: "claude-opus-5", label: "Opus 5" },
      { spec: "haiku" },
    ]);
    expect(asked[0]?.bin).toBe("claude");
    expect(JSON.parse(asked[0]?.stdin ?? "")).toMatchObject({ type: "control_request", request: { subtype: "initialize" } });
    expect(claudeAdapter.models.listModels({ ...catalogue, read: () => "" })).toEqual([]);
  });

  test("builds the interactive Claude launch command", () => {
    expect(claudeAdapter.interactiveArgv({}).join(" ")).toBe("claude");
  });

  test("loads no MCP server unless the worker policy inherits MCP", () => {
    const policy = { inheritMcp: false, inheritSkills: true, builtinTools: true, allowTools: [], compactAtTokens: {}, readOnly: null };
    expect(claudeAdapter.interactiveArgv({ workers: { ...policy, inheritMcp: false } })).toEqual(["claude", "--strict-mcp-config"]);
    expect(claudeAdapter.headlessCmd("reply", { workers: { ...policy, inheritMcp: false } })).toEqual(["claude", "-p", "--strict-mcp-config", "reply"]);
    expect(claudeAdapter.interactiveArgv({ workers: { ...policy, inheritMcp: true } })).toEqual(["claude"]);
    expect(claudeAdapter.headlessCmd("reply", { workers: { ...policy, inheritMcp: true } })).toEqual(["claude", "-p", "reply"]);
  });

  test("a worker that does not inherit skills launches without the Skill tool, and the prompt stays last", () => {
    const policy = { inheritMcp: true, inheritSkills: false, builtinTools: true, allowTools: [], compactAtTokens: {}, readOnly: null };
    expect(claudeAdapter.headlessCmd("reply", { workers: policy })).toEqual(["claude", "-p", "--disallowedTools=Skill", "reply"]);
    expect(claudeAdapter.interactiveArgv({ workers: { ...policy, inheritSkills: true } })).toEqual(["claude"]);
  });

  test("a read-only worker launches with only the tools that read, and the two that write when it has an output directory", () => {
    const policy = { inheritMcp: false, inheritSkills: true, builtinTools: true, allowTools: [], compactAtTokens: {} };
    const reader = { ...policy, readOnly: { out: null } };
    const reporter = { ...policy, readOnly: { out: "/repo/out" } };
    expect(claudeAdapter.interactiveArgv({ workers: reader })).toEqual(["claude", "--strict-mcp-config", "--tools", "Read,Grep,Glob"]);
    expect(claudeAdapter.interactiveArgv({ workers: reporter })).toEqual(["claude", "--strict-mcp-config", "--tools", "Read,Grep,Glob,Edit,Write"]);
    expect(claudeAdapter.headlessCmd("reply", { workers: reporter })).toEqual(["claude", "-p", "--strict-mcp-config", "--tools", "Read,Grep,Glob,Edit,Write", "reply"]);
  });

  test.each([
    { thinking: "off", effort: "low" },
    { thinking: "minimal", effort: "low" },
    { thinking: "low", effort: "low" },
    { thinking: "medium", effort: "medium" },
    { thinking: "high", effort: "high" },
    { thinking: "xhigh", effort: "xhigh" },
    { thinking: "max", effort: "max" },
    { thinking: undefined, effort: undefined },
  ] satisfies { thinking: ThinkingLevel | undefined; effort: string | undefined }[])("launches with effort for $thinking", ({ thinking, effort }) => {
    const effortArgv = effort === undefined ? [] : ["--effort", effort];
    const settingsArgv = ["--settings", claudeSettingsPath(orchDir), "--plugin-dir", claudePluginDir(orchDir)];
    expect(claudeAdapter.interactiveArgv({ orchDir, model: "opus", thinking })).toEqual(["claude", "--model", "opus", ...settingsArgv, ...effortArgv]);
    expect(claudeAdapter.headlessCmd("reply", { orchDir, model: "opus", thinking })).toEqual(["claude", "-p", ...settingsArgv, ...effortArgv, "--model", "opus", "reply"]);
  });

  test("ignores running-session effort changes", () => {
    expect(claudeAdapter.thinking.set("high")).toBeUndefined();
    expect(claudeAdapter.modelControl).toBeNull();
  });

  test("loads orch-owned settings in interactive and headless launches", () => {
    const settingsPath = claudeSettingsPath(orchDir);
    expect(claudeAdapter.interactiveArgv({ orchDir })).toEqual(["claude", "--settings", settingsPath, "--plugin-dir", claudePluginDir(orchDir)]);
    expect(claudeAdapter.headlessCmd("reply", { orchDir })).toEqual(["claude", "-p", "--settings", settingsPath, "--plugin-dir", claudePluginDir(orchDir), "reply"]);
  });

  test("pins headless print mode to the mod-driven presence path", () => {
    expect(claudeAdapter.headlessCmd("reply", {})).toEqual(["claude", "-p", "reply"]);
  });

  test("detects state from a live presence status", () => {
    const key = "claudestt1";
    seedAgent(key, { adapter: "claude" }, orchDir);
    recordAgentStatus(TEST_HERE, orchDir, placeHere(TEST_HERE, orchDir, key), { state: "working" }, Date.now());
    expect(claudeAdapter.detectState({ key }, TEST_HERE, orchDir)).toBe("working");
  });

  test("extracts results before transcript and native output", () => {
    const key = "claudersl1";
    seedAgent(key, { adapter: "claude" }, orchDir);
    recordAgentStatus(TEST_HERE, orchDir, placeHere(TEST_HERE, orchDir, key), { state: "working" }, Date.now());
    upsertRun(orchDir, { dispatchId: "claude-result", agentKey: key, state: "done", startedAt: Date.now(), result: "result text" });
    const transcript = join(agentDir(key), "transcript.jsonl");
    writeFileSync(transcript, `${JSON.stringify({ role: "assistant", content: [{ type: "text", text: "transcript text" }] })}\n`);

    expect(claudeAdapter.extractResult({ key, sessionPath: transcript, output: "native text" }, TEST_HERE, orchDir)).toBe("result text");
    upsertRun(orchDir, { dispatchId: "claude-result", agentKey: key, state: "done", startedAt: Date.now(), result: null });
    expect(claudeAdapter.extractResult({ key, sessionPath: transcript, output: "native text" }, TEST_HERE, orchDir)).toBe("transcript text");
  });

  test("reads the final assistant text from a Stop-hook transcript", () => {
    const key = "claudesvw1";
    const transcript = join(agentDir(key), "stop-hook-session.jsonl");
    writeFileSync(transcript, [
      JSON.stringify({ type: "assistant", message: { role: "assistant", content: [{ type: "text", text: "Earlier answer" }] } }),
      "not-json hook noise",
      JSON.stringify({ type: "assistant", message: { role: "assistant", content: [{ type: "text", text: "Final answer" }] } }),
    ].join("\n") + "\n");

    expect(claudeAdapter.extractResult({ key, sessionPath: transcript }, TEST_HERE, orchDir)).toBe("Final answer");
    expect(claudeAdapter.readSessionView?.({ sessionPath: transcript })).toEqual({ lastText: "Final answer" });
  });

  test("a launch without the plugin module requires setup", () => {
    const dir = tempOrchDir("orch-claude-missing-plugin-");
    try {
      writeClaudeGlobalSettings(dir);
      fs.rmSync(join(claudePluginDir(dir), CLAUDE_MOD_FILE));
      for (const launch of [
        () => claudeAdapter.interactiveArgv({ orchDir: dir }),
        () => claudeAdapter.headlessCmd("reply", { orchDir: dir }),
      ]) expect(launch).toThrow(/run orch setup$/);
    } finally {
      removeTempDir(dir);
    }
  });
});


describe("worker settings snapshots", () => {
  const base = testLaunch().workers;
  const withMcp = (inheritMcp: boolean) => ({ ...base, inheritMcp });
  const install = { model: "x" };
  let dir: OrchDir;
  function settingsFileOf(argv: readonly string[]): string {
    const index = argv.indexOf("--settings");
    const file = index < 0 ? undefined : argv[index + 1];
    if (!file) throw new Error("missing --settings file");
    return file;
  }
  function writeGlobal(value: unknown = install): void {
    const file = claudeSettingsPath(dir);
    writeClaudeGlobalSettings(dir);
    fs.writeFileSync(file, JSON.stringify(value));
  }
  const snapshotSchema = z.object({ model: z.string().optional(), hooks: z.never().optional(), env: z.record(z.string(), z.string()).optional(), enabledPlugins: z.record(z.string(), z.boolean()).optional() });
  const readSnapshot = (file: string) => snapshotSchema.parse(JSON.parse(fs.readFileSync(file, "utf8")));
  const digest = /settings\.[0-9a-f]{64}\.json$/;
  beforeEach(() => { dir = tempOrchDir("orch-claude-workers-"); });
  afterEach(() => { removeTempDir(dir); });

  test("policies that differ get two files, each with the install's keys", () => {
    writeGlobal();
    const a = settingsFileOf(claudeAdapter.interactiveArgv({ orchDir: dir, workers: withMcp(false) }));
    const b = settingsFileOf(claudeAdapter.interactiveArgv({ orchDir: dir, workers: withMcp(true) }));
    expect(a).not.toBe(b);
    for (const file of [a, b]) {
      const data = readSnapshot(file);
      expect(data.model).toBe("x");
      expect(data.enabledPlugins?.["orch@orch"]).toBe(false);
      expect(data).not.toHaveProperty("hooks");
      expect(file).toMatch(digest);
      expect(path.dirname(file)).toBe(path.dirname(claudeSettingsPath(dir)));
    }
  });
  test("equal policies share a file; a changed install file gives a new one and leaves the old", () => {
    writeGlobal();
    const launch = () => settingsFileOf(claudeAdapter.interactiveArgv({ orchDir: dir, workers: withMcp(false) }));
    const first = launch();
    const text = fs.readFileSync(first, "utf8");
    expect(launch()).toBe(first);
    writeGlobal({ ...install, model: "y" });
    expect(launch()).not.toBe(first);
    expect(fs.readFileSync(first, "utf8")).toBe(text);
  });
  test("a read-only policy turns the account's connectors off, an inheriting one does not", () => {
    writeGlobal();
    const read = (inheritMcp: boolean) => readSnapshot(settingsFileOf(claudeAdapter.interactiveArgv({ orchDir: dir, workers: { ...base, inheritMcp } })));
    expect(read(false).env?.ENABLE_CLAUDEAI_MCP_SERVERS).toBe("false");
    expect(read(true).env?.ENABLE_CLAUDEAI_MCP_SERVERS).toBeUndefined();
  });
  test("a launch never changes the install file", () => {
    writeGlobal();
    const before = fs.readFileSync(claudeSettingsPath(dir), "utf8");
    for (const inheritMcp of [false, true]) claudeAdapter.interactiveArgv({ orchDir: dir, workers: withMcp(inheritMcp) });
    expect(fs.readFileSync(claudeSettingsPath(dir), "utf8")).toBe(before);
  });
  test("a launch refuses a bad install file", () => {
    const launch = () => claudeAdapter.interactiveArgv({ orchDir: dir, workers: base });
    expect(launch).toThrow("run orch setup");
    writeGlobal({});
    expect(launch).not.toThrow();
    fs.writeFileSync(claudeSettingsPath(dir), "{not json");
    expect(launch).toThrow("fix the JSON by hand");
    fs.rmSync(claudeSettingsPath(dir));
    fs.mkdirSync(claudeSettingsPath(dir));
    expect(launch).toThrow("fix the JSON by hand");
  });
  test("headless and resume launches pass a worker file too", () => {
    writeGlobal();
    expect(settingsFileOf(claudeAdapter.headlessCmd("reply", { orchDir: dir, workers: base }))).toMatch(digest);
    if (claudeAdapter.resume) expect(settingsFileOf(claudeAdapter.resume.argv({ orchDir: dir, workers: base, key: "k" }, "s1"))).toMatch(digest);
  });
  test("an argv with no orchDir writes nothing", () => {
    writeGlobal();
    expect(claudeAdapter.interactiveArgv({ workers: base })).not.toContain("--settings");
    expect(fs.readdirSync(path.dirname(claudeSettingsPath(dir))).sort()).toEqual(["plugin", "settings.json"]);
  });
  test("a second publish of the same snapshot succeeds and leaves no temp file", () => {
    writeGlobal();
    const launch = () => settingsFileOf(claudeAdapter.interactiveArgv({ orchDir: dir, workers: base }));
    const first = launch();
    expect(launch()).toBe(first);
    expect(fs.readdirSync(path.dirname(first)).sort()).toEqual([path.basename(first), "plugin", "settings.json"].sort());
  });
  test("an install enables the user's marketplace copy and disables the worker copy", () => {
    const userFile = claudeUserSettingsPath((name) => process.env[name]);
    const previous = fs.existsSync(userFile) ? fs.readFileSync(userFile, "utf8") : undefined;
    try {
      fs.mkdirSync(path.dirname(userFile), { recursive: true });
      fs.writeFileSync(userFile, JSON.stringify({ model: "opus", enabledPlugins: { "other@extra": true } }));
      const root = join(dir, "package");
      fs.mkdirSync(join(root, "dist", "extensions"), { recursive: true });
      fs.writeFileSync(join(root, "dist", "extensions", "claude-mod.js"), "// mod\n");
      const settings = settingsFromFile("settings.json", SETTINGS_FILE_SCHEMA.parse({ schemaVersion: SETTINGS_SCHEMA, runtime: "node" }));
      const result = diagnoseClaudeShim(root, dir, settings, recordingLogger().logger, (name) => process.env[name]);
      expect(result.fix).toBeDefined();
      result.fix?.apply();
      const user: unknown = JSON.parse(fs.readFileSync(userFile, "utf8"));
      expect(user).toEqual({ model: "opus", enabledPlugins: { "other@extra": true, "orch@orch": true }, extraKnownMarketplaces: { orch: { source: { source: "directory", path: claudeMarketplaceDir(dir) } } } });
      expect(readSnapshot(claudeSettingsPath(dir)).enabledPlugins?.["orch@orch"]).toBe(false);
    } finally {
      if (previous === undefined) fs.rmSync(userFile, { force: true });
      else fs.writeFileSync(userFile, previous);
    }
  });

  test("setup removes hooks and keeps the user's other keys", () => {
    writeGlobal({ ...install, hooks: { Stop: [] } });
    const settings = settingsFromFile("settings.json", SETTINGS_FILE_SCHEMA.parse({ schemaVersion: SETTINGS_SCHEMA, runtime: "node" }));
    claudeAdapter.settingsFile.sync(dir, settings, (name) => process.env[name]);
    const data = readSnapshot(claudeSettingsPath(dir));
    expect(data.model).toBe("x");
    expect(data).not.toHaveProperty("hooks");
  });
  const hooksSchema = z.object({ model: z.string().optional(), hooks: z.record(z.string(), z.unknown()), enabledPlugins: z.record(z.string(), z.boolean()).optional() });
  const readHooksFile = (file: string) => hooksSchema.parse(JSON.parse(fs.readFileSync(file, "utf8")));
  const orchHooks = () => Object.fromEntries(CLAUDE_HOOK_EVENTS.map((event) => [event, []]));

  test("a mod launch loads the plugin and the install file; a hooks launch loads the hooks file and no plugin", () => {
    writeGlobal();
    fs.writeFileSync(claudeHooksSettingsPath(dir), JSON.stringify({ ...install, hooks: orchHooks() }));
    expect(claudeAdapter.interactiveArgv({ orchDir: dir, extension: "mod" })).toEqual(["claude", "--settings", claudeSettingsPath(dir), "--plugin-dir", claudePluginDir(dir)]);
    expect(claudeAdapter.interactiveArgv({ orchDir: dir, extension: "hooks" })).toEqual(["claude", "--settings", claudeHooksSettingsPath(dir)]);
    expect(claudeAdapter.headlessCmd("reply", { orchDir: dir, extension: "hooks" })).toEqual(["claude", "-p", "--settings", claudeHooksSettingsPath(dir), "reply"]);
  });
  test("a hooks launch refuses a hooks file without every orch hook", () => {
    writeGlobal();
    const launch = () => claudeAdapter.interactiveArgv({ orchDir: dir, extension: "hooks" });
    expect(launch).toThrow("run orch setup");
    fs.writeFileSync(claudeHooksSettingsPath(dir), JSON.stringify({ hooks: { Stop: [] } }));
    expect(launch).toThrow("lacks orch's hooks; run orch setup");
  });
  test("a hooks worker snapshot keeps orch's hooks and sits beside the hooks file", () => {
    writeGlobal();
    fs.writeFileSync(claudeHooksSettingsPath(dir), JSON.stringify({ ...install, hooks: orchHooks() }));
    const file = settingsFileOf(claudeAdapter.interactiveArgv({ orchDir: dir, extension: "hooks", workers: base }));
    expect(file).toMatch(/settings\.hooks\.[0-9a-f]{64}\.json$/);
    const data = readHooksFile(file);
    expect(Object.keys(data.hooks).sort()).toEqual([...CLAUDE_HOOK_EVENTS].sort());
    expect(data.model).toBe("x");
    expect(data.enabledPlugins?.["orch@orch"]).toBe(false);
  });
  test("setup writes the hooks file from the install file's keys and orch's hooks", () => {
    writeGlobal();
    const settings = settingsFromFile("settings.json", SETTINGS_FILE_SCHEMA.parse({ schemaVersion: SETTINGS_SCHEMA, runtime: "node" }));
    claudeAdapter.settingsFile.sync(dir, settings, (name) => process.env[name]);
    const data = readHooksFile(claudeHooksSettingsPath(dir));
    expect(data.model).toBe("x");
    expect(Object.keys(data.hooks).sort()).toEqual([...CLAUDE_HOOK_EVENTS].sort());
    expect(readSnapshot(claudeSettingsPath(dir))).not.toHaveProperty("hooks");
  });
  test("setup creates the install file from nothing", () => {
    const settings = settingsFromFile("settings.json", SETTINGS_FILE_SCHEMA.parse({ schemaVersion: SETTINGS_SCHEMA, runtime: "node" }));
    claudeAdapter.settingsFile.sync(dir, settings, (name) => process.env[name]);
    expect(fs.existsSync(claudeSettingsPath(dir))).toBe(true);
    const data = readSnapshot(claudeSettingsPath(dir));
    expect(data).not.toHaveProperty("hooks");
  });
});
