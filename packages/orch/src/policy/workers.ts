import { NO_COMPACTION } from "../shared/harness.ts";
import type { AgentAdapter, CompactionLaunch, SpawnOpts } from "../types/adapter.ts";
import type { ContextSwitches, WorkerPolicy } from "../types/policy.ts";
import type { OrchSettings } from "../types/settings.ts";
import { OUT_DIR_ENV, READ_ONLY_ENV, readOnlyEnv, readOnlyTools, type ReadOnly, type ToolVocabulary } from "./read-only.ts";

/** Env var orchd sets on a launch that may not spawn: a worker, whose session leaves out the
 *  tools that drive or watch other agents. A session orch did not launch is a lead. */
export const WORKER_ENV = "ORCH_WORKER";

/** Whether this process was launched as a worker. */
export function isWorkerLaunch(env: NodeJS.ProcessEnv): boolean {
  return env[WORKER_ENV] === "1";
}

/** The env that tells a launched process its role: set for a worker, absent for a lead. */
export function roleEnv(leads: boolean): Readonly<Record<string, string>> {
  return leads ? {} : { [WORKER_ENV]: "1" };
}

/** Orch's own tools, always available — they are how a worker talks back. */
const ORCH_BASE_TOOLS = ["orch_ask"] as const;

/** Peer-messaging tools, added when `fleet.worker_peer_tools` is on. */
const ORCH_PEER_TOOLS = ["orch_agents", "orch_send", "orch_read"] as const;

/** Every tool orch itself registers in a worker. None of them changes a file. */
export const ORCH_TOOLS: readonly string[] = [...ORCH_BASE_TOOLS, ...ORCH_PEER_TOOLS];

/** Orch's own tools for a worker under these settings. */
function orchTools(settings: OrchSettings): readonly string[] {
  return [...ORCH_BASE_TOOLS, ...(settings.fleet.worker_peer_tools ? ORCH_PEER_TOOLS : [])];
}

/** The tool allowlist a policy launches under, or undefined for no restriction. */
export function policyTools(policy: WorkerPolicy): string | undefined {
  return policy.allowTools.length ? policy.allowTools.join(",") : undefined;
}

/** Resolve the worker policy from loaded settings. */
export function workerPolicyFrom(settings: OrchSettings): WorkerPolicy {
  const { workers } = settings;
  return {
    inheritMcp: workers.inherit_mcp,
    inheritSkills: workers.inherit_skills,
    builtinTools: workers.builtin_tools,
    // An allowlist that omitted orch's tools would mute the worker, so they join it.
    allowTools: workers.allow_tools.length ? [...new Set([...workers.allow_tools, ...orchTools(settings)])] : [],
    compactAtTokens: workers.compact_at_tokens,
    readOnly: null,
  };
}

/** The policy of a read-only worker: its harness's tools that read, the two that write when it
 *  has an output directory, and orch's own. No MCP server. The built-ins stay on, because the
 *  allowlist names the ones the worker keeps. */
export function readOnlyPolicy(settings: OrchSettings, readOnly: ReadOnly, tools: ToolVocabulary): WorkerPolicy {
  return {
    ...workerPolicyFrom(settings),
    inheritMcp: false,
    builtinTools: true,
    allowTools: [...readOnlyTools(tools, readOnly), ...orchTools(settings)],
    readOnly,
  };
}

/** The flags that keep what a launch's policy does not inherit, and a worker's lead tools, out of its context. No policy, no flags. */
export function contextArgv(switches: ContextSwitches, opts: Pick<SpawnOpts, "workers" | "worker">): string[] {
  const policy = opts.workers;
  if (policy === undefined) return [];
  return [...(policy.inheritMcp ? [] : switches.mcp), ...(policy.inheritSkills ? [] : switches.skills), ...(opts.worker === true ? switches.lead : [])];
}

/** What a launch adds for its harness's compaction point, or nothing when none is set. */
function compactionLaunch(adapter: AgentAdapter, model: string | undefined, policy: WorkerPolicy | undefined): CompactionLaunch {
  const points = policy?.compactAtTokens[adapter.id];
  return points === undefined || adapter.compaction === null ? NO_COMPACTION : adapter.compaction.launch(points, model);
}

/** The env a launch's policy sets: its compaction point, and what tells a read-only worker's process what it is. */
export function policyEnv(adapter: AgentAdapter, model: string | undefined, policy: WorkerPolicy | undefined): Readonly<Record<string, string>> {
  const readOnly = policy === undefined ? null : policy.readOnly;
  return { ...compactionLaunch(adapter, model, policy).env, ...(readOnly === null ? {} : readOnlyEnv(readOnly)) };
}

/** Every env name a launch policy can set for `adapter`'s harness: its compaction point's names,
 *  the read-only names and the role name. A relaunch into a running shell removes the ones its env leaves out. */
export function policyEnvNames(adapter: AgentAdapter): readonly string[] {
  return [...(adapter.compaction?.envNames ?? []), READ_ONLY_ENV, OUT_DIR_ENV, WORKER_ENV];
}

/** The launch arguments that set a launch's compaction point. */
export function compactionArgs(adapter: AgentAdapter, opts: Pick<SpawnOpts, "model" | "workers">): readonly string[] {
  return compactionLaunch(adapter, opts.model, opts.workers).args;
}
