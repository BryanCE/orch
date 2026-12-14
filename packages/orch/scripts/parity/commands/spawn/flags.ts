import { call, printCalls } from "../../calls.ts";
import { parseCommand } from "../../../../src/commands/registry.ts";
import { formFlag, resolveLaunchAgent, resolveWorktreeIntent, worktreeFlags } from "../../../../src/commands/spawn/flags.ts";
import { settingsFixtureValue } from "../../../../test/helpers/settings.ts";
import type { ParsedFlags } from "../../../../src/cli/spec.ts";
import type { AgentFlags } from "../../../../src/types/command.ts";
import type { OrchSettings } from "../../../../src/types/settings.ts";

interface RecordedFlags {
  readonly has: readonly string[];
  readonly provider?: string;
}

function recordedWorktreeFlags(input: RecordedFlags) {
  const flags: Pick<ParsedFlags, "has" | "value"> = {
    has: (name) => input.has.includes(name),
    value: (name) => name === "--worktree-provider" ? input.provider : undefined,
  };
  return worktreeFlags(flags);
}

const settings = settingsFixtureValue({
  defaults: { adapter: "claude", models: { claude: "opus", pi: "gpt-4.1" }, worktree: false },
});
const launchSettings: OrchSettings[] = [
  settings,
  settingsFixtureValue({ defaults: { adapter: "pi", models: { pi: "gpt-4.1" } } }),
];
const launchCases: { readonly flags: AgentFlags; readonly settings: OrchSettings }[] = [
  { flags: {}, settings: launchSettings[0] },
  { flags: { adapterFlag: "pi", modelFlag: "gpt-4.1" }, settings: launchSettings[0] },
  { flags: { modelFlag: "sonnet", thinkingFlag: "low" }, settings: launchSettings[0] },
  { flags: { adapterFlag: "claude", modelFlag: "opus", thinkingFlag: "high" }, settings: launchSettings[0] },
  { flags: { adapterFlag: "pi", modelFlag: "gpt-4.1", thinkingFlag: "medium" }, settings: launchSettings[1] },
];
const worktreeIntentCases: {
  readonly wanted: boolean;
  readonly provider: string | undefined;
  readonly defaultsWorktree: boolean;
  readonly configured: "git" | "worktrunk";
}[] = [
  { wanted: false, provider: undefined, defaultsWorktree: false, configured: "git" },
  { wanted: true, provider: undefined, defaultsWorktree: false, configured: "worktrunk" },
  { wanted: false, provider: "git", defaultsWorktree: false, configured: "worktrunk" },
  { wanted: false, provider: "invalid", defaultsWorktree: false, configured: "git" },
  { wanted: false, provider: undefined, defaultsWorktree: true, configured: "git" },
];
const spawnInvocation = parseCommand("spawn", []);

const calls = [
  ...[
    { has: [] },
    { has: ["--worktree"] },
    { has: [], provider: "git" },
    { has: [], provider: "worktrunk" },
    { has: [], provider: "invalid" },
  ].map((flags) => call("worktreeFlags", recordedWorktreeFlags, flags)),
  ...worktreeIntentCases.map(({ wanted, provider, defaultsWorktree, configured }) => call(
    "resolveWorktreeIntent",
    (input: { wanted: boolean; provider: string | undefined; defaultsWorktree: boolean; configured: "git" | "worktrunk" }) => resolveWorktreeIntent(
      { command: spawnInvocation.command, path: spawnInvocation.path },
      { wanted: input.wanted, provider: input.provider },
      settingsFixtureValue({ defaults: { worktree: input.defaultsWorktree }, worktrees: { provider: input.configured } }),
    ),
    { wanted, provider, defaultsWorktree, configured },
  )),
  ...[
    [],
    ["--form", "acp"],
    ["--form", "server"],
    ["--form", "bad"],
    ["--form", "tui"],
  ].map((args) => call("formFlag", (argv: string[]) => formFlag(parseCommand("spawn", argv)), args)),
  ...launchCases.map(({ flags, settings: config }) => call("resolveLaunchAgent", resolveLaunchAgent, flags, config)),
];

printCalls(calls);
