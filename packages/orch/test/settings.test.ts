import type { OrchDir } from "../src/types/core.ts";
import * as fs from "node:fs";
import * as path from "node:path";
import { afterEach, describe, expect, test } from "bun:test";
import { SETTINGS_DEFAULTS, SETTINGS_SCHEMA } from "../src/settings/schema.ts";
import { allowedModelPatterns, declaredRuntime, reapUnreadableSettings, resolveSetting, resolveWithSource } from "../src/settings/read.ts";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { writeSettingsAllowedModels, writeSettingsDefault, writeSettingsFullTree, writeSettingsEnabled, writeSettingsModels, writeSettingsPreferredModels, writeSettingsRuntime } from "../src/settings/write.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { isRecord } from "../src/util.ts";

const directories: OrchDir[] = [];

function tempDir(): OrchDir {
  const directory = tempOrchDir("orch-settings-");
  directories.push(directory);
  return directory;
}

function readSettingsRecord(directory: OrchDir): Record<string, unknown> {
  const value: unknown = JSON.parse(fs.readFileSync(path.join(directory, "settings.json"), "utf8"));
  if (!isRecord(value)) throw new Error("settings.json is not an object");
  return value;
}

afterEach(() => {
  while (directories.length) removeTempDir(directories.pop()!);
});

