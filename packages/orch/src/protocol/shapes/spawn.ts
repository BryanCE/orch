import { ADAPTER_ID, THINKING_LEVEL, WORKTREE_PROVIDER } from "../enums.ts";
import { LANE } from "../lane.ts";
import { HOSTED_PROCESS } from "./caller.ts";
import { AGENT_VIEW } from "./fleet.ts";
import { HOST_ID } from "./host.ts";
import { namedId, nonBlank, union, positiveInt } from "./text.ts";
import { z } from "zod";

export const agentWorktreeSchema = z.strictObject({
  path: z.string().describe("Filesystem path of the worktree directory."),
  branch: z.string().describe("Name of the git branch checked out in the worktree."),
  base: z.string().describe("Ref the worktree's branch was created from."),
  provider: WORKTREE_PROVIDER,
}).meta({ id: "AgentWorktree", description: "The git worktree an agent runs in: its path, its branch, the base it was cut from, and the provider that made it." });

const READ_ONLY_SPAWN = z.strictObject({
  out: nonBlank.nullable().describe("The one directory the read-only agent may write in, absolute, or null for none."),
}).meta({ id: "ReadOnlySpawn", description: "A read-only agent's scope: the one directory it may write in, absolute, or null for none." });

export const ORIGIN_DECISION = union("decision", [
  z.strictObject({
    decision: z.literal("approve").describe("Discriminator: the human approves the request."),
    ttlMs: positiveInt.describe("How long the approval lasts, in milliseconds."),
  }).meta({ id: "OriginDecisionApprove", description: "The human approves a request held by a linked host for this host's work, for the stated duration." }),
  z.strictObject({ decision: z.literal("deny").describe("Discriminator: the human denies the request.") }).meta({ id: "OriginDecisionDeny", description: "The human denies a request held by a linked host for this host's work." }),
], "OriginDecision", "The human's decision on a request a linked host holds for this host's work: approve for `ttlMs`, or deny.");

export const RELAUNCH = z.strictObject({
  harnessId: nonBlank.describe("Id of the harness the restarted agent launches on."),
  extension: nonBlank.describe("Name of the orch extension that drives the restarted agent's harness."),
  model: nonBlank.describe("The model the restarted agent runs on."),
  thinking: THINKING_LEVEL,
}).meta({ id: "Relaunch", description: "The harness and tuning a restart relaunches an agent on." });

export const SPAWN_REGISTRATION = z.strictObject({
  form: AGENT_VIEW.shape.form.unwrap(),
  extension: z.string().optional().describe("Name of the orch extension that drives the agent's harness, when one is set."),
  key: nonBlank.describe("The key that identifies the agent on the daemon."),
  harnessId: nonBlank.describe("Id of the harness the agent runs on."),
  backendId: nonBlank.optional().describe("Id of the plexer backend that holds the agent, when it is placed."),
  placed: z.boolean().describe("True when the agent is placed in a plexer pane."),
  handle: z.string().optional().describe("The plexer handle of the agent's pane, when it has one."),
  cwd: z.string().describe("Working directory the agent runs in."),
  project: z.string().nullable().describe("Name of the project the agent belongs to, or null for none."),
  name: nonBlank.describe("The name the agent is known by."),
  space: z.string().optional().describe("Name of the space the agent is grouped under, when one is set."),
  model: z.string().describe("The model the agent runs on."),
  thinking: THINKING_LEVEL.optional(),
  spawner: z.string().nullable().describe("Name of the agent that spawned this one, or null when none did."),
  owner: z.string().optional().describe("Name of the agent that owns this one, when one is recorded."),
  worktree: agentWorktreeSchema.optional(),
  readOnly: READ_ONLY_SPAWN.optional(),
  worker: z.boolean().optional().describe("True when the agent is an orch worker reporting to a lead orch."),
  lane: LANE.optional().describe("The lane the agent works in, when one is set."),
  origin: z.strictObject({
    askedBy: HOST_ID,
    spawner: z.string().nullable().describe("Name of the agent on the asking host that requested the spawn, or null for none."),
  }).optional().describe("Where a spawn requested from a linked host came from, when it came from one."),
  process: HOSTED_PROCESS,
  now: z.number().optional().describe("Epoch milliseconds the registration is stamped with, when the caller supplies one."),
}).meta({ description: "The one record a placed spawn states, over the wire: the same shape as {@link SpawnRegistration}, checked field by field at the daemon." });
export type SpawnRegistration = z.infer<typeof SPAWN_REGISTRATION>;

export const LEASE_RESULT = z.strictObject({
  ...namedId("Id of the agent the lease operation acted on.", "Name of the agent the lease operation acted on."),
}).meta({ id: "LeaseResult", description: "One agent a lease operation acted on, named by its id and name." });

export const SPAWN_AGENT = z.strictObject({
  name: nonBlank.describe("The name to give the launched agent."),
  harness: ADAPTER_ID,
  model: nonBlank.describe("The model the launched agent runs on."),
  thinking: THINKING_LEVEL,
  prompt: z.string().nullable().describe("The prompt the launched agent starts with, or null when it starts with none."),
  readOnly: READ_ONLY_SPAWN.nullable(),
}).meta({ id: "SpawnAgent", description: "One agent a spawn launches. `readOnly` is set for a read-only agent, with the one directory it may write in, absolute, or null for none." });

export const SPAWN_WORKTREE = z.strictObject({ provider: WORKTREE_PROVIDER }).meta({ id: "SpawnWorktree", description: "The worktree a launch asked for: the provider that makes it. orchd adds its own worktree settings." });

