import { call, printCalls } from "../../calls.ts";
import { launchBudgetMs } from "../../../../src/commands/spawn/index.ts";
import { settingsFixtureValue } from "../../../../test/helpers/settings.ts";
import type { OrchSettings } from "../../../../src/types/settings.ts";

const base = settingsFixtureValue();
const settings = (adapter_command_ms: number, timeout_ms: number): OrchSettings => ({
  ...base,
  timeouts: { ...base.timeouts, adapter_command_ms },
  worktrees: { ...base.worktrees, timeout_ms },
});

printCalls([
  call("launchBudgetMs", launchBudgetMs, settings(100, 25), 3, false),
  call("launchBudgetMs", launchBudgetMs, settings(100, 25), 3, true),
  call("launchBudgetMs", launchBudgetMs, settings(0, 25), 0, false),
  call("launchBudgetMs", launchBudgetMs, settings(17, 0), 1, true),
  call("launchBudgetMs", launchBudgetMs, settings(17, 9), 2, true),
]);