describe("loadSettings", () => {
  test("loads per-harness default forms and rejects unknown forms", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, runtime: "node", defaults: { forms: { pi: "acp", claude: "tui" } } }));
    expect(fileSettingsManager(directory).current().defaults.forms).toEqual({ pi: "acp", claude: "tui" });
    fs.writeFileSync(path.join(directory, "settings.json"), JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, runtime: "node", defaults: { forms: { pi: "bogus" } } }));
    expect(() => fileSettingsManager(directory).current()).toThrow();
  });
  test("refuses to invent settings when settings.json is missing", () => {
    const directory = tempDir();

    expect(() => fileSettingsManager(directory).current()).toThrow(/does not exist/);
    expect(() => fileSettingsManager(directory).current()).toThrow(/orch setup/);
    // The non-throwing probe is how the first-run gate tells "not set up yet" from "broken".
    expect(fileSettingsManager(directory).currentOrNull()).toBeNull();
  });

  test("requires a top-level runtime and never defaults it", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), JSON.stringify({ schemaVersion: SETTINGS_SCHEMA }));

    expect(() => fileSettingsManager(directory).current()).toThrow(/no top-level "runtime" key/);
    expect(() => fileSettingsManager(directory).current()).toThrow(/node, deno, bun/);
    expect(() => fileSettingsManager(directory).current()).toThrow(/orch setup/);
  });

  test("rejects an unrecognized runtime naming the accepted values", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, runtime: "quickjs" }));

    expect(() => fileSettingsManager(directory).current()).toThrow(/"quickjs"/);
    expect(() => fileSettingsManager(directory).current()).toThrow(/node, deno, bun/);
  });

  test("a runtime misplaced under defaults is not the declared runtime", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { runtime: "deno", defaults: { runtime: "node" } });

    expect(fileSettingsManager(directory).current().runtime).toBe("deno");
  });

  test("reads the declared runtime", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { runtime: "deno" });

    const settings = fileSettingsManager(directory).current();
    expect(settings.runtime).toBe("deno");
    expect(declaredRuntime(settings)).toBe("deno");
  });

  test("parses every supported settings section", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, {
      enabled: { adapters: ["pi", "claude"], backends: ["headless"] },
      defaults: { adapter: "claude", backend: "headless", models: { claude: "sonnet" }, worktree: true },
      fleet: { max_agents_total: 12, max_agents_per_space: { wD: 4 }, worker_peer_tools: true, cross_space: true, max_depth: 2 },
      models: { allowed: { claude: ["sonnet", "opus"] }, preferred: { claude: ["sonnet"] } },
      workers: { builtin_tools: true, allow_tools: [], verify_commands: [] },
      agents: { writable_settings: ["workers.verify_commands"] },
      queue: { max_retries: 3, dispatch_concurrency: 6 },
      retention: { queue_days: 1, events_days: 2, runs_days: 3, outbox_days: 4, control_outcomes_days: 5, ended_agents_days: 6, logs_days: 7 },
      monitor: { on: ["done", "error"] },
      timeouts: { dispatch_ack_ms: 11, wait_ms: 22, adapter_command_ms: 33, notify_ms: 44, spawn_attach_ms: 55, spawn_attach_poll_ms: 66, reset_ready_ms: 77, reset_poll_ms: 88 },
      notify: [{ id: "webhook", on: ["done", "error"], url: "https://example.test/orch" }],
      hosts: { gpu1: { dest: "bryan@gpu1" } },
      spaces: { wD: "Design" },
      daemon: { tcp_port: 4321, work_tick_ms: 7_000 },
      doctor: { unclaimed_after_ms: 123_456 },
      grants: { key_name: "garm", challenge_ttl_ms: 120_000, call_timeout_ms: 10_000, approval_ttl_ms: 600_000 },
      update: { check: true, channel: "beta", registry_url: "https://registry.npmjs.org", fetch_timeout_ms: 10_000, install_command: ["npm", "install", "-g"], install_timeout_ms: 300_000 },
      tiling: { first_split: "columns" },
      worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
      counts: { tail: 40 },
      council: { directory: ".orch/councils", scale: 10, stop: "rounds", rounds: 3, target_score: 9, patience: 1, context: "keep", models: {} },
      logging: { slow_tool_ms: 250, stall_ms: 100, stall_poll_ms: 250 },
    });

    expect(fileSettingsManager(directory).current()).toEqual({
      runtime: "node",
      enabled: { adapters: ["pi", "claude"], backends: ["headless"] },
      defaults: {
        adapter: "claude",
        backend: "headless",
        models: { claude: "sonnet" },
        thinking: "medium",
        thinking_by_harness: {},
        forms: {},
        extensions: {},
        worktree: true,
      },
      fleet: { max_agents_total: 12, max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 2, max_agents_per_space: { wD: 4 }, min_free_memory_mb: 2048, worker_peer_tools: true, cross_space: true, orch_peers: false },
      mail: { to_spawner: "prompt-unless-focused", to_worker: "prompt", to_orch: "prompt-unless-focused" },
      models: { allowed: { claude: ["sonnet", "opus"] }, preferred: { claude: ["sonnet"] } },
      workers: { inherit_mcp: false, inherit_skills: false, builtin_tools: true, allow_tools: [], verify_commands: [], compact_at_tokens: {} },
      orchs: { append_system_prompt: "APPEND_SYSTEM.md" },
      agents: { writable_settings: ["workers.verify_commands"] },
      queue: { max_retries: 3, dispatch_concurrency: 6 },
      retention: { queue_days: 1, events_days: 2, runs_days: 3, outbox_days: 4, control_outcomes_days: 5, ended_agents_days: 6, ended_agent_rows_ms: 3_600_000, logs_days: 7, sweep_interval_ms: 3_600_000 },
      lock: { retries: 50, interval_ms: 100, stale_ms: 10_000 },
      questions: { renag_ms: 120_000, renag_limit: 5 },
      monitor: { on: ["done", "error"], summary_chars: 400 },
      monitor_tool: { batch_ms: 200, max_events_per_minute: 120, tail_lines: 500 },
      timeouts: { dispatch_ack_ms: 11, wait_ms: 22, adapter_command_ms: 33, notify_ms: 44, spawn_attach_ms: 55, spawn_attach_poll_ms: 66, lock_wait_ms: 180_000, lock_poll_ms: 1_000, reset_ready_ms: 77, reset_poll_ms: 88, daemon_probe_ms: 10_000, acp_probe_ms: 5_000, server_ready_ms: 30_000, session_close_ms: 2_000, abort_gap_ms: 500, machine_ms: 600_000 },
      servers: { idle_ms: 30_000, silence_ms: 45_000, reconnect_ms: 1_000, backfill_messages: 50 },
      notify: [{ id: "webhook", on: ["done", "error"], url: "https://example.test/orch" }],
      notification: { position: "top-left", title_chars: 60 },
      locked_commands: { commands: [], applies_to: ["orch", "slave"] },
      gated_commands: [],
      denied_commands: { commands: [], applies_to: ["slave"] },
      settings_file: { typo_max_edits: 2 },
      project: { file: ".orch/settings.json" },
      hosts: { gpu1: { dest: "bryan@gpu1" } },
      links: { ssh_command: "ssh", ssh_keygen_command: "ssh-keygen", ssh_keyscan_command: "ssh-keyscan", connect_timeout_s: 10, keepalive_interval_s: 15, keepalive_count: 3, request_timeout_ms: 10_000, deliver_timeout_ms: 60_000, receipt_ttl_ms: 600_000, ping_interval_ms: 5_000, silence_timeout_ms: 15_000, retry_after_loss_ms: 250, retry_reset_after_ms: 30_000, retry_floor_ms: 1_000, retry_cap_ms: 300_000, resume_max_age_ms: 43_200_000 },
      attach: { queue_bytes: 1_048_576, detach_key: "ctrl-]" },
      spaces: { wD: "Design" },
      daemon: { tcp_port: 4321, outbox_drain_ms: 1000, work_tick_ms: 7_000, liveness_poll_ms: 5_000, report_timeout_ms: 500, bridge_reconnect_ms: 1000, outbox_max_attempts: 120, subscriber_queue_bytes: 8_388_608, harness_event_batch_ms: 1_000, harness_event_chars: 200 },
      doctor: { unclaimed_after_ms: 123_456 },
      grants: { key_name: "garm", challenge_ttl_ms: 120_000, call_timeout_ms: 10_000, approval_ttl_ms: 600_000 },
      update: { check: true, channel: "beta", registry_url: "https://registry.npmjs.org", fetch_timeout_ms: 10_000, install_command: ["npm", "install", "-g"], install_timeout_ms: 300_000 },
      pty: { scrollback_lines: 10_000, cols: 120, rows: 40, term: "xterm-256color" },
      tiling: { first_split: "columns" },
      worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
      counts: { tail: 40, peek: 25 },
      council: { directory: ".orch/councils", scale: 10, stop: "rounds", rounds: 3, target_score: 9, patience: 1, context: "keep", models: {} },
      logging: { level: "info", slow_tool_ms: 250, stall_ms: 100, stall_poll_ms: 250 },
      skills: { install: true, store: "~/.agents/skills", link: [] },
    });
  });

  test("reads question re-ask and retention sweep settings", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { questions: { renag_ms: 42, renag_limit: 3 }, retention: { sweep_interval_ms: 77 } });

    expect(fileSettingsManager(directory).current()).toMatchObject({
      questions: { renag_ms: 42, renag_limit: 3 },
      retention: { sweep_interval_ms: 77 },
    });
  });

  test("rejects a file without the current schemaVersion", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), JSON.stringify({ schemaVersion: 999 }));

    expect(() => fileSettingsManager(directory).current()).toThrow("schemaVersion");
    expect(() => fileSettingsManager(directory).current()).toThrow(/orch setup/);
  });

  test("rejects invalid JSON loudly", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), "{ not json");

    expect(() => fileSettingsManager(directory).current()).toThrow("expected valid JSON");
  });

  test("names the key path for invalid fields", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { queue: { max_retries: "once" } });

    expect(() => fileSettingsManager(directory).current()).toThrow(/queue\.max_retries/);
  });

  test("rejects a misspelled settings key by name", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { fleet: { max_dpeth: 4 } });

    expect(() => fileSettingsManager(directory).current()).toThrow("fleet.max_dpeth (did you mean fleet.max_depth?)");
  });

  test("parses models.allowed as a per-harness pattern map", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { models: { allowed: { pi: ["openrouter/a", "openrouter/b"] } } });

    expect(fileSettingsManager(directory).current().models.allowed.pi).toEqual(["openrouter/a", "openrouter/b"]);
  });

  test("loads the fleet keys", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { fleet: { max_agents_per_pack: 2, max_agents_total: 4, max_agents_per_space: { main: 2 } } });
    expect(fileSettingsManager(directory).current().fleet).toMatchObject({ max_agents_per_pack: 2, max_agents_total: 4, max_agents_per_space: { main: 2 } });
  });

  test("a key far from every declared key is ignored, never read as a setting", () => {
    for (const settings of [
      { junk: true },
      { limits: {} },
      { fleet: { spawn_cap: 4, pack_cap: 2 } },
      { defaults: { max_depth: 4 } },
      { defaults: { allowed_models: ["openrouter/a"] } },
      { defaults: { worker_peer_tools: true } },
    ]) {
      const directory = tempDir();
      writeSettingsFixture(directory, settings);
      expect(fileSettingsManager(directory).current().fleet.max_depth).toBe(SETTINGS_DEFAULTS.fleet.max_depth);
    }
  });

  test("rejects legacy notify type and unknown ids", () => {
    for (const entry of [{ type: "webhook", url: "https://example.test" }, { id: "email" }]) {
      const directory = tempDir();
      writeSettingsFixture(directory, { notify: [entry] });
      expect(() => fileSettingsManager(directory).current()).toThrow(/notify/);
    }
  });

  test("applies every settings default when sections are absent", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), JSON.stringify({ schemaVersion: SETTINGS_SCHEMA, runtime: "node" }));

    expect(fileSettingsManager(directory).current()).toEqual({
      runtime: "node",
      enabled: { adapters: [], backends: [] },
      defaults: { forms: {}, extensions: {}, models: {}, thinking: "medium", thinking_by_harness: {}, worktree: false },
      fleet: { max_agents_total: undefined, max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, max_agents_per_space: {}, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false, orch_peers: false },
      mail: { to_spawner: "prompt-unless-focused", to_worker: "prompt", to_orch: "prompt-unless-focused" },
      models: { allowed: {}, preferred: {} },
      workers: { inherit_mcp: false, inherit_skills: false, builtin_tools: true, allow_tools: [], verify_commands: [], compact_at_tokens: {} },
      orchs: { append_system_prompt: "APPEND_SYSTEM.md" },
      agents: { writable_settings: ["workers.verify_commands", "locked_commands.commands"] },
      queue: { max_retries: 1, dispatch_concurrency: 4 },
      retention: { queue_days: 14, events_days: 7, runs_days: 30, outbox_days: 7, control_outcomes_days: 30, ended_agents_days: 90, ended_agent_rows_ms: 3_600_000, logs_days: 7, sweep_interval_ms: 3_600_000 },
      lock: { retries: 50, interval_ms: 100, stale_ms: 10_000 },
      questions: { renag_ms: 120_000, renag_limit: 5 },
      monitor: { on: ["asking", "waiting", "blocked", "done", "error", "aborted", "exited"], summary_chars: 400 },
      monitor_tool: { batch_ms: 200, max_events_per_minute: 120, tail_lines: 500 },
      timeouts: { dispatch_ack_ms: 10_000, wait_ms: 300_000, adapter_command_ms: 60_000, notify_ms: 3_000, spawn_attach_ms: 60_000, spawn_attach_poll_ms: 500, lock_wait_ms: 180_000, lock_poll_ms: 1_000, reset_ready_ms: 75_000, reset_poll_ms: 250, daemon_probe_ms: 10_000, acp_probe_ms: 5_000, server_ready_ms: 30_000, session_close_ms: 2_000, abort_gap_ms: 500, machine_ms: 600_000 },
      servers: { idle_ms: 30_000, silence_ms: 45_000, reconnect_ms: 1_000, backfill_messages: 50 },
      notify: [],
      notification: { position: "top-left", title_chars: 60 },
      locked_commands: { commands: [], applies_to: ["orch", "slave"] },
      gated_commands: [],
      denied_commands: { commands: [], applies_to: ["slave"] },
      settings_file: { typo_max_edits: 2 },
      project: { file: ".orch/settings.json" },
      hosts: {},
      links: { ssh_command: "ssh", ssh_keygen_command: "ssh-keygen", ssh_keyscan_command: "ssh-keyscan", connect_timeout_s: 10, keepalive_interval_s: 15, keepalive_count: 3, request_timeout_ms: 10_000, deliver_timeout_ms: 60_000, receipt_ttl_ms: 600_000, ping_interval_ms: 5_000, silence_timeout_ms: 15_000, retry_after_loss_ms: 250, retry_reset_after_ms: 30_000, retry_floor_ms: 1_000, retry_cap_ms: 300_000, resume_max_age_ms: 43_200_000 },
      attach: { queue_bytes: 1_048_576, detach_key: "ctrl-]" },
      spaces: {},
      daemon: { tcp_port: 3716, outbox_drain_ms: 1000, work_tick_ms: 5_000, liveness_poll_ms: 5_000, report_timeout_ms: 500, bridge_reconnect_ms: 1000, outbox_max_attempts: 120, subscriber_queue_bytes: 8_388_608, harness_event_batch_ms: 1_000, harness_event_chars: 200 },
      doctor: { unclaimed_after_ms: 120_000 },
      grants: { key_name: "garm", challenge_ttl_ms: 120_000, call_timeout_ms: 10_000, approval_ttl_ms: 600_000 },
      update: { check: true, channel: "beta", registry_url: "https://registry.npmjs.org", fetch_timeout_ms: 10_000, install_command: ["npm", "install", "-g"], install_timeout_ms: 300_000 },
      pty: { scrollback_lines: 10_000, cols: 120, rows: 40, term: "xterm-256color" },
      tiling: { first_split: "rows" },
      worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
      counts: { tail: 20, peek: 25 },
      council: { directory: ".orch/councils", scale: 10, stop: "rounds", rounds: 3, target_score: 9, patience: 1, context: "keep", models: {} },
      logging: { level: "info", slow_tool_ms: 1_000, stall_ms: 500, stall_poll_ms: 1_000 },
      skills: { install: true, store: "~/.agents/skills", link: [] },
    });
  });

  test("preserves configured values while defaulting each missing section value", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, {
      defaults: { worktree: true },
      fleet: { max_depth: 3 },
      workers: { allow_tools: ["read"] },
      retention: { logs_days: 2 },
      timeouts: { wait_ms: 1234 },
      daemon: { outbox_max_attempts: 5 },
      doctor: { unclaimed_after_ms: 120_000 },
      grants: { key_name: "garm", challenge_ttl_ms: 120_000, call_timeout_ms: 10_000, approval_ttl_ms: 600_000 },
      update: { check: true, channel: "beta", registry_url: "https://registry.npmjs.org", fetch_timeout_ms: 10_000, install_command: ["npm", "install", "-g"], install_timeout_ms: 300_000 },
      tiling: { first_split: "columns" },
      worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
      skills: { install: false },
    });

    expect(fileSettingsManager(directory).current()).toMatchObject({
      defaults: { models: {}, worktree: true },
      fleet: { max_depth: 3, max_agents_per_pack: 10, max_agents_per_space: {}, worker_peer_tools: false, cross_space: false },
      workers: { builtin_tools: true, allow_tools: ["read"], verify_commands: [] },
      retention: { logs_days: 2, queue_days: 14, events_days: 7, runs_days: 30, outbox_days: 7, ended_agents_days: 90, sweep_interval_ms: 3_600_000 },
      questions: { renag_ms: 120_000, renag_limit: 5 },
      timeouts: { dispatch_ack_ms: 10_000, wait_ms: 1234, adapter_command_ms: 60_000, notify_ms: 3_000, spawn_attach_ms: 60_000, spawn_attach_poll_ms: 500, reset_ready_ms: 75_000, reset_poll_ms: 250 },
      daemon: { tcp_port: 3716, outbox_drain_ms: 1000, work_tick_ms: 5_000, bridge_reconnect_ms: 1000, outbox_max_attempts: 5 },
      tiling: { first_split: "columns" },
      worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
      skills: { install: false, store: "~/.agents/skills", link: [] },
    });
  });

  test("rejects non-positive and non-integer retention windows", () => {
    for (const [key, value] of [["queue_days", 0], ["events_days", 1.5]] as const) {
      const directory = tempDir();
      writeSettingsFixture(directory, { retention: { [key]: value } });
      expect(() => fileSettingsManager(directory).current()).toThrow(new RegExp(`retention\\.${key}`));
    }
  });

  test("rejects a host without dest", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { hosts: { gpu1: { orch_dir: "/srv/orch" } } });

    expect(() => fileSettingsManager(directory).current()).toThrow(/dest/);
  });

  test("rejects an unknown id in enabled.adapters", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["nonexistent"], backends: [] } });

    expect(() => fileSettingsManager(directory).current()).toThrow(/unknown adapter "nonexistent".*supported adapters:/i);
  });

  test("rejects defaults.adapter not present in enabled.adapters", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: [] }, defaults: { adapter: "claude" } });

    expect(() => fileSettingsManager(directory).current()).toThrow(/defaults\.adapter.*"claude".*enabled: pi/);
  });

  test("reads the council's models", () => {
    const directory = tempDir();
    const models = { allowed: { pi: ["openai-codex/*"], claude: ["sonnet"] } };
    writeSettingsFixture(directory, { enabled: { adapters: ["pi", "claude"], backends: [] }, models, council: { models: { pi: ["openai-codex/gpt-6-luna:high"], claude: ["sonnet"] } } });
    expect(fileSettingsManager(directory).current().council.models).toEqual({ pi: ["openai-codex/gpt-6-luna:high"], claude: ["sonnet"] });
  });

  test("a harness with no allowlist takes any council model", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi", "claude"], backends: [] }, council: { models: { claude: ["opus"] } } });
    expect(fileSettingsManager(directory).current().council.models).toEqual({ claude: ["opus"] });
  });

  test("rejects when settings.json is absent but a legacy config.toml exists", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "config.toml"), "[defaults]\nadapter = \"pi\"\n");

    expect(() => fileSettingsManager(directory).current()).toThrow(/settings\.json/);
    expect(() => fileSettingsManager(directory).current()).toThrow(/orch setup/);
  });
});

