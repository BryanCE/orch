import { call, printCalls } from "../../calls.ts";
import { codexStateFallback, detectCodexState, extractCodexResult, readCodexSessionView } from "../../../../extensions/codex/events.ts";

const calls = [
  ...[
    undefined,
    "plain output",
    '{"type":"agent-turn-complete"}',
    '{"payload":{"event":{"hook_event_name":"PermissionRequest"}}}',
    '{"type":"turn_complete"}',
  ].map((output) => call("codexStateFallback", codexStateFallback, { output })),
  ...[
    { output: undefined },
    { output: '{"type":"PermissionRequest"}' },
    { output: '{"type":"agent-turn-complete"}', exitCode: 0 },
    { output: '{"type":"agent-turn-complete"}', exitCode: 1 },
    { output: "", exitCode: 0 },
    { output: "", signal: "SIGTERM" },
    { output: "", signal: "" },
    { output: "" },
  ].map((input) => call("detectCodexState", detectCodexState, input)),
  ...[
    { output: '{"last-assistant-message":" notify result "}' },
    { output: '{"event":{"last_assistant_message":"nested"}}' },
    { output: '{"role":"assistant","content":[{"text":"first"},{"output_text":"second"}]}' },
    { output: '{"item":{"type":"agent_message","content":"item result"}}' },
    { output: '{"event":"none"}' },
  ].map((input) => call("extractCodexResult", extractCodexResult, input)),
  call("readCodexSessionView", readCodexSessionView, undefined),
  call("readCodexSessionView", readCodexSessionView, "/no/such/codex-session.jsonl"),
];

printCalls(calls);
