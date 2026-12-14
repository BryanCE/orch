import { describe, expect, test } from "bun:test";
import { contextArgv, policyTools, readOnlyPolicy, workerPolicyFrom } from "../src/policy/workers.ts";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import type { OrchSettings } from "../src/types/settings.ts";

const settings = (workerPeerTools?: boolean, allowTools: string[] = []): OrchSettings => ({
  ...SETTINGS_DEFAULTS,
  runtime: "node",
  enabled: { adapters: [], backends: [] },
  locked_commands: { commands: [], applies_to: ["orch", "slave"] },
  gated_commands: [],
  denied_commands: { commands: [], applies_to: ["slave"] },
  settings_file: { typo_max_edits: 2 },
  defaults: { ...SETTINGS_DEFAULTS.defaults, models: {} },
  fleet: { worker_peer_tools: workerPeerTools ?? false, max_agents_per_pack: 10, max_agents_per_tab: 4, max_depth: 1, cross_space: false, max_agents_per_space: {}, min_free_memory_mb: 2048 },
  models: { allowed: {}, preferred: {} },
  workers: { inherit_mcp: false, inherit_skills: false, builtin_tools: true, allow_tools: allowTools, verify_commands: [], compact_at_tokens: {} },
  queue: { max_retries: 1, dispatch_concurrency: 4 },
  daemon: { ...SETTINGS_DEFAULTS.daemon },
  timeouts: { wait_ms: 300_000, adapter_command_ms: 60_000, notify_ms: 3_000, spawn_attach_ms: 60_000, setup_smoke_ms: 60_000, spawn_attach_poll_ms: 500, lock_wait_ms: 180_000, reset_ready_ms: 75_000, reset_poll_ms: 250, daemon_probe_ms: 10_000, acp_probe_ms: 5_000, server_ready_ms: 30_000, session_close_ms: 2_000, exit_poll_ms: 50, close_exit_ms: 2_000, abort_gap_ms: 500, machine_ms: 600_000, daemon_connect_poll_ms: 50, daemon_start_attempt_ms: 300, daemon_probe_floor_ms: 50, daemon_bind_grace_ms: 1_000, daemon_start_grace_ms: 5_000, daemon_wedged_exit_ms: 3_000, daemon_stop_exit_ms: 5_000 },
  servers: { idle_ms: 30_000, silence_ms: 45_000, reconnect_ms: 1_000, backfill_messages: 50 },
  notify: [],
  hosts: {},
  links: SETTINGS_DEFAULTS.links,
  spaces: {},
  tiling: { first_split: "rows" },
  worktrees: { provider: "git", branch_prefix: "orch/", directory: ".orch-worktrees", worktrunk_commands: ["wkt", "wt"], copy_ignored: true, timeout_ms: 300000 },
  counts: { tail: 20, peek: 25 },
  council: { directory: ".orch/councils", scale: 10, stop: "rounds", rounds: 3, target_score: 9, patience: 1, context: "keep", models: {} },
  skills: { install: true, store: "~/.agents/skills", link: ["~/.claude/skills"] },
  agents: { ...SETTINGS_DEFAULTS.agents, writable_settings: [] },
});

const tools = { reads: ["read", "grep"], writes: ["edit", "write"], pathField: "path", shells: ["bash"] };
const allowlist = (workerPeerTools?: boolean, allowTools: string[] = []): string | undefined => policyTools(workerPolicyFrom(settings(workerPeerTools, allowTools)));

describe("worker tool policy", () => {
  test("settings alone give a policy that is not read-only", () => {
    expect(workerPolicyFrom(settings()).readOnly).toBeNull();
  });

  test("a read-only worker keeps only the harness's read tools and orch's own", () => {
    const policy = readOnlyPolicy(settings(true, ["bash"]), { out: null }, tools);
    expect(policy.readOnly).toEqual({ out: null });
    expect(policy.allowTools).toEqual(["read", "grep", "orch_ask", "orch_agents", "orch_send", "orch_read"]);
    expect(policy.inheritMcp).toBe(false);
    expect(policy.builtinTools).toBe(true);
    expect(readOnlyPolicy(settings(), { out: null }, tools).allowTools).toEqual(["read", "grep", "orch_ask"]);
  });

  test("context flags drop what the policy does not inherit, a worker's lead tools, and nothing without a policy", () => {
    const switches = { mcp: ["--no-mcp"], skills: ["--no-skills"], lead: ["--no-monitor"] };
    const policy = workerPolicyFrom(settings());
    expect(contextArgv(switches, { workers: policy })).toEqual(["--no-mcp", "--no-skills"]);
    expect(contextArgv(switches, { workers: { ...policy, inheritSkills: true } })).toEqual(["--no-mcp"]);
    expect(contextArgv(switches, { workers: { ...policy, inheritMcp: true, inheritSkills: true } })).toEqual([]);
    expect(contextArgv(switches, { workers: { ...policy, inheritMcp: true, inheritSkills: true }, worker: true })).toEqual(["--no-monitor"]);
    expect(contextArgv(switches, { worker: true })).toEqual([]);
  });

  test("an output directory adds the harness's write tools", () => {
    const policy = readOnlyPolicy(settings(), { out: "/repo/out" }, tools);
    expect(policy.readOnly).toEqual({ out: "/repo/out" });
    expect(policy.allowTools).toEqual(["read", "grep", "edit", "write", "orch_ask"]);
  });

  test("no configured allowlist restricts nothing", () => {
    // A hardcoded allowlist is what left workers without grep or subagent tools.
    expect(allowlist()).toBeUndefined();
    expect(allowlist(true)).toBeUndefined();
  });

  test("a configured allowlist always carries orch's own tools", () => {
    const allowed = allowlist(false, ["read", "bash"]);

    expect(allowed).toBe("read,bash,orch_ask");
    expect(allowed).not.toContain("orch_send");
  });

  test("peer tools join the allowlist when the fleet enables them", () => {
    expect(allowlist(true, ["read"])).toBe("read,orch_ask,orch_agents,orch_send,orch_read");
  });
});
