#!/usr/bin/env bun
import { assertTabCapacity } from "../../../../../../src/daemon/server/spawn/admission.ts";
import { SETTINGS_DEFAULTS } from "../../../../../../src/settings/schema.ts";
import type { OrchSettings } from "../../../../../../src/types/settings.ts";
import { call, printCalls } from "../../../calls.ts";

const settings: Pick<OrchSettings, "fleet"> = { fleet: { ...SETTINGS_DEFAULTS.fleet, max_agents_per_tab: 3 } };
printCalls([
  call("assertTabCapacity", (value: Pick<OrchSettings, "fleet">, tab: string, occupied: number, requested: number) => assertTabCapacity(value, tab, occupied, requested), settings, "tab-a", 1, 2),
  call("assertTabCapacity", (value: Pick<OrchSettings, "fleet">, tab: string, occupied: number, requested: number) => assertTabCapacity(value, tab, occupied, requested), settings, "tab-a", 2, 2),
]);
