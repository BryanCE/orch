#!/usr/bin/env bun
/** Records the missing-agent refusal before any pane or plexer operation is reached. */
import { paneAnywhere } from "../../../../../src/daemon/server/handlers/pane.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const params: ParamsOf<"agent-pane"> = { target: "nobody", action: { kind: "group" } };

printCalls([await callAsync("paneAnywhere", (input: ParamsOf<"agent-pane">) => paneAnywhere(state, input), params)]);
