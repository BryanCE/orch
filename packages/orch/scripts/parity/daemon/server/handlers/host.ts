#!/usr/bin/env bun
/** Records missing-host and unknown-agent refusals without opening a link.
 * SKIP: driveOnHost needs a live peer; agentReaderOf and readAgentAnywhere require a placed agent and its process or log.
 */
import { atAgentHost, checkHost, forgetHost, readAgentAnywhere } from "../../../../../src/daemon/server/handlers/host.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const calls = [
  await callAsync("checkHost", (params: ParamsOf<"host-check">) => checkHost(state, params), { name: "ghost" }),
  call("forgetHost", (params: ParamsOf<"host-forget">) => forgetHost(state, params), { name: "ghost" }),
  await callAsync("atAgentHost", (key: string) => atAgentHost(state, key, { here: (agent) => agent.id, there: () => Promise.resolve("unreachable") }), "ghost"),
  await callAsync("atAgentHost", (key: string) => atAgentHost(state, key, { here: (agent) => agent.id, there: () => Promise.resolve("unreachable") }), "worker-a"),
  await callAsync("readAgentAnywhere", (params: ParamsOf<"agent-read">) => readAgentAnywhere(state, params), {
    key: "worker-a", caller: { launch: "worker-a", session: null, pid: 1 }, read: { kind: "result" },
  }),
];
printCalls(calls);
