import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { CLAUDE_PLUGIN_ID, claudeMarketplaceDir, claudeMarketplaceFile, claudeMarketplaceText, claudeUserSettingsPath, withLeadPlugin, claudeModBundlePath, claudePluginDir, claudePluginFiles, claudeSettingsPath } from "../src/adapters/claude-plugin.ts";
import { LAUNCH_ENV } from "../src/identity/launch.ts";
import { OUT_DIR_ENV, READ_ONLY_ENV } from "../src/policy/read-only.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import { isRecord } from "../src/util.ts";
import { expandHome } from "../src/shared/home.ts";
import { settingsFixtureValue } from "./helpers/settings.ts";

const orchDir = orchDirAt("/tmp/orch");
const settings = settingsFixtureValue();

function pluginJson(): Record<string, unknown> {
  const parsed: unknown = JSON.parse(claudePluginFiles(orchDir, settings, "1.2.3", "mod")[".claude-plugin/plugin.json"] ?? "{}");
  if (!isRecord(parsed)) throw new Error("plugin manifest is not an object");
  return parsed;
}

describe("Claude plugin files", () => {
  test("resolves the settings, plugin and bundle paths", () => {
    expect(claudeSettingsPath(orchDir)).toBe(join("/tmp/orch", "claude", "settings.json"));
    expect(claudePluginDir(orchDir)).toBe(join("/tmp/orch", "claude", "plugin"));
    expect(claudeModBundlePath("/pkg")).toBe(join("/pkg", "dist", "extensions", "claude-mod.js"));
  });

  test("resolves marketplace and user settings paths", () => {
    expect(CLAUDE_PLUGIN_ID).toBe("orch@orch");
    expect(claudeMarketplaceDir(orchDir)).toBe(join("/tmp/orch", "claude"));
    expect(claudeMarketplaceFile(orchDir)).toBe(join("/tmp/orch", "claude", ".claude-plugin", "marketplace.json"));
    expect(claudeUserSettingsPath()).toBe(expandHome("~/.claude/settings.json"));
    expect(claudeMarketplaceText()).toBe(`${JSON.stringify({ name: "orch", owner: { name: "orch" }, plugins: [{ name: "orch", source: "./plugin" }] }, null, 2)}\n`);
  });

  test("enables the lead plugin without losing other settings", () => {
    const current = { model: "opus", extraKnownMarketplaces: { other: { source: { source: "directory", path: "/other" } } }, enabledPlugins: { "extra@other": true } };
    expect(withLeadPlugin(current, orchDir)).toEqual({
      ...current,
      extraKnownMarketplaces: { ...current.extraKnownMarketplaces, orch: { source: { source: "directory", path: claudeMarketplaceDir(orchDir) } } },
      enabledPlugins: { "extra@other": true, "orch@orch": true },
    });
    expect(current.enabledPlugins).toEqual({ "extra@other": true });
  });

  test("writes exactly the three plugin files", () => {
    expect(Object.keys(claudePluginFiles(orchDir, settings, "1.2.3", "mod")).sort()).toEqual([
      ".claude-plugin/plugin.json",
      "hooks/hooks.json",
      "hooks/register.js",
    ]);
  });

  test("declares orch identity and all daemon options with defaults", () => {
    const manifest = pluginJson();
    expect(manifest.name).toBe("orch");
    expect(manifest.version).toBe("1.2.3");
    const userConfig = manifest.userConfig;
    expect(isRecord(userConfig)).toBe(true);
    if (!isRecord(userConfig)) throw new Error("plugin userConfig is not an object");
    expect(Object.keys(userConfig).sort()).toEqual(["event_batch_ms", "event_chars", "port_file", "report_text_chars", "report_timeout_ms", "request_timeout_ms", "retry_ms", "socket", "token_file"]);
    for (const option of Object.values(userConfig)) {
      expect(isRecord(option)).toBe(true);
      if (isRecord(option)) expect(Object.keys(option).sort()).toEqual(["default", "description", "title", "type"]);
    }
    expect(isRecord(userConfig.socket) ? userConfig.socket.default : undefined).toBe(join("/tmp/orch", "orchd.sock"));
    expect(isRecord(userConfig.retry_ms) ? userConfig.retry_ms.default : undefined).toBe(settings.daemon.bridge_reconnect_ms);
    expect(isRecord(userConfig.report_timeout_ms) ? userConfig.report_timeout_ms.default : undefined).toBe(settings.daemon.report_timeout_ms);
    expect(isRecord(userConfig.request_timeout_ms) ? userConfig.request_timeout_ms.default : undefined).toBe(settings.daemon.request_timeout_ms);
    expect(isRecord(userConfig.event_batch_ms) ? userConfig.event_batch_ms.default : undefined).toBe(settings.daemon.harness_event_batch_ms);
    expect(isRecord(userConfig.event_chars) ? userConfig.event_chars.default : undefined).toBe(settings.daemon.harness_event_chars);
    expect(isRecord(userConfig.report_text_chars) ? userConfig.report_text_chars.default : undefined).toBe(settings.daemon.report_text_chars);
  });

  test("registers the module and exposes each option the mod reads", () => {
    const files = claudePluginFiles(orchDir, settings, "1.2.3", "mod");
    expect(JSON.parse(files["hooks/hooks.json"] ?? "{}")).toEqual({ description: "orch's hooks module", modules: ["./register.js"] });

    const daemon = readFileSync(new URL("../extensions/claude/daemon.ts", import.meta.url), "utf8");
    const userConfig = pluginJson().userConfig;
    if (!isRecord(userConfig)) throw new Error("plugin userConfig is not an object");
    for (const key of Object.keys(userConfig)) expect(daemon).toContain(`"${key}"`);
  });

  test("reads launch and read-only env names through Claude's env API", () => {
    const source = readFileSync(new URL("../extensions/claude/mod.ts", import.meta.url), "utf8");
    for (const name of [LAUNCH_ENV, READ_ONLY_ENV, OUT_DIR_ENV]) expect(source).toContain(`$.env.get("${name}")`);
  });
});
