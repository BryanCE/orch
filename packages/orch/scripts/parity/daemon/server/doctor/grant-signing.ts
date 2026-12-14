#!/usr/bin/env bun
import { checkGrantSigning } from "../../../../../src/daemon/server/doctor/grant-signing.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();
printCalls([
  call("checkGrantSigning", () => checkGrantSigning(orchDir, null)),
]);
