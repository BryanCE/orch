#!/usr/bin/env bun
import { headlessBackend } from "../../../../../src/backends/registry.ts";
import { attachCommand, needsViewer, viewerHost } from "../../../../../src/daemon/server/spawn/viewers.ts";
import type { SpawnAgentPlan } from "../../../../../src/daemon/server/spawn/plan.ts";
import { call, printCalls } from "../../../calls.ts";

const tui: SpawnAgentPlan = { name: "worker", adapter: "pi", backend: headlessBackend, model: "", thinking: "off", prompt: null, requestedForm: null, readOnly: null, form: "tui" };
const linked = { host: { name: "remote" } };
printCalls([
  call("needsViewer", (form: SpawnAgentPlan["form"], requestedForm: SpawnAgentPlan["requestedForm"]) => needsViewer({ ...tui, form, requestedForm }), "tui", null),
  call("needsViewer", (form: SpawnAgentPlan["form"], requestedForm: SpawnAgentPlan["requestedForm"]) => needsViewer({ ...tui, form, requestedForm }), "acp", null),
  call("needsViewer", (form: SpawnAgentPlan["form"], requestedForm: SpawnAgentPlan["requestedForm"]) => needsViewer({ ...tui, form, requestedForm }), null, "tui"),
  call("viewerHost", viewerHost, linked),
  call("attachCommand", (key: string) => attachCommand(key).map((part, index) => index === 0 ? "<entrypoint>" : part), "worker-a"),
]);
