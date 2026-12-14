#!/usr/bin/env bun
import { assertTabCapacity } from "../../../../../src/daemon/server/spawn/admission.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import type { OrchSettings } from "../../../../../src/types/settings.ts";
import { call, printCalls } from "../../../calls.ts";
import { testServices } from "../../../../../test/helpers/services.ts";

const defaults = testServices({ orchDir: orchDirAt(process.cwd()), settings: {} }).settings.current();
const settings: Pick<OrchSettings, "fleet"> = { fleet: { ...defaults.fleet, max_agents_per_tab: 3 } };
printCalls([
  call("assertTabCapacity", (value: Pick<OrchSettings, "fleet">, tab: string, occupied: number, requested: number) => assertTabCapacity(value, tab, occupied, requested), settings, "tab-a", 1, 2),
  call("assertTabCapacity", (value: Pick<OrchSettings, "fleet">, tab: string, occupied: number, requested: number) => assertTabCapacity(value, tab, occupied, requested), settings, "tab-a", 2, 2),
]);
