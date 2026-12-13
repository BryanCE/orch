import { call, printCalls } from "../calls.ts";
import { agentFlags, adapterIdOrDie, pickAdapter, agentAdapter } from "../../../src/commands/selection.ts";
import { settingsValues } from "../../../src/settings/read.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
import type { ParsedFlags } from "../../../src/cli/spec.ts";
import type { AgentFlags } from "../../../src/types/command.ts";

const settings = (adapter?: "pi" | "omp" | "claude" | "codex" | "opencode"): OrchSettings => ({
  ...settingsValues({}),
  runtime: "bun",
  enabled: { adapters: [], backends: [] },
  models: { allowed: {}, preferred: {} },
  defaults: { ...settingsValues({}).defaults, adapter },
});
const parsed = (store: Record<string, string>): ParsedFlags => ({
  has: (name) => name in store,
  value: (name) => store[name],
  values: (name) => store[name] === undefined ? [] : [store[name]],
});
const emptyFlags: AgentFlags = {};
const codex: AgentFlags = { adapterFlag: "codex" };

printCalls([
  call("agentFlags", (store: Record<string, string>) => agentFlags(parsed(store)), {}),
  call("agentFlags", (store: Record<string, string>) => agentFlags(parsed(store)), {
    "--harness": "claude", "--plexer": "tmux", "--model": "vendor/model", "--thinking": "high",
  }),
  call("adapterIdOrDie", adapterIdOrDie, "pi"),
  call("adapterIdOrDie", adapterIdOrDie, "unknown"),
  call("pickAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined) => pickAdapter(flags, settings(adapter)), emptyFlags, "claude"),
  call("pickAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined) => pickAdapter(flags, settings(adapter)), codex, "claude"),
  call("pickAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined) => pickAdapter(flags, settings(adapter)), emptyFlags, undefined),
  call("pickAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined) => pickAdapter(flags, settings(adapter)), { adapterFlag: "bogus" }, undefined),
  call("agentAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined, recorded: string | null) => agentAdapter(flags, settings(adapter), recorded), emptyFlags, "claude", null),
  call("agentAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined, recorded: string | null) => agentAdapter(flags, settings(adapter), recorded), emptyFlags, "pi", "codex"),
  call("agentAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined, recorded: string | null) => agentAdapter(flags, settings(adapter), recorded), codex, "pi", "pi"),
  call("agentAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined, recorded: string | null) => agentAdapter(flags, settings(adapter), recorded), codex, "pi", "claude"),
  call("agentAdapter", (flags: AgentFlags, adapter: "pi" | "omp" | "claude" | "codex" | "opencode" | undefined, recorded: string | null) => agentAdapter(flags, settings(adapter), recorded), emptyFlags, "pi", "unknown"),
]);
