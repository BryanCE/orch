#!/usr/bin/env bun
/** Records adapter and backend route resolution from the seeded store. An adapter is recorded by its
 *  id: the rest of it is functions. */
import { resolveTargetAdapter, resolveTargetRoute } from "../../../../src/control/dispatch.ts";
import { hereAgentIfAny } from "../../../../src/process-place.ts";
import { agentIdFromRow } from "../../../../src/shared/agent-id.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const worker = hereAgentIfAny(orchDir, "worker-a");
const lead = hereAgentIfAny(orchDir, "lead");
if (worker === null || lead === null) throw new Error("seeded agents are not here");

printCalls([
  call("resolveTargetAdapter", (agent: typeof worker.id) => resolveTargetAdapter(orchDir, agent)?.id ?? null, worker.id),
  call("resolveTargetAdapter", (agent: typeof lead.id) => resolveTargetAdapter(orchDir, agent)?.id ?? null, lead.id),
  call("resolveTargetAdapter", (agent: typeof worker.id) => resolveTargetAdapter(orchDir, agent)?.id ?? null, agentIdFromRow("nobody")),
  call("resolveTargetRoute", (agent: typeof worker) => resolveTargetRoute(orchDir, agent), worker),
  call("resolveTargetRoute", (agent: typeof lead) => resolveTargetRoute(orchDir, agent), lead),
]);
