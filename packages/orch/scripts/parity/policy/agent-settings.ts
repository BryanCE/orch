import { call, printCalls } from "../calls.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import { agentMayWriteSetting, agentSettingRefusal, allowAgentSetting, disallowAgentSetting, guardSettingRefusal, isGuardSetting, WRITABLE_SETTINGS_KEY } from "../../../src/policy/agent-settings.ts";

const settings = settingsFixtureValue({ agents: { writable_settings: ["workers.verify_commands", "agents.env", "workers.verify_commands"] } });
const calls = [
  call("writableSettingsKey", () => WRITABLE_SETTINGS_KEY),
  ...["agents", "agents.env.PATH", "gated_commands", "workers.verify_commands", "workers", "update.channel"].map((key) => call("isGuardSetting", isGuardSetting, key)),
  ...["agents.env", "workers.verify_commands"].map((key) => call("guardSettingRefusal", guardSettingRefusal, key)),
  ...["agents.env", "workers.verify_commands", "workers.verify_commands_extra"].map((key) => call("agentMayWriteSetting", agentMayWriteSetting, settings, key)),
  call("allowAgentSetting", allowAgentSetting, settings, "queue.max_retries"),
  call("allowAgentSetting", allowAgentSetting, settings, "workers.verify_commands"),
  call("disallowAgentSetting", disallowAgentSetting, settings, "workers.verify_commands"),
  call("agentSettingRefusal", agentSettingRefusal, settingsFixtureValue({ agents: { writable_settings: [] } }), "queue.max_retries"),
];
printCalls(calls);
