#!/usr/bin/env bun
/** Records lifecycle store handlers refusing unknown agent keys.
 * SKIP: spawn, control, close, clear and relaunch exports need a live agent; wait and linked-host exports need active waiters or peers.
 */
import { listPendingQuestions, moveHandle, recordAgentQuestion } from "../../../../../src/daemon/server/handlers/lifecycle.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, callAsync, printCalls } from "../../../calls.ts";
import { scratchState } from "../parity-state.ts";

const { orchDir, state } = scratchState();
printCalls([
  call("moveHandle", (params: ParamsOf<"set-handle">) => moveHandle(orchDir, params), { target: "ghost", handle: "pane-1" }),
  call("moveHandle", (params: ParamsOf<"set-handle">) => moveHandle(orchDir, params), { target: "worker-a", handle: "pane-worker-a" }),
  call("recordAgentQuestion", (params: ParamsOf<"question">) => recordAgentQuestion(orchDir, params), {
    notice: "question", agentId: "ghost", questionId: "question-1", question: "Ready?", askedAt: 100, options: [],
  }),
  call("recordAgentQuestion", (params: ParamsOf<"question">) => recordAgentQuestion(orchDir, params), {
    notice: "question", agentId: "worker-a", questionId: "question-worker-a", question: "Ready to continue?", askedAt: 101, options: [],
  }),
  await callAsync("listPendingQuestions", (params: ParamsOf<"questions">) => listPendingQuestions(state, params), {
    caller: { launch: "lead", session: null, pid: 1 },
  }),
]);
