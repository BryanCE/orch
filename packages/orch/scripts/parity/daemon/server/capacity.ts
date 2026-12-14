#!/usr/bin/env bun
import { heldCapacity } from "../../../../src/daemon/server/capacity.ts";
import { SETTINGS_DEFAULTS } from "../../../../src/settings/schema.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import type { OrchSettings } from "../../../../src/types/settings.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const settings = SETTINGS_DEFAULTS;
printCalls([
  call("heldCapacity", (dir: OrchDir, config: OrchSettings) => heldCapacity(dir, config), orchDir, settings),
]);
