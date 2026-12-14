#!/usr/bin/env bun
/** Records drive requests for an unknown target; no process, pane or host link is needed. */
import { abortAnywhere, closeAnywhere } from "../../../../../src/daemon/server/handlers/drive.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();
const caller = launched("lead");

printCalls([
  await callAsync("abortAnywhere", (params: ParamsOf<"abort">) => abortAnywhere(state, params), { caller, target: "nobody" }),
  await callAsync("closeAnywhere", (params: ParamsOf<"agent-closed">) => closeAnywhere(state, params), { caller, key: "nobody" }),
]);
// peerDrive requires an authenticated linked-host request context, which this idle test state does not provide.
