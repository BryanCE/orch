#!/usr/bin/env bun
/** Records settings reads from the seeded daemon state. */
import { readSettings } from "../../../../../src/daemon/server/handlers/settings.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { localRequest, seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  await callAsync("readSettings", (params: ParamsOf<"settings-read">, context) => readSettings(state, params, context), {}, localRequest()),
]);
