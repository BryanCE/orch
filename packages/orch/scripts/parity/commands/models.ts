import { call, printCalls } from "../calls.ts";
import { buildSections, pickedSpec, renderSections } from "../../../src/commands/models.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import type { AdapterId } from "../../../src/types/adapter.ts";
import type { HarnessSection, ModelFilters } from "../../../src/types/command.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
import type { HarnessModel } from "../../../src/protocol/shapes/spawn.ts";

const settings = settingsFixtureValue({
  defaults: { models: { pi: "provider/default" } },
  models: { preferred: { pi: ["provider/default", "模型/fast"] } },
});
const catalogue = {
  pi: [
    { spec: "provider/default", label: "Default" },
    { spec: "模型/fast", label: "快速" },
    { spec: "other", label: "Other" },
  ],
  claude: [],
};
const sections = (targets: AdapterId[], config: OrchSettings, filters: ModelFilters, offered: Record<string, HarnessModel[]>) =>
  buildSections(targets, config, filters, (id) => offered[id] ?? []);
const rows: HarnessSection[] = [
  { id: "pi", default: "provider/default", preferred: ["provider/default", "模型/fast"], models: [
    { index: 1, spec: "provider/default", label: "Default", default: true, preferred: true },
    { index: 2, spec: "模型/fast", label: "快速", default: false, preferred: true },
  ] },
];
const calls = [
  call("buildSections", sections, ["pi"], settings, { quicklistOnly: false }, catalogue),
  call("buildSections", sections, ["pi"], settings, { quicklistOnly: true, search: "模型" }, catalogue),
  call("buildSections", sections, ["claude"], settingsFixtureValue(), { quicklistOnly: false }, catalogue),
  call("renderSections", renderSections, []),
  call("renderSections", renderSections, rows),
  call("pickedSpec", pickedSpec, rows, "1"),
  call("pickedSpec", pickedSpec, rows, "provider/default"),
  call("pickedSpec", pickedSpec, rows, "missing"),
  call("pickedSpec", pickedSpec, [], "1"),
  call("pickedSpec", pickedSpec, [rows[0]!, { ...rows[0]!, id: "claude" }], "provider/default"),
];
printCalls(calls);
