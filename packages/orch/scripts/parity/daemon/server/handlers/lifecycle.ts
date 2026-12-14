#!/usr/bin/env bun
/** Records lifecycle store handlers refusing unknown agent keys.
 * SKIP: spawn, control, close, clear and relaunch exports need a live agent; wait and linked-host exports need active waiters or peers.
 */
import { moveHandle, recordAgentQuestion } from "../../../../../src/daemon/server/handlers/lifecycle.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

const { orchDir } = seededState();
printCalls([
  call("moveHandle", (params: ParamsOf<"set-handle">) => moveHandle(orchDir, params), { target: "ghost", handle: "pane-1" }),
  call("moveHandle", (params: ParamsOf<"set-handle">) => moveHandle(orchDir, params), { target: "worker-a", handle: "pane-worker-a" }),
  call("recordAgentQuestion", (params: ParamsOf<"question">) => recordAgentQuestion(orchDir, params), {
    notice: "question", agentId: "ghost", questionId: "question-1", question: "Ready?", askedAt: 100, options: [],
  }),
]);
