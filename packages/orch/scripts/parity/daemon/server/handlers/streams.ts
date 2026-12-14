#!/usr/bin/env bun
/** Records ending CLI streams when the idle daemon has no active RPC server. */
import { endStreams } from "../../../../../src/daemon/server/handlers/streams.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([call("endStreams", () => endStreams(state))]);
