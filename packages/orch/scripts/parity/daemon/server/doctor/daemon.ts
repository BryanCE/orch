#!/usr/bin/env bun
/** Records daemon checks against the fixture directory, which has no daemon runtime files. */
import { checkDaemonLock, checkDaemonPresence, checkDaemonStaleness } from "../../../../../src/daemon/server/doctor/daemon.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();
printCalls([
  await callAsync("checkDaemonPresence", (directory: typeof orchDir) => checkDaemonPresence(directory), orchDir),
  await callAsync("checkDaemonLock", (directory: typeof orchDir) => checkDaemonLock(directory), orchDir),
  await callAsync("checkDaemonStaleness", (directory: typeof orchDir) => checkDaemonStaleness(directory), orchDir),
]);
