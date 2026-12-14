import { call, printCalls } from "../calls.ts";
import { codexAdapter } from "../../../src/adapters/codex.ts";
import type { MessageRequest, SpawnOpts, StateDetectionInput } from "../../../src/types/adapter.ts";
import type { WorkerPolicy } from "../../../src/types/policy.ts";

function policy(overrides: Partial<WorkerPolicy>): WorkerPolicy {
  return { inheritMcp: true, inheritSkills: true, builtinTools: true, allowTools: [], compactAtTokens: {}, readOnly: null, ...overrides };
}

const launches: SpawnOpts[] = [
  {},
  { model: "gpt-5.5" },
  { model: "gpt-5.5", workers: policy({ inheritSkills: false }) },
  { model: "gpt-5.5", workers: policy({ compactAtTokens: { codex: { "gpt-5.5": 120000 } } }) },
  { model: "other", workers: policy({ compactAtTokens: { codex: { "gpt-5.5": 120000 } } }) },
  { workers: policy({ compactAtTokens: { codex: { "gpt-5.5": 120000 } } }) },
  { model: "gpt-5.5", worker: true, workers: policy({ inheritMcp: false, inheritSkills: false, compactAtTokens: { codex: { "gpt-5.5": 90000 } } }) },
];
const messages: MessageRequest[] = [
  { key: "agent-key", text: "hello" },
  { key: "agent-key", text: "hello", opts: { env: { CODEX_SESSION_ID: "sess-1" } } },
  { key: "agent-key", text: "hello", opts: { env: { CODEX_SESSION_ID: "" } } },
  { key: "agent-key", text: "hello", opts: { env: { CODEX_INTERACTIVE: "1" } } },
  { key: "agent-key", text: "hello", opts: { env: { CODEX_INTERACTIVE: "1", CODEX_SESSION_ID: "sess-2" } } },
  { key: "agent-key", text: "hello", opts: { env: { CODEX_INTERACTIVE: "0" } } },
];
const states: StateDetectionInput[] = [{}, { signal: "SIGTERM" }, { exitCode: 0 }, { exitCode: 1 }];

printCalls([
  ...launches.map((opts) => call("interactiveArgv", (spawn: SpawnOpts) => codexAdapter.interactiveArgv(spawn), opts)),
  ...launches.map((opts) => call("headlessCmd", (prompt: string, spawn: SpawnOpts) => codexAdapter.headlessCmd(prompt, spawn), "do the work", opts)),
  ...messages.map((request) => call("message", (value: MessageRequest) => codexAdapter.message(value), request)),
  ...states.map((input) => call("detectState", (value: StateDetectionInput) => codexAdapter.detectState(value), input)),
  call("acpArgv", (spawn: SpawnOpts) => codexAdapter.acp.argv(spawn), {}),
  call("acpEnv", (spawn: SpawnOpts) => codexAdapter.acp.env(spawn), {}),
]);
