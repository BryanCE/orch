// parity: live
import { call, printCalls } from "../calls.ts";
import { claudeHookCommand, claudeHookShimPath, claudeHooksSettingsPath, CLAUDE_HOOK_EVENTS, CLAUDE_HOOK_MATCHERS } from "../../../src/adapters/claude-hooks.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";

process.env.CLAUDE_CONFIG_DIR = "/tmp/claude-config";
printCalls([
  call("claudeHooksSettingsPath", claudeHooksSettingsPath, orchDirAt("/orch")),
  call("claudeHookShimPath", claudeHookShimPath, "/package root"),
  call("claudeHookCommand", claudeHookCommand, "/shim path.js", "Stop", "node", orchDirAt("/orch")),
  call("claudeHookCommand", claudeHookCommand, "/shim path.js", "PreToolUse", "deno", orchDirAt("/orch")),
  call("claudeHookEvents", () => CLAUDE_HOOK_EVENTS),
  call("claudeHookMatchers", () => CLAUDE_HOOK_MATCHERS),
]);
