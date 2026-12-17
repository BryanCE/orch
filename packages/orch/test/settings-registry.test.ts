import type { OrchDir } from "../src/types/core.ts";
import type { SettingSpec } from "../src/types/settings.ts";
import { afterEach, describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";


import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { GLOBAL_ONLY_KEYS, isGlobalOnlyKey, SETTINGS_FILE_SCHEMA, settingsPath } from "../src/settings/schema.ts";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { writeSettingsFullTree } from "../src/settings/write.ts";
import { SETTINGS_REGISTRY, writeRegisteredSetting } from "../src/settings/registry.ts";
import { WRITABLE_SETTINGS_KEY } from "../src/policy/agent-settings.ts";
import { parseSettingValue } from "../src/settings/parse.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";

const dirs: OrchDir[] = [];

function tempDir(): OrchDir {
  const directory = tempOrchDir("orch-settings-registry-");
  dirs.push(directory);
  return directory;
}

afterEach(() => {
  while (dirs.length) removeTempDir(dirs.pop() ?? "");
});

/** The registry entry for a key the test knows exists. */
function registered(key: string): SettingSpec {
  const setting = SETTINGS_REGISTRY.find((entry) => entry.key === key);
  if (setting === undefined) throw new Error(`no registered setting ${key}`);
  return setting;
}

interface SchemaWithShape { readonly shape?: Record<string, unknown> }

interface SchemaWithUnwrap { readonly unwrap: () => unknown }

function hasUnwrap(value: unknown): value is SchemaWithUnwrap {
  return value !== null && typeof value === "object" && "unwrap" in value
    && typeof value.unwrap === "function";
}

function unwrapSchema(value: unknown): unknown {
  let current = value;
  while (hasUnwrap(current)) current = current.unwrap();
  return current;
}

function hasShape(value: unknown): value is SchemaWithShape {
  const schema = unwrapSchema(value);
  if (schema === null || typeof schema !== "object" || !("shape" in schema)) return false;
  const shape = schema.shape;
  return shape === undefined || (shape !== null && typeof shape === "object");
}

function schemaSettingKeys(): string[] {
  const keys: string[] = [];
  // schemaVersion is the file-format stamp, not a user setting and has no OrchSettings value.

  const walk = (rawSchema: unknown, prefix: string): void => {
    const schema = unwrapSchema(rawSchema);
    if (!hasShape(schema)) {
      if (prefix !== "schemaVersion") keys.push(prefix);
      return;
    }
    if (schema.shape === undefined) return;
    for (const [key, child] of Object.entries(schema.shape)) {
      if (key === "schemaVersion") continue;
      const fullKey = prefix ? `${prefix}.${key}` : key;
      if (hasShape(child)) walk(child, fullKey);
      else keys.push(fullKey);
    }
  };
  walk(SETTINGS_FILE_SCHEMA, "");
  return keys;
}

function completeSettings(): Record<string, unknown> {
  return {
    runtime: "node",
    enabled: { adapters: ["pi"], backends: ["headless"] },
    defaults: {
      adapter: "pi",
      backend: "headless",
      models: { pi: "openai/test" },
      thinking: "medium",
      thinking_by_harness: { pi: "low" },
      worktree: true,
    },
    fleet: {
      max_agents_per_pack: 4,
      max_agents_per_tab: 3,
      max_depth: 2,
      max_agents_total: 5,
      max_agents_per_space: { main: 2 },
      worker_peer_tools: true,
      cross_space: true,
    },
    mail: { to_spawner: "events", to_worker: "prompt", to_orch: "events" },
    models: { allowed: { pi: ["openai/test"] } },
    workers: {
      builtin_tools: false,
      allow_tools: ["read"],
    },
    queue: { max_retries: 2 },
    logging: { level: "debug" },
    retention: { ended_agents_days: 1, queue_days: 2, events_days: 3, runs_days: 4, outbox_days: 5, logs_days: 6 },
    timeouts: { wait_ms: 2, adapter_command_ms: 3, notify_ms: 4, spawn_attach_ms: 5, setup_smoke_ms: 17, spawn_attach_poll_ms: 6, lock_wait_ms: 7, reset_ready_ms: 9, reset_poll_ms: 10, daemon_probe_ms: 11, acp_probe_ms: 14, server_ready_ms: 15, session_close_ms: 16, exit_poll_ms: 18, close_exit_ms: 19, abort_gap_ms: 12, machine_ms: 13, daemon_connect_poll_ms: 20, daemon_start_attempt_ms: 21, daemon_probe_floor_ms: 22, daemon_bind_grace_ms: 23, daemon_start_grace_ms: 24, daemon_wedged_exit_ms: 25, daemon_stop_exit_ms: 26 },
    servers: { idle_ms: 30_000, silence_ms: 45_000, reconnect_ms: 1_000, backfill_messages: 50 },
    notify: [{ id: "desktop" }],
    locked_commands: { commands: ["bun test"], applies_to: ["slave"] },
    gated_commands: ["git push"],
    hosts: { local: { dest: "localhost" } },
    spaces: { main: "/tmp/main" },
    daemon: { tcp_port: 3716 },
    tiling: { first_split: "rows" },
    worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
    counts: { tail: 20, peek: 25 },
    council: { directory: ".orch/councils", scale: 10, stop: "rounds", rounds: 3, target_score: 9, patience: 1, context: "keep", models: {} },
    skills: { install: false, store: "/tmp/skills", link: ["/tmp/claude-skills"] },
  };
}

describe("settings registry", () => {
  test("declares every schema setting exactly once", () => {
    const schemaKeys = schemaSettingKeys();
    const registryKeys = SETTINGS_REGISTRY.map((setting) => setting.key);
    expect(registryKeys).toHaveLength(new Set(registryKeys).size);
    expect(registryKeys.slice().sort()).toEqual(schemaKeys.slice().sort());
  });

  test("every registry read resolves against loaded settings", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    const settings = fileSettingsManager(directory, Date.now).current();
    for (const setting of SETTINGS_REGISTRY) {
      expect(setting.read(settings), setting.key).not.toBeUndefined();
    }
  });

  test("fleet help explains what each limit counts", () => {
    for (const key of ["fleet.max_depth", "fleet.max_agents_per_pack", "fleet.max_agents_per_tab", "fleet.max_agents_per_space", "fleet.max_agents_total"]) {
      const setting = SETTINGS_REGISTRY.find((entry) => entry.key === key);
      expect(setting, key).toBeDefined();
      expect(setting?.help.toLowerCase()).toMatch(/agents|levels/);
    }
  });

  test("fleet.max_depth round-trips through the full-tree writer", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    writeSettingsFullTree(fileSettingsManager(directory, Date.now));
    expect(fileSettingsManager(directory, Date.now).current().fleet.max_depth).toBe(2);
  });

  test("fleet.max_depth rejects zero through the registered writer", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    expect(() => writeRegisteredSetting(fileSettingsManager(directory, Date.now), "fleet.max_depth", 0, (name) => process.env[name])).toThrow(/fleet[\s\S]*max_depth/);
  });

  test("fleet.max_depth writes its value to settings.json", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    writeRegisteredSetting(fileSettingsManager(directory, Date.now), "fleet.max_depth", 2, (name) => process.env[name]);
    const raw: unknown = JSON.parse(readFileSync(settingsPath(directory), "utf8"));
    expect(raw).toMatchObject({ fleet: { max_depth: 2 } });
  });

  test("retention.ended_agents_days is an integer that accepts none", () => {
    const setting = registered("retention.ended_agents_days");
    expect(setting.type).toMatchObject({ kind: "number", whole: true, min: 1, none: true });
    expect(parseSettingValue(setting, "none")).toEqual({ ok: true, value: null });
    expect(parseSettingValue(setting, "30")).toEqual({ ok: true, value: 30 });
    expect(parseSettingValue(setting, "forever").ok).toBe(false);
  });

  test("retention.ended_agents_days writes null and reads it back as null", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    writeRegisteredSetting(fileSettingsManager(directory, Date.now), "retention.ended_agents_days", null, (name) => process.env[name]);
    const raw: unknown = JSON.parse(readFileSync(settingsPath(directory), "utf8"));
    expect(raw).toMatchObject({ retention: { ended_agents_days: null } });
    expect(fileSettingsManager(directory, Date.now).current().retention.ended_agents_days).toBeNull();
  });

  test("an integer without none refuses none", () => {
    const setting = registered("retention.queue_days");
    expect(setting.type).toMatchObject({ kind: "number", whole: true, min: 1 });
    expect(setting.type).not.toHaveProperty("none");
    expect(parseSettingValue(setting, "none").ok).toBe(false);
  });

  test("contains no duplicate keys", () => {
    const keys = SETTINGS_REGISTRY.map((setting) => setting.key);
    expect(new Set(keys).size).toBe(keys.length);
  });

  test("agents.writable_settings writes a list of registered keys", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    writeRegisteredSetting(fileSettingsManager(directory, Date.now), WRITABLE_SETTINGS_KEY, ["workers.verify_commands", "fleet.max_depth"], (name) => process.env[name]);
    expect(fileSettingsManager(directory, Date.now).current().agents.writable_settings).toEqual(["workers.verify_commands", "fleet.max_depth"]);
  });

  test("agents.writable_settings refuses an unknown key", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    expect(() => writeRegisteredSetting(fileSettingsManager(directory, Date.now), WRITABLE_SETTINGS_KEY, ["fleet.max_dept"], (name) => process.env[name])).toThrow(/unknown setting "fleet.max_dept"/);
  });

  test("agents.writable_settings refuses a read-only key", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    expect(() => writeRegisteredSetting(fileSettingsManager(directory, Date.now), WRITABLE_SETTINGS_KEY, ["runtime"], (name) => process.env[name])).toThrow(/runtime is read-only/);
  });

  test("the allow list never names a guard setting, itself included", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, completeSettings());
    expect(() => writeRegisteredSetting(fileSettingsManager(directory, Date.now), WRITABLE_SETTINGS_KEY, [WRITABLE_SETTINGS_KEY], (name) => process.env[name])).toThrow(/guards what agents may do/);
    expect(() => writeRegisteredSetting(fileSettingsManager(directory, Date.now), WRITABLE_SETTINGS_KEY, ["gated_commands"], (name) => process.env[name])).toThrow(/gated_commands guards what agents may do/);
  });

  test("the model rows open the model picker and still parse JSON on the CLI", () => {
    for (const key of ["defaults.models", "models.allowed"]) {
      const spec = registered(key);
      expect(spec.type).toEqual({ kind: "models" });
      expect(parseSettingValue(spec, "{\"pi\":[\"openai-codex/gpt-6-luna\"]}").ok).toBe(true);
    }
  });

  test("the council's models open the lineup picker and still parse JSON on the CLI", () => {
    const spec = registered("council.models");
    expect(spec.type).toEqual({ kind: "lineup" });
    expect(parseSettingValue(spec, "{\"pi\":[\"openai-codex/gpt-6-luna\"]}").ok).toBe(true);
  });

  test("the prompt entries row opens the entries editor and still takes text on the CLI", () => {
    const spec = registered("orchs.append_system_prompt");
    expect(spec.type).toEqual({ kind: "prompt" });
    expect(parseSettingValue(spec, "Never pass --model.")).toEqual({ ok: true, value: "Never pass --model." });
  });

  test("a council's stop, target score, patience and context are settings the editor offers", () => {
    expect(registered("council.stop").type).toEqual({ kind: "choice", choices: ["rounds", "score"] });
    expect(registered("council.target_score").type).toEqual({ kind: "number", whole: false, min: 1 });
    expect(registered("council.patience").type).toMatchObject({ kind: "number", whole: true, min: 0 });
    expect(registered("council.context").type).toEqual({ kind: "choice", choices: ["keep", "fresh"] });
    expect(parseSettingValue(registered("council.target_score"), "8.5")).toEqual({ ok: true, value: 8.5 });
    expect(parseSettingValue(registered("council.patience"), "1.5").ok).toBe(false);
  });
});


describe("setting scope", () => {
  test("every global-only key is a registered setting, or a section of registered ones, all of scope global", () => {
    for (const entry of GLOBAL_ONLY_KEYS) {
      const covered = SETTINGS_REGISTRY.filter((spec) => spec.key === entry || spec.key.startsWith(`${entry}.`));
      expect({ entry, count: covered.length > 0 }).toEqual({ entry, count: true });
      for (const spec of covered) expect({ key: spec.key, scope: spec.scope }).toEqual({ key: spec.key, scope: "global" });
    }
  });

  test("every other registered setting has scope project", () => {
    for (const spec of SETTINGS_REGISTRY.filter((entry) => !isGlobalOnlyKey(entry.key))) {
      expect({ key: spec.key, scope: spec.scope }).toEqual({ key: spec.key, scope: "project" });
    }
    expect(registered("workers.verify_commands").scope).toBe("project");
    expect(registered("locked_commands.commands").scope).toBe("project");
    expect(registered("fleet.max_agents_total").scope).toBe("global");
    expect(registered("project.file").scope).toBe("global");
  });
});
