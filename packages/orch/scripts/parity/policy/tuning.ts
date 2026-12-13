import { call, printCalls } from "../calls.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { NO_TUNING, resolveTuning } from "../../../src/policy/tuning.ts";

const settings = {
  ...SETTINGS_DEFAULTS,
  defaults: {
    ...SETTINGS_DEFAULTS.defaults,
    models: { ...SETTINGS_DEFAULTS.defaults.models, pi: "provider/default" },
    thinking: "medium",
    thinking_by_harness: { ...SETTINGS_DEFAULTS.defaults.thinking_by_harness, pi: "high" },
  },
};
const calls = [
  call("noTuning", () => NO_TUNING),
  call("resolveTuning", resolveTuning, { harness: "pi", settings }),
  call("resolveTuning", resolveTuning, { model: "provider/model:low", harness: "pi", settings }),
  call("resolveTuning", resolveTuning, { model: "provider/model:low", thinking: "high", harness: "pi", settings }),
  call("resolveTuning", resolveTuning, { pinned: { model: "provider/pinned", thinking: "low" }, harness: "pi", settings }),
  call("resolveTuning", resolveTuning, { pinned: { model: null, thinking: null }, harness: "codex", settings }),
  call("resolveTuning", resolveTuning, { model: "模型:high", harness: "pi", settings }),
];
printCalls(calls);