describe("allowedModelPatterns", () => {
  test("restricts nothing when settings contain no patterns", () => {
    // Orch ships no built-in allowlist: a hardcoded default silently pinned every
    // spawn to the one family it happened to list.
    const directory = tempDir();
    writeSettingsFixture(directory);
    expect(allowedModelPatterns(fileSettingsManager(directory).current(), "pi")).toEqual([]);
  });

  test("returns the configured patterns when set", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { models: { allowed: { pi: ["openrouter/x"] } } });

    const settings = fileSettingsManager(directory).current();
    expect(allowedModelPatterns(settings, "pi")).toEqual(["openrouter/x"]);
    expect(allowedModelPatterns(settings, "claude")).toEqual([]);
  });
});

describe("writeSettingsRuntime", () => {
  test("records the runtime as a top-level scalar with no defaults or enabled entry", () => {
    const directory = tempDir();
    writeSettingsRuntime(fileSettingsManager(directory), "node");

    const raw = readSettingsRecord(directory);
    expect(raw.runtime).toBe("node");
    expect(isRecord(raw.defaults) ? raw.defaults.runtime : undefined).toBeUndefined();
    expect(isRecord(raw.enabled) ? raw.enabled.runtimes : undefined).toBeUndefined();
    expect(fileSettingsManager(directory).current().runtime).toBe("node");
  });

  test("re-recording the same runtime leaves the file unchanged", () => {
    const directory = tempDir();
    writeSettingsRuntime(fileSettingsManager(directory), "node");
    const first = fs.readFileSync(path.join(directory, "settings.json"), "utf8");
    writeSettingsRuntime(fileSettingsManager(directory), "node");

    expect(fs.readFileSync(path.join(directory, "settings.json"), "utf8")).toBe(first);
  });

  test("a different runtime replaces the single value in place", () => {
    const directory = tempDir();
    writeSettingsRuntime(fileSettingsManager(directory), "node");
    writeSettingsRuntime(fileSettingsManager(directory), "bun");

    const raw = readSettingsRecord(directory);
    expect(raw.runtime).toBe("bun");
    expect(Object.keys(raw).filter((key) => key === "runtime")).toHaveLength(1);
  });
});

