#!/usr/bin/env bun
import { admitLaunchModel } from "../../../../../src/daemon/server/spawn/models.ts";
import type { ModelCatalogue } from "../../../../../src/types/adapter.ts";
import type { OrchSettings } from "../../../../../src/types/settings.ts";
import { call, printCalls } from "../../../calls.ts";
import { globalSettings } from "../../../../../src/daemon/server/project-settings.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const settings = globalSettings(state);
const models = "provider model context max-out thinking images\nopenai gpt-5.6-luna 400K 128K yes yes\n";
const catalogue: ModelCatalogue = {
  read: (bin) => bin === "pi" ? models : "",
  warm: () => Promise.resolve(),
  forget: () => undefined,
};
const admit = (current: OrchSettings, harness: "pi", model: string): string => admitLaunchModel(current, harness, catalogue, model);

printCalls([
  call("admitLaunchModel", admit, settings, "pi", "openai/gpt-5.6-luna"),
  call("admitLaunchModel", admit, settings, "pi", "luna"),
  call("admitLaunchModel", admit, settings, "pi", "not-listed"),
]);
