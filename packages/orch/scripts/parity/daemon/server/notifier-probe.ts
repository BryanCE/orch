#!/usr/bin/env bun
/** Records notifier availability when every host binary is absent. */
import { probeNotifiers } from "../../../../src/daemon/server/notifier-probe.ts";
import { callAsync, printCalls } from "../../calls.ts";

process.env.PATH = "";

printCalls(await Promise.all([
  callAsync("probeNotifiers", probeNotifiers, null),
]));
