import { call, printCalls } from "../calls.ts";
import { claudeAdapter } from "../../../src/adapters/claude.ts";
import { THINKING_LEVELS } from "../../../src/types/policy.ts";
import type { LifecycleVerb, MessageRequest, ModelCatalogue, SpawnOpts } from "../../../src/types/adapter.ts";
import type { WorkerPolicy } from "../../../src/types/policy.ts";

function policy(overrides: Partial<WorkerPolicy>): WorkerPolicy {
  return { inheritMcp: true, inheritSkills: true, builtinTools: true, allowTools: [], compactAtTokens: {}, readOnly: null, ...overrides };
}

function models(stdout: string) {
  const catalogue: ModelCatalogue = { read: () => stdout, warm: () => Promise.resolve(), forget: () => undefined };
  return claudeAdapter.models.listModels(catalogue);
}

const launches: SpawnOpts[] = [
  {},
  { model: "sonnet" },
  { thinking: "high" },
  { model: "opus", thinking: "off" },
  { workers: policy({ inheritMcp: false }) },
  { workers: policy({ inheritSkills: false }) },
  { worker: true, workers: policy({ inheritMcp: false, inheritSkills: false }) },
  { worker: true, workers: policy({}) },
  { workers: policy({ readOnly: { out: null } }) },
  { workers: policy({ readOnly: { out: "/out" } }), model: "sonnet", thinking: "medium" },
];
const answer = JSON.stringify({ type: "control_response", response: { response: { models: [
  { value: "sonnet", displayName: "Sonnet", resolvedModel: "claude-sonnet-4" },
  { value: "opus", displayName: "", resolvedModel: "opus" },
  { value: "haiku" },
  { value: "" },
  { displayName: "No value" },
  3,
] } } });
const verbs: LifecycleVerb[] = ["reset", "reload", "restart"];
const message: MessageRequest = { key: "agent-key", text: "hello" };

printCalls([
  ...launches.map((opts) => call("interactiveArgv", (spawn: SpawnOpts) => claudeAdapter.interactiveArgv(spawn), opts)),
  ...launches.map((opts) => call("headlessCmd", (prompt: string, spawn: SpawnOpts) => claudeAdapter.headlessCmd(prompt, spawn), "do the work", opts)),
  call("message", (request: MessageRequest) => claudeAdapter.message(request) ?? null, message),
  ...verbs.map((verb) => call("lifecycleCmd", (value: LifecycleVerb) => claudeAdapter.lifecycleControl.lifecycleCmd(value) ?? null, verb)),
  ...THINKING_LEVELS.map((level) => call("launchArgs", (value: (typeof THINKING_LEVELS)[number]) => claudeAdapter.thinking.launchArgs(value), level)),
  call("listModels", models, ""),
  call("listModels", models, "not json\n{\"type\":\"other\"}"),
  call("listModels", models, "control_response but not json"),
  call("listModels", models, JSON.stringify({ type: "control_response", response: { response: {} } })),
  call("listModels", models, `noise\n${answer}\n`),
]);
