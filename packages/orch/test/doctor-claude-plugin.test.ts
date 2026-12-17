import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { diagnoseClaudePlugin, diagnoseClaudeShim } from "../src/adapters/claude.ts";
import { claudeMarketplaceFile, claudeUserSettingsPath, claudePluginDir, claudeSettingsPath } from "../src/adapters/claude-plugin.ts";
import { createLogger } from "../src/log.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { isRecord } from "../src/util.ts";
import { settingsFixtureValue } from "./helpers/settings.ts";

const tempDirs: string[] = [];
const settings = settingsFixtureValue({ enabled: { adapters: [], backends: [] } });

function tempDir(prefix: string): string {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), prefix));
  tempDirs.push(directory);
  return directory;
}

function context(): { orchDir: OrchDir; root: string; logger: ReturnType<typeof createLogger> } {
  const orchDir = orchDirAt(tempDir("orch-doctor-claude-plugin-"));
  const root = tempDir("orch-claude-package-");
  fs.mkdirSync(path.join(root, "dist", "extensions"), { recursive: true });
  fs.writeFileSync(path.join(root, "dist", "extensions", "claude-mod.js"), "// mod bundle\n");
  return { orchDir, root, logger: createLogger({ file: path.join(root, "doctor.log"), level: "trace", proc: "cli" }) };
}

function check(ctx: ReturnType<typeof context>) {
  return diagnoseClaudeShim(ctx.root, ctx.orchDir, settings, ctx.logger, (name) => process.env[name]);
}

function installCurrent(ctx: ReturnType<typeof context>): void {
  const result = check(ctx);
  result.fix?.apply();
}

function readSettings(orchDir: OrchDir): Record<string, unknown> {
  const parsed: unknown = JSON.parse(fs.readFileSync(claudeSettingsPath(orchDir), "utf8"));
  if (!isRecord(parsed)) throw new Error("Claude settings are not an object");
  return parsed;
}

beforeEach(() => {
  fs.rmSync(claudeUserSettingsPath((name) => process.env[name]), { force: true });
});

afterEach(() => {
  fs.rmSync(claudeUserSettingsPath((name) => process.env[name]), { force: true });
  for (const directory of tempDirs.splice(0)) fs.rmSync(directory, { recursive: true, force: true });
});

