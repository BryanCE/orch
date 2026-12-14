#!/usr/bin/env bun
import { checkNotifiers, checkNotifySinks } from "../../../../../src/daemon/server/doctor/notify.ts";
import { call, callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();
printCalls([
  await callAsync("checkNotifiers", () => checkNotifiers(orchDir, null)),
  call("checkNotifySinks", () => checkNotifySinks(null, {})),
]);