describe("reapUnreadableSettings", () => {
  test("moves an out-of-schema file aside so setup can re-record", () => {
    const directory = tempDir();
    const file = path.join(directory, "settings.json");
    fs.writeFileSync(file, JSON.stringify({ schemaVersion: 999 }));

    const backup = reapUnreadableSettings(directory);

    expect(backup).toBe(`${file}.invalid`);
    expect(fs.existsSync(file)).toBe(false);
    writeSettingsRuntime(fileSettingsManager(directory), "node");
    expect(fileSettingsManager(directory).current().runtime).toBe("node");
  });

  test("leaves a readable file alone", () => {
    const directory = tempDir();
    writeSettingsFixture(directory);

    expect(reapUnreadableSettings(directory)).toBeNull();
  });
});

describe("writeSettingsEnabled", () => {
  test("round-trips both provider arrays", () => {
    const directory = tempDir();
    writeSettingsRuntime(fileSettingsManager(directory), "node");
    writeSettingsEnabled(fileSettingsManager(directory), { adapters: ["pi", "claude"], backends: ["herdr", "headless"] });

    expect(fileSettingsManager(directory).current().enabled).toEqual({ adapters: ["pi", "claude"], backends: ["herdr", "headless"] });
  });
});

describe("writeSettingsDefault", () => {
  test("creates settings.json with the schemaVersion stamp and records entries", () => {
    const directory = tempDir();
    writeSettingsRuntime(fileSettingsManager(directory), "node");
    writeSettingsEnabled(fileSettingsManager(directory), { adapters: ["pi"], backends: ["herdr"] });
    writeSettingsDefault(fileSettingsManager(directory), "adapter", "pi");
    writeSettingsDefault(fileSettingsManager(directory), "backend", "herdr");

    const raw = readSettingsRecord(directory);
    expect(raw.schemaVersion).toBe(SETTINGS_SCHEMA);
    const settings = fileSettingsManager(directory).current();
    expect(settings.defaults.adapter).toBe("pi");
    expect(settings.defaults.backend).toBe("herdr");
  });

  test("replaces an existing entry without disturbing other sections", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["claude", "pi"], backends: [] }, defaults: { adapter: "claude", models: { claude: "sonnet" } }, queue: { max_retries: 3 } });
    writeSettingsDefault(fileSettingsManager(directory), "adapter", "pi");

    const settings = fileSettingsManager(directory).current();
    expect(settings.defaults.adapter).toBe("pi");
    expect(settings.defaults.models.claude).toBe("sonnet");
    expect(settings.queue.max_retries).toBe(3);
  });

  test("is idempotent when rewriting the same value", () => {
    const directory = tempDir();
    writeSettingsRuntime(fileSettingsManager(directory), "node");
    writeSettingsEnabled(fileSettingsManager(directory), { adapters: ["pi"], backends: [] });
    writeSettingsDefault(fileSettingsManager(directory), "adapter", "pi");
    const first = fs.readFileSync(path.join(directory, "settings.json"), "utf8");
    writeSettingsDefault(fileSettingsManager(directory), "adapter", "pi");
    const second = fs.readFileSync(path.join(directory, "settings.json"), "utf8");

    expect(second).toBe(first);
  });

  test("refuses to write through an out-of-version settings file", () => {
    const directory = tempDir();
    fs.writeFileSync(path.join(directory, "settings.json"), JSON.stringify({ schemaVersion: 999 }));

    expect(() => writeSettingsDefault(fileSettingsManager(directory), "adapter", "pi")).toThrow("schemaVersion");
  });

  test("switches defaults.adapter between two enabled ids and loads clean", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["claude", "pi"], backends: [] }, defaults: { adapter: "claude" } });
    writeSettingsDefault(fileSettingsManager(directory), "adapter", "pi");

    expect(fileSettingsManager(directory).current().defaults.adapter).toBe("pi");
  });
});

