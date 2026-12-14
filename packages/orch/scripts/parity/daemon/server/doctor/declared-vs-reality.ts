#!/usr/bin/env bun
/** Records the no-store result without consulting process, plexer, or agent state. */
import { resolve } from "node:path";
import { checkDeclaredVsReality } from "../../../../../src/daemon/server/doctor/declared-vs-reality.ts";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();
const absentStore = orchDirAt(resolve(`${orchDir}/absent-store`));
printCalls([
  call("checkDeclaredVsReality", (directory: typeof orchDir) => checkDeclaredVsReality(directory), absentStore),
]);
