import { call, printCalls } from "../calls.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import { requestedModel, resolveTuningOrDie } from "../../../src/shared/tuning.ts";

const settings = settingsFixtureValue({ defaults: { models: { pi: "provider/default" }, thinking: "medium", thinking_by_harness: { pi: "high" } } });
const flags = { modelFlag: "provider/model:low", thinkingFlag: undefined };
const calls = [
  call("requestedModel", requestedModel, {}),
  call("requestedModel", requestedModel, { modelFlag: "" }),
  call("resolveTuningOrDie", resolveTuningOrDie, flags, settings, "pi", null),
  call("resolveTuningOrDie", resolveTuningOrDie, {}, settings, "pi", null),
  call("resolveTuningOrDie", resolveTuningOrDie, {}, settings, "codex", null),
  call("resolveTuningOrDie", resolveTuningOrDie, {}, settings, "pi", { model: "provider/pinned", thinking: "low" }),
];
printCalls(calls);
