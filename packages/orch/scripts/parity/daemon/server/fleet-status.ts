#!/usr/bin/env bun
/** Records the exported fleet-status builder over the seeded parity store. */
import { buildFleetStatus } from "../../../../src/daemon/server/fleet-status.ts";
import { globalSettings } from "../../../../src/daemon/server/project-settings.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import type { OrchSettings } from "../../../../src/types/settings.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir, state } = seededState();
const settings = globalSettings(state);

printCalls([
  call(
    "buildFleetStatus",
    (current: OrchSettings, options: { directory: OrchDir; caller: string | null }) => buildFleetStatus(current, options),
    settings,
    { directory: orchDir, caller: null },
  ),
]);
