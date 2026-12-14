#!/usr/bin/env bun
/** Records ending held agents from an idle seeded state, which holds no PTYs. */
import { endHeldAgents } from "../../../../src/daemon/server/held-ending.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { state } = seededState();

printCalls([
  call("endHeldAgents", (why: string) => endHeldAgents(state, why), "stopped"),
]);
