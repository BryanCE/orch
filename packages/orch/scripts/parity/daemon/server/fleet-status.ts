#!/usr/bin/env bun
/** Records the exported fleet-status builder over the seeded parity store. */
import { buildFleetStatus } from "../../../../src/daemon/server/fleet-status.ts";
import { SETTINGS_DEFAULTS } from "../../../../src/settings/schema.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import type { OrchSettings } from "../../../../src/types/settings.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const settings = SETTINGS_DEFAULTS;

printCalls([
  call(
    "buildFleetStatus",
    (current: OrchSettings, options: { directory: OrchDir; caller: string | null }) => buildFleetStatus(current, options),
    settings,
    { directory: orchDir, caller: null },
  ),
]);
