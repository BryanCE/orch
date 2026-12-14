#!/usr/bin/env bun
/** Records the census of a machine with no backend enabled. */
import { heldCensus, enabledBackends } from "../../../src/entities/census.ts";
import type { AgentView } from "../../../src/protocol/shapes/fleet.ts";
import { settingsValues } from "../../../src/settings/read.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
import { call, printCalls } from "../calls.ts";

/** No backend is enabled, so the census asks no plexer for its panes. */
const settings: OrchSettings = { ...settingsValues({}), runtime: "node", enabled: { adapters: [], backends: [] } };
const views = new Map<string, AgentView>();

printCalls([
  call("enabledBackends", () => enabledBackends(settings).map((backend) => backend.id)),
  call("heldCensus", () => heldCensus(settings, views)),
]);
