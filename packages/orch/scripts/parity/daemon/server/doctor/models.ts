import { call, printCalls } from "../../../calls.ts";
import { checkHarnessModels } from "../../../../../src/daemon/server/doctor/models.ts";
import { settingsFixtureValue } from "../../../../../test/helpers/settings.ts";
import type { AdapterId, ModelCatalogue } from "../../../../../src/types/adapter.ts";
import type { OrchSettings } from "../../../../../src/types/settings.ts";

const noModels: ModelCatalogue = {
  read: () => "",
  warm: () => Promise.resolve(),
  forget: () => undefined,
};
const oneModelOutput = "provider model context maxTokens input cost\nopenai gpt-4 1 2 3 4";
const oneModel: ModelCatalogue = {
  read: () => oneModelOutput,
  warm: () => Promise.resolve(),
  forget: () => undefined,
};
const base = settingsFixtureValue();
const matchingDefault: OrchSettings = {
  ...base,
  defaults: { ...base.defaults, models: { ...base.defaults.models, pi: "openai/gpt-4:medium" } },
};
const missingDefault: OrchSettings = {
  ...base,
  defaults: { ...base.defaults, models: { ...base.defaults.models, pi: "openai/not-offered" } },
};
const harness: AdapterId = "pi";

printCalls([
  call("checkHarnessModels", checkHarnessModels, null, harness, noModels),
  call("checkHarnessModels", checkHarnessModels, base, harness, oneModel),
  call("checkHarnessModels", checkHarnessModels, matchingDefault, harness, oneModel),
  call("checkHarnessModels", checkHarnessModels, missingDefault, harness, oneModel),
]);
