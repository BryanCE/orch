import { call, printCalls } from "../calls.ts";
import { isThinkingLevel, modelShort, modelSpec, resolveThinking, splitThinkingSuffix } from "../../../src/policy/thinking.ts";
import { THINKING_LEVELS } from "../../../src/types/policy.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";

const levels = [...THINKING_LEVELS];
const values: unknown[] = [undefined, ...levels, "bogus", "", 3, null];
const calls = [
  ...values.map((value) => call("isThinkingLevel", isThinkingLevel, value)),
  ...[
    "provider/model:medium", "model:bogus", ":high", "model:", "plain", "a:b:low", "模型:high",
  ].map((model) => call("splitThinkingSuffix", splitThinkingSuffix, model)),
  ...["provider/model", "model", "/model", "a/b/c"].map((model) => call("modelShort", modelShort, model)),
  call("modelSpec", modelSpec, "model", undefined),
  call("modelSpec", modelSpec, "model", null),
  call("modelSpec", modelSpec, "model", ""),
  call("modelSpec", modelSpec, "model", "high"),
  call("modelSpec", modelSpec, "模型", "medium"),
];

const fallback = "off" as const;
const pickValues: (string | undefined)[] = [undefined, ...levels, "bogus"];
const overrideValues: OrchSettings["defaults"]["thinking_by_harness"][] = [
  {},
  ...levels.map((level) => ({ pi: level })),
  { claude: "high" },
];
for (const flag of pickValues) {
  for (const modelSuffix of pickValues) {
    for (const thinking_by_harness of overrideValues) {
      const settings: Pick<OrchSettings, "defaults"> = { defaults: { forms: {}, extensions: {}, models: {}, thinking: fallback, thinking_by_harness, worktree: false } };
      calls.push(call("resolveThinking", resolveThinking, { flag, modelSuffix, harness: "pi", settings }));
    }
  }
}

printCalls(calls);
