import { call, printCalls } from "../calls.ts";
import { settingsValues } from "../../../src/settings/read.ts";
import { assertModelListed, expandModelSpec, isAllowedModel, modelNames } from "../../../src/policy/model.ts";
import type { AdapterId } from "../../../src/types/adapter.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
import type { HarnessModel } from "../../../src/protocol/shapes/spawn.ts";

const settings: OrchSettings = {
  ...settingsValues({}),
  runtime: "bun",
  enabled: { adapters: ["codex"], backends: [] },
  models: { allowed: { codex: ["vendor/*"] }, preferred: {} },
};
const offered: readonly HarnessModel[] = [
  { spec: "vendor/gpt-5.6-luna", resolved: "gpt-5.6-luna" },
  { spec: "vendor/gpt-5.6-sonnet", resolved: "gpt-5.6-sonnet" },
];
const harness: AdapterId = "codex";
const calls = [
  call("modelNames", modelNames, offered[0]!),
  call("isAllowedModel", isAllowedModel, settings, harness, offered[0]!),
  call("expandModelSpec", expandModelSpec, settings, harness, offered, "luna"),
  call("expandModelSpec", expandModelSpec, settings, harness, offered, "gpt-5.6"),
  call("expandModelSpec", expandModelSpec, settings, harness, [], "unlisted"),
  call("assertModelListed", assertModelListed, harness, offered, "missing"),
  call("assertModelListed", assertModelListed, harness, offered, "missing"),
];
printCalls(calls);
