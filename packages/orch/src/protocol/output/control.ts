import { z } from "zod";
import { DELIVERY_ACK } from "../enums.ts";
import { LEASE_RESULT } from "../shapes/spawn.ts";

export const MESSAGE_SENT_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The agent the message was sent to."),
  name: LEASE_RESULT.shape.name.describe("The name of the agent the message was sent to."),
  action: z.enum(["message", "answer"]).describe("Whether the message was a message or an answer."),
  id: z.string().describe("The id of the message delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "MessageSentOutput", description: "A message or answer sent to an agent." });

export const MESSAGE_REFUSED_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The agent the message was refused for."),
  name: LEASE_RESULT.shape.name.describe("The name of the agent the message was refused for."),
  refused: z.string().describe("Why the message was refused."),
}).meta({ id: "MessageRefusedOutput", description: "A message refused for one agent." });

export const DISPATCH_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The agent the dispatch was sent to."),
  name: LEASE_RESULT.shape.name.describe("The name of the agent the dispatch was sent to."),
  action: z.literal("dispatch").describe("The delivery action."),
  id: z.string().describe("The id of the dispatch delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "DispatchOutput", description: "A dispatch delivered to an agent." });

export const PIPE_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The agent the piped text was sent to."),
  name: LEASE_RESULT.shape.name.describe("The name of the agent the piped text was sent to."),
  action: z.literal("pipe").describe("The delivery action."),
  id: z.string().describe("The id of the pipe delivery."),
  ack: DELIVERY_ACK.describe("What the sender learns about delivery at once."),
}).meta({ id: "PipeOutput", description: "Text piped from one agent to another." });

export const MODEL_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The target agent handle or key."),
  name: LEASE_RESULT.shape.name.describe("The target agent's name."),
  requested: z.string().describe("The model requested by the caller."),
  old: z.string().nullable().describe("The model previously set on the agent, or null when unknown."),
  now: z.string().describe("The model now set on the agent."),
  unchanged: z.boolean().describe("Whether the requested model was already set."),
}).meta({ id: "ModelOutput", description: "The result of setting or retaining an agent's model." });

export const CLEAN_OUTPUT = z.strictObject({
  malformed: z.array(z.string().describe("The malformed orphan record path.")).describe("Malformed orphan record paths removed."),
  closed: z.number().describe("The number of queued writes closed."),
  removed: z.array(z.string().describe("The removed dead agent directory path.")).describe("Dead agent directory paths removed."),
  worktrees: z.number().describe("The number of orphan worktrees found."),
}).meta({ id: "CleanOutput", description: "The malformed records, writes, agent directories and worktrees cleaned." });

export const LEASE_RELEASE_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The agent whose lease was released."),
  name: LEASE_RESULT.shape.name.describe("The agent's name."),
  released: z.boolean().describe("Whether a lease was released."),
}).meta({ id: "LeaseReleaseOutput", description: "The result of releasing an agent lease." });

export const ORPHAN_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The orphan agent's id."),
  name: LEASE_RESULT.shape.name.describe("The orphan agent's name."),
}).meta({ id: "OrphanOutput", description: "One orphan agent available to adopt." });

export const ADOPT_LIST_OUTPUT = z.strictObject({
  orphans: z.array(ORPHAN_OUTPUT).describe("Orphan agents available to adopt."),
}).meta({ id: "AdoptListOutput", description: "The orphan agents available to adopt." });

export const ADOPT_OUTPUT = z.strictObject({
  adopted: z.array(ORPHAN_OUTPUT).describe("Agents adopted by the caller."),
}).meta({ id: "AdoptOutput", description: "The agents adopted by the caller." });

export const REAP_DEAD_AGENT_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The reaped agent's id."),
  name: LEASE_RESULT.shape.name.describe("The reaped agent's name."),
}).meta({ id: "ReapDeadAgentOutput", description: "One agent reaped by the caller." });

export const REAP_DEAD_OUTPUT = z.array(REAP_DEAD_AGENT_OUTPUT).meta({ id: "ReapDeadOutput", description: "The agents reaped by the caller." });

export const REAP_OUTPUT = z.strictObject({
  target: LEASE_RESULT.shape.id.describe("The reaped agent's id."),
  name: LEASE_RESULT.shape.name.describe("The reaped agent's name."),
  reaped: z.literal(true).describe("Confirms the agent was reaped."),
}).meta({ id: "ReapOutput", description: "One agent reaped by the caller." });