export function spawnedAgentFields(keyDescription: string, handleDescription: string, nameDescription: string, cwdDescription: string, branchDescription: string) {
  return {
    key: z.string().describe(keyDescription),
    handle: z.string().describe(handleDescription),
    name: z.string().describe(nameDescription),
    cwd: z.string().describe(cwdDescription),
    branch: z.string().nullable().describe(branchDescription),
  };
}

export function spawnedPane(keyDescription: string, handleDescription: string, id: string, description: string) {
  return z.strictObject({
    key: z.string().describe(keyDescription),
    handle: z.string().describe(handleDescription),
  }).meta({ id, description });
}

export const SPAWNED_AGENT = z.strictObject({
  ...spawnedAgentFields("The key the started agent is registered under.", "The handle the started agent is reached by.", "The name of the started agent.", "Working directory the started agent runs in.", "Git branch the agent's worktree is on, or null when it has no worktree."),
  harness: ADAPTER_ID,
  model: z.string().describe("The model the started agent runs on."),
  thinking: THINKING_LEVEL,
}).meta({ id: "SpawnedAgent", description: "One agent a spawn or tile started: where it landed and the tuning it launched on." });

/** What says an agent came up: its link attaching, or the status its hooks report on start. */
export const STARTUP_SIGNAL = z.enum(["bridge", "start"]).meta({ id: "StartupSignal", description: "What says an agent came up: bridge for its link attaching, start for the status its hooks report on start." });

export type StartupSignal = z.infer<typeof STARTUP_SIGNAL>;

export const HARNESS_TRAITS = z.strictObject({
  id: ADAPTER_ID,
  startup: STARTUP_SIGNAL.nullable().describe("What says an agent of the harness came up: bridge for its link attaching, start for the status its hooks report on start, or null when it gives no signal."),
  takesModel: z.boolean().describe("True when the harness's running sessions take a model pin."),
}).meta({ id: "HarnessTraits", description: "What the CLI needs to know of a harness after a launch: what says an agent of it came up (its link attaching, or the status its hooks report on start; null when it gives no signal), and whether its running sessions take a model pin." });

export type HarnessTraits = z.infer<typeof HARNESS_TRAITS>;

export const BACKEND_GROUP = z.strictObject({
  id: z.string().describe("Id of the group as the plexer reports it."),
  label: z.string().nullable().describe("Label the plexer shows for the group, or null when it has none."),
  workspace: z.string().nullable().describe("Workspace the group belongs to, or null when the plexer reports none."),
  focused: z.boolean().describe("True when the group is the plexer's focused one."),
  number: z.number().nullable().describe("The group's position number in the plexer, or null when it has none."),
  placementCount: z.number().nullable().describe("How many agent placements the group holds, or null when the plexer does not report it."),
  status: z.string().nullable().describe("Status the plexer reports for the group, or null when it reports none."),
}).meta({ id: "BackendGroup", description: "A tab of the caller's plexer, as the plexer lists it." });
/** One group (a plexer's tab or window) reported by a backend. */
export type BackendGroup = z.infer<typeof BACKEND_GROUP>;

export function environmentAnswerFields(reasonDescription: string, textDescription: string) {
  return {
    reason: z.literal("no-environment-role").describe(reasonDescription),
    text: z.string().describe(textDescription),
  };
}

export const ENVIRONMENT_ANSWER = z.strictObject({
  outcome: z.literal("answer").describe("Discriminator: the spawn answered instead of launching."),
  ...environmentAnswerFields("Why the spawn answered: the caller holds no environment role.", "The text the answer gives the caller."),
}).meta({ id: "EnvironmentAnswer", description: "The answer a spawn gives, in place of a launch, when the caller holds no environment role." });

export const SPAWNED = z.strictObject({
  outcome: z.literal("spawned").describe("Discriminator: the spawn launched a fleet."),
  backend: z.string().describe("Id of the plexer backend the fleet was launched into."),
  headless: z.boolean().describe("True when the fleet is placed nowhere, so each agent's key is its handle."),
  host: z.string().nullable().describe("Id of the host the agents run on, or null when none is named."),
  tab: z.string().nullable().describe("Id of the plexer tab the fleet landed in, or null when it has none."),
  requested: positiveInt.describe("How many agents the spawn asked to launch."),
  agents: z.array(SPAWNED_AGENT).describe("The agents the spawn started, one entry each."),
  panes: z.array(spawnedPane("The key of the agent the pane shows.", "The plexer handle of the pane.", "SpawnedPane", "A pane on this machine that shows one agent a launch started.")).describe("This machine's panes showing agents on the launch's host, one entry each."),
  harnesses: z.array(HARNESS_TRAITS).describe("The traits of each harness the launch used."),
  notes: z.array(z.string()).describe("The lines the launch reports, in order."),
}).meta({ id: "Spawned", description: "A fleet a spawn launched. `headless`: placed nowhere, so each agent's key is its handle. `notes` are the lines the launch reports in order. `panes` are this machine's panes showing agents on `host`." });

export const HARNESS_MODEL = z.strictObject({
  spec: z.string().describe("The model spec the harness takes to launch the model."),
  label: z.string().optional().describe("Label people read for the model, when the harness gives one."),
  resolved: z.string().optional().describe("The model id the spec resolves to, when it is known."),
}).meta({ id: "HarnessModel", description: "One model a harness can run, named by the spec the harness takes, with an optional label and the id it resolves to." });
/**
 * Contract implemented by each agent CLI adapter.
 *
 * Adapters translate agent-native behavior into orch's presence protocol;
 * core commands must continue to consume presence data rather than native formats.
 */
/** One model a harness can run, reported in orch's vocabulary rather than the harness's. */
export type HarnessModel = z.infer<typeof HARNESS_MODEL>;
