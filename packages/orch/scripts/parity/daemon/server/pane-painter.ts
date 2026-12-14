#!/usr/bin/env bun
/** Records pane painting when the agent is absent from the seeded store. */
import { createPanePainter } from "../../../../src/daemon/server/pane-painter.ts";
import type { PaneStatusSnapshot } from "../../../../src/types/plexer.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const paint = createPanePainter(orchDir);
const snapshot: PaneStatusSnapshot = { state: "working", cost: 0 };

printCalls([
  call("createPanePainter", (agentId: string, status: PaneStatusSnapshot) => paint(agentId, status), "missing-agent", snapshot),
]);
