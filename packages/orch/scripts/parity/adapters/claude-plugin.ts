// parity: live
import { call, printCalls } from "../calls.ts";
import { claudeSettingsPath, claudeWorkerSettingsPath, claudePluginDir, claudeMarketplaceDir, claudeMarketplaceFile, claudeMarketplaceText, claudeUserSettingsPath, withLeadPlugin, claudeModBundlePath, claudePluginFiles } from "../../../src/adapters/claude-plugin.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
const orchDir = orchDirAt("/tmp/orch");
printCalls([
  call("ClaudeSettingsPath", claudeSettingsPath, orchDir),
  call("ClaudeWorkerSettingsPath", claudeWorkerSettingsPath, "/tmp/settings.json", "deadbeef"),
  call("ClaudePluginDir", claudePluginDir, orchDir),
  call("ClaudeMarketplaceDir", claudeMarketplaceDir, orchDir),
  call("ClaudeMarketplaceFile", claudeMarketplaceFile, orchDir),
  call("ClaudeMarketplaceText", claudeMarketplaceText),
  call("ClaudeUserSettingsPath", claudeUserSettingsPath),
  call("WithLeadPlugin", withLeadPlugin, { enabledPlugins: { other: true }, extraKnownMarketplaces: null }, orchDir),
  call("ClaudeModBundlePath", claudeModBundlePath, "/pkg"),
  call("ClaudePluginFiles", claudePluginFiles, orchDir, settingsFixtureValue(), "1.2.3", "module source"),
]);
