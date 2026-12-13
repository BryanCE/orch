import { call, printCalls } from "../calls.ts";
import { opencodeAdapter } from "../../../src/adapters/opencode.ts";
import type { LifecycleVerb, MessageRequest, ModelCatalogue, ResultExtractionInput, SpawnOpts } from "../../../src/types/adapter.ts";

const catalogue: ModelCatalogue = {
  read: (bin, argv) => bin === "opencode" && argv[0] === "models" ? "provider/model\ninvalid\nother/model-2\n" : "",
  warm: async () => {},
  forget: () => {},
};
const options: SpawnOpts = {};
const states = [
  {},
  { signal: "SIGTERM" },
  { exitCode: 0 },
  { exitCode: 1 },
];
const outputs = [
  "",
  "not json\n{\"type\":\"text\",\"part\":{\"messageID\":\"a\",\"text\":\" first \"}}\n{\"type\":\"text\",\"part\":{\"messageID\":\"b\",\"text\":\"last\"}}\n{\"type\":\"text\",\"part\":{\"messageID\":\"b\",\"text\":\" 東京 \"}}",
  "null\n[]\n{}\n{\"type\":\"other\"}",
  "fallback result",
];

printCalls([
  ...states.map((input) => call("DetectState", opencodeAdapter.detectState, input)),
  ...outputs.map((output) => call("ExtractResult", (input: ResultExtractionInput) => opencodeAdapter.extractResult(input) ?? null, { output })),
  call("InteractiveArgv", opencodeAdapter.interactiveArgv, options),
  call("HeadlessCmd", opencodeAdapter.headlessCmd, "hello", options),
  call("Message", (request: MessageRequest) => opencodeAdapter.message(request) ?? null, { key: "agent", text: "hello" }),
  call("ListModels", opencodeAdapter.listModels, catalogue),
  ...(["reset", "reload", "restart"] satisfies LifecycleVerb[]).map((verb) => call("LifecycleCmd", (value: LifecycleVerb) => opencodeAdapter.lifecycleControl?.lifecycleCmd(value) ?? null, verb)),
  call("ResumeArgv", (opts: SpawnOpts, sessionId: string) => opencodeAdapter.resume?.argv(opts, sessionId), options, "session-id"),
]);
