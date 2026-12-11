import { ADAPTER_ID, THINKING_LEVEL, WORKTREE_PROVIDER } from "../enums.ts";
import { LANE } from "../lane.ts";
import { HOSTED_PROCESS } from "./caller.ts";
import { AGENT_VIEW } from "./fleet.ts";
import { HOST_ID } from "./host.ts";
import { nonBlank } from "./text.ts";
import { z } from "zod";

export const agentWorktreeSchema = z.object({ path: z.string(), branch: z.string(), base: z.string(), provider: WORKTREE_PROVIDER }).meta({ id: "AgentWorktree" });

/** A read-only agent's scope: the one directory it may write in, absolute, or null for none. */
const READ_ONLY_SPAWN = z.object({ out: nonBlank.nullable() }).meta({ id: "ReadOnlySpawn" });

/** The human's decision on a request a linked host holds for this host's work: approve for `ttlMs`, or deny. */
export const ORIGIN_DECISION = z.discriminatedUnion("decision", [
  z.object({ decision: z.literal("approve"), ttlMs: z.number().int().positive() }),
  z.object({ decision: z.literal("deny") }),
]);

/** The harness and tuning a restart relaunches an agent on. */
export const RELAUNCH = z.object({
  harnessId: nonBlank,
  extension: nonBlank,
  model: nonBlank,
  thinking: THINKING_LEVEL,
}).meta({ id: "Relaunch" });

/** The one record a placed spawn states, over the wire: the same shape as
 *  {@link SpawnRegistration}, checked field by field at the daemon. */
export const SPAWN_REGISTRATION = z.object({
  form: AGENT_VIEW.shape.form.unwrap(),
  extension: z.string().optional(),
  key: nonBlank,
  harnessId: nonBlank,
  backendId: nonBlank.optional(),
  placed: z.boolean(),
  handle: z.string().optional(),
  cwd: z.string(),
  project: z.string().nullable(),
  name: nonBlank,
  space: z.string().optional(),
  model: z.string(),
  thinking: THINKING_LEVEL.optional(),
  spawner: z.string().nullable(),
  owner: z.string().optional(),
  worktree: agentWorktreeSchema.optional(),
  readOnly: READ_ONLY_SPAWN.optional(),
  worker: z.boolean().optional(),
  lane: LANE.optional(),
  origin: z.object({ askedBy: HOST_ID, spawner: z.string().nullable() }).optional(),
  process: HOSTED_PROCESS,
  now: z.number().optional(),
});
export type SpawnRegistration = z.infer<typeof SPAWN_REGISTRATION>;

export const LEASE_RESULT = z.object({ id: z.string(), name: z.string() }).meta({ id: "LeaseResult" });

/** One agent a spawn launches. `readOnly` is set for a read-only agent, with the one directory it may write in, absolute, or null for none. */
export const SPAWN_AGENT = z.object({ name: nonBlank, harness: ADAPTER_ID, model: nonBlank, thinking: THINKING_LEVEL, prompt: z.string().nullable(), readOnly: READ_ONLY_SPAWN.nullable() }).meta({ id: "SpawnAgent" });

/** The worktree a launch asked for: the provider that makes it. orchd adds its own worktree settings. */
export const SPAWN_WORKTREE = z.object({ provider: WORKTREE_PROVIDER }).meta({ id: "SpawnWorktree" });

/** One agent a spawn or tile started: where it landed and the tuning it launched on. */
export const SPAWNED_AGENT = z.object({
  key: z.string(),
  handle: z.string(),
  name: z.string(),
  cwd: z.string(),
  branch: z.string().nullable(),
  harness: ADAPTER_ID,
  model: z.string(),
  thinking: THINKING_LEVEL,
}).meta({ id: "SpawnedAgent" });

/** What the CLI needs to know of a harness after a launch: what says an agent of it came up (its
 *  link attaching, or the status its hooks report on start; null when it gives no signal), and
 *  whether its running sessions take a model pin. */
export const HARNESS_TRAITS = z.object({ id: ADAPTER_ID, startup: z.enum(["bridge", "start"]).nullable(), takesModel: z.boolean() }).meta({ id: "HarnessTraits" });

export type HarnessTraits = z.infer<typeof HARNESS_TRAITS>;

/** A tab of the caller's plexer, as the plexer lists it. */
export const BACKEND_GROUP = z.object({
  id: z.string(),
  label: z.string().nullable(),
  workspace: z.string().nullable(),
  focused: z.boolean(),
  number: z.number().nullable(),
  placementCount: z.number().nullable(),
  status: z.string().nullable(),
}).meta({ id: "BackendGroup" });
/** One group (a plexer's tab or window) reported by a backend. */
export type BackendGroup = z.infer<typeof BACKEND_GROUP>;

export const ENVIRONMENT_ANSWER = z.object({ outcome: z.literal("answer"), reason: z.literal("no-environment-role"), text: z.string() }).meta({ id: "EnvironmentAnswer" });

/** A fleet a spawn launched. `headless`: placed nowhere, so each agent's key is its handle.
 *  `notes` are the lines the launch reports in order. `panes` are this machine's panes showing
 *  agents on `host`. */
export const SPAWNED = z.object({
  outcome: z.literal("spawned"),
  backend: z.string(),
  headless: z.boolean(),
  host: z.string().nullable(),
  tab: z.string().nullable(),
  requested: z.number().int().positive(),
  agents: z.array(SPAWNED_AGENT),
  panes: z.array(z.object({ key: z.string(), handle: z.string() })),
  harnesses: z.array(HARNESS_TRAITS),
  notes: z.array(z.string()),
}).meta({ id: "Spawned" });

export const HARNESS_MODEL = z.object({ spec: z.string(), label: z.string().optional(), resolved: z.string().optional() }).meta({ id: "HarnessModel" });
/**
 * Contract implemented by each agent CLI adapter.
 *
 * Adapters translate agent-native behavior into orch's presence protocol;
 * core commands must continue to consume presence data rather than native formats.
 */
/** One model a harness can run, reported in orch's vocabulary rather than the harness's. */
export type HarnessModel = z.infer<typeof HARNESS_MODEL>;
