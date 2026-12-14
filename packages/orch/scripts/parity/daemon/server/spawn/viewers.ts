#!/usr/bin/env bun
import { headlessBackend } from "../../../../../src/backends/registry.ts";
import { AttachCommand, NeedsViewer, ViewerHost } from "../../../../../src/daemon/server/spawn/viewers.ts";
import type { SpawnAgentPlan } from "../../../../../src/daemon/server/spawn/plan.ts";
import { call, printCalls } from "../../../calls.ts";

const tui: SpawnAgentPlan = { name: "worker", adapter: "pi", backend: headlessBackend, model: "", thinking: "", prompt: null, requestedForm: null, readOnly: null, form: "tui" };
const acp: SpawnAgentPlan = { ...tui, form: "acp" };
const far: SpawnAgentPlan = { ...tui, form: null, requestedForm: "tui" };
const linked = { host: { name: "remote" } };
printCalls([
  call("needsViewer", (form: SpawnAgentPlan["form"], requestedForm: SpawnAgentPlan["requestedForm"]) => NeedsViewer({ ...tui, form, requestedForm }), "tui", null),
  call("needsViewer", (form: SpawnAgentPlan["form"], requestedForm: SpawnAgentPlan["requestedForm"]) => NeedsViewer({ ...tui, form, requestedForm }), "acp", null),
  call("needsViewer", (form: SpawnAgentPlan["form"], requestedForm: SpawnAgentPlan["requestedForm"]) => NeedsViewer({ ...tui, form, requestedForm }), null, "tui"),
  call("viewerHost", ViewerHost, linked),
  call("attachCommand", AttachCommand, "/pkg/orch", "worker-a"),
]);