describe("doctor Claude plugin check", () => {
  test("accepts current settings and plugin files", () => {
    const ctx = context();
    installCurrent(ctx);
    expect(check(ctx)).toMatchObject({ id: "claude-plugin", status: "ok" });
  });

  test("repairs missing user plugin keys and keeps other settings", () => {
    const ctx = context();
    installCurrent(ctx);
    const file = claudeUserSettingsPath((name) => process.env[name]);
    fs.writeFileSync(file, JSON.stringify({ model: "opus", enabledPlugins: { "extra@other": true } }));
    const result = check(ctx);
    expect(result.status).toBe("warn");
    expect(result.detail).toContain(file);
    result.fix?.apply();
    const parsed: unknown = JSON.parse(fs.readFileSync(file, "utf8"));
    expect(parsed).toMatchObject({ model: "opus", enabledPlugins: { "extra@other": true, "orch@orch": true }, extraKnownMarketplaces: { orch: { source: { source: "directory" } } } });
    expect(check(ctx).status).toBe("ok");
  });

  test("fails on malformed user settings without offering a fix", () => {
    const ctx = context();
    installCurrent(ctx);
    const file = claudeUserSettingsPath((name) => process.env[name]);
    fs.writeFileSync(file, "{broken");
    const result = check(ctx);
    expect(result.status).toBe("fail");
    expect(result.detail).toContain(file);
    expect(result.fix).toBeUndefined();
    expect(fs.readFileSync(file, "utf8")).toBe("{broken");
  });

  test("warns when the marketplace file is missing", () => {
    const ctx = context();
    installCurrent(ctx);
    const file = claudeMarketplaceFile(ctx.orchDir);
    fs.rmSync(file);
    const result = check(ctx);
    expect(result.status).toBe("warn");
    expect(result.detail).toContain(file);
    result.fix?.apply();
    expect(check(ctx).status).toBe("ok");
  });

  test("warns when the mod bundle is missing", () => {
    const ctx = context();
    fs.rmSync(path.join(ctx.root, "dist", "extensions", "claude-mod.js"));
    expect(check(ctx)).toMatchObject({ id: "claude-plugin", status: "warn" });
  });

  test("rewrites a plugin file with different text", () => {
    const ctx = context();
    installCurrent(ctx);
    fs.writeFileSync(path.join(claudePluginDir(ctx.orchDir), "hooks", "register.js"), "stale");
    const result = check(ctx);
    expect(result.status).toBe("warn");
    result.fix?.apply();
    expect(fs.readFileSync(path.join(claudePluginDir(ctx.orchDir), "hooks", "register.js"), "utf8")).toBe("// mod bundle\n");
  });

  test("writes missing settings and plugin files", () => {
    const ctx = context();
    const result = check(ctx);
    expect(result.status).toBe("warn");
    result.fix?.apply();
    expect(fs.existsSync(claudeSettingsPath(ctx.orchDir))).toBe(true);
    expect(check(ctx).status).toBe("ok");
  });

  test("fails on malformed settings and offers no fix", () => {
    const ctx = context();
    fs.mkdirSync(path.dirname(claudeSettingsPath(ctx.orchDir)), { recursive: true });
    fs.writeFileSync(claudeSettingsPath(ctx.orchDir), "{broken");
    const result = check(ctx);
    expect(result).toMatchObject({ id: "claude-plugin", status: "fail" });
    expect(result.fix).toBeUndefined();
  });

  test("keeps user settings keys through a rewrite", () => {
    const ctx = context();
    fs.mkdirSync(path.dirname(claudeSettingsPath(ctx.orchDir)), { recursive: true });
    fs.writeFileSync(claudeSettingsPath(ctx.orchDir), JSON.stringify({ permissions: { deny: ["Bash(ssh:*)"] }, env: { CUSTOM: "kept" } }));
    const result = check(ctx);
    result.fix?.apply();
    expect(readSettings(ctx.orchDir).permissions).toEqual({ deny: ["Bash(ssh:*)"] });
    expect(readSettings(ctx.orchDir).env).toMatchObject({ CUSTOM: "kept" });
  });

  test("removes the old hooks key on rewrite", () => {
    const ctx = context();
    fs.mkdirSync(path.dirname(claudeSettingsPath(ctx.orchDir)), { recursive: true });
    fs.writeFileSync(claudeSettingsPath(ctx.orchDir), JSON.stringify({ hooks: { Stop: [] }, env: { CUSTOM: "kept" } }));
    const result = check(ctx);
    expect(result.status).toBe("warn");
    result.fix?.apply();
    expect(readSettings(ctx.orchDir)).not.toHaveProperty("hooks");
    expect(readSettings(ctx.orchDir).env).toMatchObject({ CUSTOM: "kept" });
  });

  test("follows workers.inherit_mcp for the connector switch", () => {
    const ctx = context();
    installCurrent(ctx);
    expect(readSettings(ctx.orchDir).env).toEqual({ ENABLE_CLAUDEAI_MCP_SERVERS: "false" });

    const inherited = settingsFixtureValue({ enabled: { adapters: [], backends: [] }, workers: { inherit_mcp: true } });
    const result = diagnoseClaudeShim(ctx.root, ctx.orchDir, inherited, ctx.logger, (name) => process.env[name]);
    expect(result.status).toBe("warn");
    result.fix?.apply();
    expect(readSettings(ctx.orchDir)).not.toHaveProperty("env.ENABLE_CLAUDEAI_MCP_SERVERS");
  });
  test("a mod that the installed Claude refuses fails with its reason and offers no fix", async () => {
    const ctx = context();
    installCurrent(ctx);
    const asked: string[] = [];
    const result = await diagnoseClaudePlugin(ctx.root, ctx.orchDir, settings, ctx.logger, (pluginDir) => { asked.push(pluginDir); return Promise.resolve("session.state is not an event"); }, (name) => process.env[name]);
    expect(asked).toEqual([claudePluginDir(ctx.orchDir)]);
    expect(result).toEqual({ id: "claude-plugin", label: "Claude plugin", status: "fail", detail: "the installed Claude does not load the mod of orch: session.state is not an event" });
  });

  test("a mod that the installed Claude takes is ok, and stale files are reported before Claude is asked", async () => {
    const ctx = context();
    const never = (): Promise<string | undefined> => { throw new Error("Claude must not be asked about stale files"); };
    expect((await diagnoseClaudePlugin(ctx.root, ctx.orchDir, settings, ctx.logger, never, (name) => process.env[name])).status).toBe("warn");
    installCurrent(ctx);
    expect((await diagnoseClaudePlugin(ctx.root, ctx.orchDir, settings, ctx.logger, () => Promise.resolve(undefined), (name) => process.env[name])).status).toBe("ok");
  });
});