describe("writeSettingsFullTree", () => {
  test("round-trips defaults without inventing max_agents_total", () => {
    const directory = tempDir();
    writeSettingsRuntime(fileSettingsManager(directory), "node");
    writeSettingsFullTree(fileSettingsManager(directory));

    const raw = readSettingsRecord(directory);
    expect(raw.fleet).toEqual({ max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, max_agents_per_space: {}, min_free_memory_mb: 2048, worker_peer_tools: false, cross_space: false, orch_peers: false });
    expect(Object.hasOwn(isRecord(raw.fleet) ? raw.fleet : {}, "max_agents_total")).toBe(false);
    expect(fileSettingsManager(directory).current().fleet.max_agents_total).toBeUndefined();
  });
});

describe("settings precedence", () => {
  test("uses the fallback when settings.json omits a setting", () => {
    const directory = tempDir();
    writeSettingsFixture(directory);
    const settings = fileSettingsManager(directory).current();

    expect(resolveSetting<number>({ install: settings.fleet.max_agents_total, fallback: 2 })).toBe(2);
  });

  test("uses the settings.json value over the fallback", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { fleet: { max_depth: 4 } });
    const settings = fileSettingsManager(directory).current();

    expect(resolveSetting<number>({ install: settings.fleet.max_depth, fallback: 2 })).toBe(4);
  });

  test("uses an explicit flag over settings.json", () => {
    expect(resolveSetting({ flag: 9, install: 4, fallback: 2 })).toBe(9);
  });
});

