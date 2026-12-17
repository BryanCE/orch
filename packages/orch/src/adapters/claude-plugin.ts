import * as path from "node:path";
import { daemonRuntimeFiles } from "../daemon/client/runtime-files.ts";
import type { OrchDir } from "../types/core.ts";
import type { OrchSettings } from "../types/settings.ts";
import { expandHome } from "../shared/home.ts";
import { isRecord } from "../json.ts";
import type { Machine } from "../machine.ts";

const CLAUDE_PLUGIN_NAME = "orch";
const CLAUDE_MARKETPLACE_NAME = "orch";
export const CLAUDE_PLUGIN_ID = `${CLAUDE_PLUGIN_NAME}@${CLAUDE_MARKETPLACE_NAME}`;
export const CLAUDE_MOD_FILE = "hooks/register.js";

/** Orch-owned Claude settings passed only to sessions orch launches. */
export function claudeSettingsPath(orchDir: OrchDir): string {
  return path.join(orchDir, "claude", "settings.json");
}

/** A worker's settings file: an install file with one launch's policy, beside it, named for the
 *  install file and the digest of its own text, so one name always holds the same bytes. */
export function claudeWorkerSettingsPath(install: string, digest: string): string {
  const extension = path.extname(install);
  return path.join(path.dirname(install), `${path.basename(install, extension)}.${digest}${extension}`);
}

/** The directory `--plugin-dir` names. */
export function claudePluginDir(orchDir: OrchDir): string {
  return path.join(orchDir, "claude", "plugin");
}

export function claudeMarketplaceDir(orchDir: OrchDir): string {
  return path.dirname(claudePluginDir(orchDir));
}

export function claudeMarketplaceFile(orchDir: OrchDir): string {
  return path.join(claudeMarketplaceDir(orchDir), ".claude-plugin", "marketplace.json");
}

export function claudeMarketplaceText(): string {
  return `${JSON.stringify({ name: CLAUDE_MARKETPLACE_NAME, owner: { name: CLAUDE_MARKETPLACE_NAME }, plugins: [{ name: CLAUDE_PLUGIN_NAME, source: "./plugin" }] }, null, 2)}\n`;
}

export function claudeUserSettingsPath(getenv: Machine["getenv"]): string {
  return expandHome("~/.claude/settings.json", getenv);
}

export function withLeadPlugin(userSettings: Record<string, unknown>, orchDir: OrchDir): Record<string, unknown> {
  const marketplaces = isRecord(userSettings.extraKnownMarketplaces) ? userSettings.extraKnownMarketplaces : {};
  const plugins = isRecord(userSettings.enabledPlugins) ? userSettings.enabledPlugins : {};
  return {
    ...userSettings,
    extraKnownMarketplaces: { ...marketplaces, [CLAUDE_MARKETPLACE_NAME]: { source: { source: "directory", path: claudeMarketplaceDir(orchDir) } } },
    enabledPlugins: { ...plugins, [CLAUDE_PLUGIN_ID]: true },
  };
}

/** The built mod inside a package root (source: extensions/claude/mod.ts). */
export function claudeModBundlePath(root: string): string {
  return path.join(root, "dist", "extensions", "claude-mod.js");
}

/** Claude's plugin files, with paths relative to the plugin directory. */
export function claudePluginFiles(orchDir: OrchDir, settings: OrchSettings, version: string, mod: string): Readonly<Record<string, string>> {
  const runtime = daemonRuntimeFiles(orchDir);
  const userConfig = {
    socket: { type: "string", title: "Daemon socket", description: "The socket used to reach orchd.", default: runtime.socket },
    port_file: { type: "string", title: "Daemon port file", description: "The file holding orchd's loopback port.", default: runtime.port },
    token_file: { type: "string", title: "Daemon token file", description: "The file holding orchd's loopback token.", default: runtime.token },
    retry_ms: { type: "number", title: "Reconnect delay", description: "Milliseconds between attempts to reconnect to orchd.", default: settings.daemon.bridge_reconnect_ms },
    report_timeout_ms: { type: "number", title: "Report timeout", description: "Milliseconds to wait for orchd to accept a report.", default: settings.daemon.report_timeout_ms },
    request_timeout_ms: { type: "number", title: "Request timeout", description: "Milliseconds to wait for orchd to answer a request.", default: settings.daemon.request_timeout_ms },
    event_batch_ms: { type: "number", title: "Event batch delay", description: "Milliseconds the session's events gather before one report carries them to orchd.", default: settings.daemon.harness_event_batch_ms },
    event_chars: { type: "number", title: "Event summary length", description: "Characters of one event's summary sent to orchd.", default: settings.daemon.harness_event_chars },
    report_text_chars: { type: "number", title: "Report text length", description: "Characters of a report's text or a question sent to orchd.", default: settings.daemon.report_text_chars },
  };
  const manifest = { name: CLAUDE_PLUGIN_NAME, version, description: "Reports this session to orch and applies what orch delivers", userConfig };
  return {
    ".claude-plugin/plugin.json": `${JSON.stringify(manifest, null, 2)}\n`,
    "hooks/hooks.json": `${JSON.stringify({ description: "orch's hooks module", modules: ["./register.js"] }, null, 2)}\n`,
    [CLAUDE_MOD_FILE]: mod,
  };
}
