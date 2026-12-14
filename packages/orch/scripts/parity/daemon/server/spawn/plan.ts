#!/usr/bin/env bun
import { headlessBackend } from "../../../../../src/backends/registry.ts";
import { localAgentPlan } from "../../../../../src/daemon/server/spawn/plan.ts";
import type { SpawnAgentPlan } from "../../../../../src/daemon/server/spawn/plan.ts";
import { call, printCalls } from "../../../calls.ts";

const base: SpawnAgentPlan = {
  name: "worker-a", adapter: "pi", backend: headlessBackend,
  model: "", thinking: "off", prompt: null, requestedForm: null, readOnly: null, form: null,
};
printCalls([
  call("localAgentPlan", (name: string, form: SpawnAgentPlan["form"]) => localAgentPlan({ ...base, name, form }), "worker-a", null),
]);
