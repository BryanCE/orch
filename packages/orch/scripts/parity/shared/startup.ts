import { call, printCalls } from "../calls.ts";
import { startupSignal, type StartupRow } from "../../../src/shared/startup.ts";

const up: StartupRow = { bridgeAttached: true, stateFallback: false };
const down: StartupRow = { bridgeAttached: false, stateFallback: true };

/** Whether the start-up signal of `startup` holds for `row`. A harness with no signal holds for no row. */
function startupHolds(startup: "bridge" | "start", row: StartupRow): boolean {
  return startupSignal(startup)?.(row) === true;
}

const calls = [
  call("startupSignal", startupHolds, "bridge", up),
  call("startupSignal", startupHolds, "bridge", down),
  call("startupSignal", startupHolds, "start", up),
  call("startupSignal", startupHolds, "start", down),
];

printCalls(calls);
