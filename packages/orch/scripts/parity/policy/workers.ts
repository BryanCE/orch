import { call, printCalls } from "../calls.ts";
import { allAdapters } from "../../../src/adapters/registry.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import { compactionArgs, contextArgv, isWorkerLaunch, ORCH_TOOLS, policyEnv, policyEnvNames, policyTools, readOnlyPolicy, roleEnv, WORKER_ENV, workerPolicyFrom } from "../../../src/policy/workers.ts";
import type { ContextSwitches, WorkerPolicy } from "../../../src/types/policy.ts";
import type { ToolVocabulary } from "../../../src/policy/read-only.ts";

const baseSettings = settingsFixtureValue();
const settings = { ...baseSettings, fleet: { ...baseSettings.fleet, worker_peer_tools: true } };
const tools: ToolVocabulary = { reads: ["read"], writes: ["write"], pathField: "path", shells: ["shell"] };
const readOnly = { out: "/tmp/out" };
const switches: ContextSwitches = { mcp: ["--no-mcp"], skills: ["--no-skills"], lead: ["--no-lead"] };
const policy: WorkerPolicy = { inheritMcp: false, inheritSkills: true, builtinTools: true, allowTools: ["read"], compactAtTokens: {}, readOnly: null };
const adapter = allAdapters()[0];
if (adapter === undefined) throw new Error("adapter registry is empty");
printCalls([
  call("WORKER_ENV", () => WORKER_ENV), call("ORCH_TOOLS", () => ORCH_TOOLS),
  ...[{}, { ORCH_WORKER: "1" }, { ORCH_WORKER: "0" }].map((env) => call("isWorkerLaunch", isWorkerLaunch, env)),
  ...[true, false].map((leads) => call("roleEnv", roleEnv, leads)),
  call("policyTools", policyTools, policy), call("policyTools", policyTools, { ...policy, allowTools: [] }),
  call("workerPolicyFrom", workerPolicyFrom, settings),
  call("readOnlyPolicy", readOnlyPolicy, settings, readOnly, tools),
  ...[{}, { workers: policy }, { workers: policy, worker: true }].map((opts) => call("contextArgv", contextArgv, switches, opts)),
  call("compactionArgs", compactionArgs, adapter, { workers: policy }),
  call("policyEnv", policyEnv, adapter, undefined, policy),
  call("policyEnvNames", policyEnvNames, adapter),
  call("policyEnv", policyEnv, adapter, undefined, undefined),
]);