describe("resolveWithSource", () => {
  test("puts the project between the flag and the install", () => {
    expect(resolveWithSource({ flag: 9, project: 5, install: 3, fallback: 1 })).toEqual({ value: 9, source: "flag" });
    expect(resolveWithSource({ project: 5, install: 3, fallback: 1 })).toEqual({ value: 5, source: "project" });
    expect(resolveWithSource({ project: "wrong", install: 3, fallback: 1 })).toEqual({ value: 3, source: "install" });
  });
  test("ignores a settings.json value with the wrong shape", () => {
    expect(resolveWithSource({ install: "not-an-object", fallback: { enabled: true } })).toEqual({ value: { enabled: true }, source: "default" });
  });

  test("reports the winning source at each precedence level", () => {
    expect(resolveWithSource({ flag: 9, install: 3, fallback: 1 })).toEqual({ value: 9, source: "flag" });
    expect(resolveWithSource({ install: 3, fallback: 1 })).toEqual({ value: 3, source: "install" });
    expect(resolveWithSource({ fallback: 1 })).toEqual({ value: 1, source: "default" });
  });
});

// models.preferred is the quicklist a harness's own picker cycles; models.allowed is the launch
// gate. They are stored, written, and read independently — merging them is what let a
// convenience list silently forbid every model an operator had not put in the picker.
describe("models.preferred and models.allowed are independent", () => {
  test("loadSettings parses a per-harness preferred quicklist", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { models: { preferred: { pi: ["openrouter/a", "openrouter/b"] } } });

    expect(fileSettingsManager(directory).current().models.preferred.pi).toEqual(["openrouter/a", "openrouter/b"]);
  });

  test("an absent preferred map normalizes to an empty map, not to allowed", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { models: { allowed: { pi: ["openrouter/a"] } } });

    const settings = fileSettingsManager(directory).current();
    expect(settings.models.preferred).toEqual({});
    expect(settings.models.allowed.pi).toEqual(["openrouter/a"]);
  });

  test("writing one list leaves the other byte-for-value intact", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi", "claude"], backends: [] } });

    writeSettingsAllowedModels(fileSettingsManager(directory), { pi: ["openrouter/a"] });
    writeSettingsPreferredModels(fileSettingsManager(directory), { pi: ["openrouter/b", "openrouter/c"] });
    const settings = fileSettingsManager(directory).current();
    expect(settings.models.allowed.pi).toEqual(["openrouter/a"]);
    expect(settings.models.preferred.pi).toEqual(["openrouter/b", "openrouter/c"]);

    writeSettingsAllowedModels(fileSettingsManager(directory), { pi: ["openrouter/a", "openrouter/z"] });
    expect(fileSettingsManager(directory).current().models.preferred.pi).toEqual(["openrouter/b", "openrouter/c"]);

    writeSettingsPreferredModels(fileSettingsManager(directory), { claude: ["sonnet"] });
    expect(fileSettingsManager(directory).current().models.allowed.pi).toEqual(["openrouter/a", "openrouter/z"]);
  });

  test("a default model always joins its harness's allowlist", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi", "claude"], backends: [] } });

    writeSettingsAllowedModels(fileSettingsManager(directory), { claude: ["opus", "sonnet"], pi: ["openai-codex/*"] });
    writeSettingsModels(fileSettingsManager(directory), { claude: "haiku:low", pi: "openai-codex/gpt-6-luna" });
    const settings = fileSettingsManager(directory).current();
    expect(settings.models.allowed.claude).toEqual(["opus", "sonnet", "haiku"]);
    expect(settings.models.allowed.pi).toEqual(["openai-codex/*"]);

    writeSettingsModels(fileSettingsManager(directory), {});
    writeSettingsAllowedModels(fileSettingsManager(directory), {});
    writeSettingsModels(fileSettingsManager(directory), { claude: "haiku" });
    expect(fileSettingsManager(directory).current().models.allowed).toEqual({});
  });

  test("an empty list is recorded as no list at all, so a cleared picker really clears", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { enabled: { adapters: ["pi"], backends: [] } });

    writeSettingsPreferredModels(fileSettingsManager(directory), { pi: ["openrouter/a"] });
    writeSettingsPreferredModels(fileSettingsManager(directory), { pi: [] });
    expect(fileSettingsManager(directory).current().models.preferred).toEqual({});
  });

  test("the full tree seeds both maps when absent and preserves both when present", () => {
    const seeded = tempDir();
    writeSettingsFixture(seeded, { enabled: { adapters: ["pi"], backends: [] } });
    writeSettingsFullTree(fileSettingsManager(seeded));
    expect(fileSettingsManager(seeded).current().models).toEqual({ allowed: {}, preferred: {} });

    const filled = tempDir();
    writeSettingsFixture(filled, {
      enabled: { adapters: ["pi"], backends: [] },
      models: { allowed: { pi: ["openrouter/a"] }, preferred: { pi: ["openrouter/b"] } },
    });
    writeSettingsFullTree(fileSettingsManager(filled));
    expect(fileSettingsManager(filled).current().models).toEqual({ allowed: { pi: ["openrouter/a"] }, preferred: { pi: ["openrouter/b"] } });
  });

  test("the allowlist gate reads models.allowed only", () => {
    const directory = tempDir();
    writeSettingsFixture(directory, { models: { preferred: { pi: ["openrouter/b"] } } });

    // A preferred quicklist restricts nothing: with no allowed patterns every offered model passes.
    expect(allowedModelPatterns(fileSettingsManager(directory).current(), "pi")).toEqual([]);
  });
});
