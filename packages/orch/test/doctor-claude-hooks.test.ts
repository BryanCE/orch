import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import { afterAll, afterEach, describe, expect, test } from "bun:test";
import { diagnoseClaudeHooks } from "../src/adapters/claude.ts";
import { CLAUDE_HOOK_EVENTS, CLAUDE_HOOK_MATCHERS, claudeHookCommand, claudeHookShimPath, claudeHooksSettingsPath } from "../src/adapters/claude-hooks.ts";
import { claudeSettingsPath } from "../src/adapters/claude-plugin.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { createLogger } from "../src/log.ts";
import { fileSettingsManager } from "../src/settings/manager.ts";
import type { OrchDir } from "../src/types/core.ts";

// The hooks check reads only orch's private settings files; tests never touch HOME.
const orchHome: OrchDir = tempOrchDir("orch-doctor-claude-hooks-orchdir-");
const originalOrchDir = process.env.ORCH_DIR;
process.env.ORCH_DIR = orchHome;
writeSettingsFixture(orchHome, { runtime: "node" });

afterAll(() => {
  if (originalOrchDir === undefined) delete process.env.ORCH_DIR;
  else process.env.ORCH_DIR = originalOrchDir;
  removeTempDir(orchHome);
});

function hooksFor(shim: string, runtime: "node" | "deno" | "bun" = "node"): Record<string, unknown> {
  return Object.fromEntries(CLAUDE_HOOK_EVENTS.map((event) => {
    const matcher = CLAUDE_HOOK_MATCHERS[event];
    const hooks = [{ type: "command", command: claudeHookCommand(shim, event, runtime, orchHome, (name) => process.env[name]) }];
    return [event, [matcher === undefined ? { hooks } : { matcher, hooks }]];
  }));
}

function writeJson(file: string, value: unknown): void {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, JSON.stringify(value));
}

function readJson(file: string): unknown {
  return JSON.parse(fs.readFileSync(file, "utf8"));
}

/** What orch writes beside the user's keys: the worker copy of the plugin off, and the claude.ai connectors off. */
const ORCH_KEYS = { enabledPlugins: { "orch@orch": false }, env: { ENABLE_CLAUDEAI_MCP_SERVERS: "false" } };

// A package root with a shim and no mod bundle: a fix writes the settings files and stops before the plugin.
const packageRoot = fs.mkdtempSync(path.join(os.tmpdir(), "orch-doctor-claude-package-"));
const currentShim = claudeHookShimPath(packageRoot);
fs.mkdirSync(path.dirname(currentShim), { recursive: true });
fs.writeFileSync(currentShim, "// test shim\n");
const logger = createLogger({ file: path.join(orchHome, "doctor.log"), level: "trace", proc: "cli" });

function check() {
  return diagnoseClaudeHooks(packageRoot, orchHome, fileSettingsManager(orchHome, Date.now).current(), logger, (name) => process.env[name]);
}

afterAll(() => removeTempDir(packageRoot));

afterEach(() => {
  fs.rmSync(claudeSettingsPath(orchHome), { force: true });
  fs.rmSync(claudeHooksSettingsPath(orchHome), { force: true });
  writeSettingsFixture(orchHome, { runtime: "node" });
});

describe("doctor Claude hooks shim check", () => {
  test("a missing hooks file warns, and the fix writes it from the install file's keys and orch's hooks", () => {
    writeJson(claudeSettingsPath(orchHome), { permissions: { deny: ["Bash(ssh:*)"] } });
    const missing = check();
    expect(missing).toMatchObject({ id: "claude-hooks", status: "warn" });
    expect(missing.detail).toContain("missing or stale orch Claude hooks");
    expect(missing.fix?.description).toContain("rewrite orch's Claude settings");
    missing.fix?.apply();
    expect(readJson(claudeHooksSettingsPath(orchHome))).toEqual({ permissions: { deny: ["Bash(ssh:*)"] }, ...ORCH_KEYS, hooks: hooksFor(currentShim) });
    expect(check()).toMatchObject({ id: "claude-hooks", status: "ok" });
  });

  test.each(["node", "deno", "bun"] as const)("the hooks run on the declared runtime, %s", (runtime) => {
    writeSettingsFixture(orchHome, { runtime });
    check().fix?.apply();
    expect(readJson(claudeHooksSettingsPath(orchHome))).toEqual({ ...ORCH_KEYS, hooks: hooksFor(currentShim, runtime) });
    expect(check()).toMatchObject({ status: "ok" });
  });

  test("hooks that point at another shim are stale", () => {
    writeJson(claudeHooksSettingsPath(orchHome), { ...ORCH_KEYS, hooks: hooksFor(path.join(packageRoot, "old", "claude-hooks.js")) });
    expect(check()).toMatchObject({ id: "claude-hooks", status: "warn" });
  });

  test("a change to the install file's keys makes the hooks file stale", () => {
    check().fix?.apply();
    writeJson(claudeSettingsPath(orchHome), { model: "opus" });
    expect(check()).toMatchObject({ status: "warn" });
  });

  test("a missing shim asks for setup", () => {
    fs.renameSync(currentShim, `${currentShim}.away`);
    try {
      expect(check()).toMatchObject({ id: "claude-hooks", status: "warn", detail: `${currentShim} is missing; fix: run orch setup` });
    } finally {
      fs.renameSync(`${currentShim}.away`, currentShim);
    }
  });

  test("a malformed install file fails and offers no rewrite that would lose the user's keys", () => {
    fs.mkdirSync(path.dirname(claudeSettingsPath(orchHome)), { recursive: true });
    fs.writeFileSync(claudeSettingsPath(orchHome), "{not valid json");
    const result = check();
    expect(result).toMatchObject({ id: "claude-hooks", status: "fail" });
    expect(result.detail).toContain("malformed");
    expect(result.fix).toBeUndefined();
  });
});
