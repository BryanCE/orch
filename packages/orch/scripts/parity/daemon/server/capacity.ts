#!/usr/bin/env bun
import { heldCapacity } from "../../../../src/daemon/server/capacity.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import type { OrchSettings } from "../../../../src/types/settings.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { state, orchDir } = seededState();
const settings = state.services.settingsFor(process.cwd()).settings;
printCalls([
  call("heldCapacity", (dir: OrchDir, config: OrchSettings) => heldCapacity(dir, config), orchDir, settings),
]);
