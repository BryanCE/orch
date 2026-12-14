#!/usr/bin/env bun
/** Seeds a store in a directory, then prints what the owned-agents handler returns from it. The Go
 *  test in packages/orch-go/internal/daemon/server/handlers compares its own answers with this output;
 *  it starts no process. Run with `bun scripts/parity/daemon/server/handlers/owned.ts <empty directory>`.
 *  The fixture's worker-a process is alive in both this script and the Go test, so `live: true`
 *  records answers that depend on a live agent. */
import { ownedAgents } from "../../../../../src/daemon/server/handlers/owned.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  call("ownedAgents", (params: ParamsOf<"owned-agents">) => ownedAgents(state, params), { caller: launched("lead"), live: false }),
  call("ownedAgents", (params: ParamsOf<"owned-agents">) => ownedAgents(state, params), { caller: launched("worker-a"), live: false }),
  call("ownedAgents", (params: ParamsOf<"owned-agents">) => ownedAgents(state, params), { caller: launched("worker-b"), live: false }),
  call("ownedAgents", (params: ParamsOf<"owned-agents">) => ownedAgents(state, params), { caller: launched("lead"), live: true }),
  call("ownedAgents", (params: ParamsOf<"owned-agents">) => ownedAgents(state, params), { caller: launched("worker-a"), live: true }),
]);
