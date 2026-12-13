import { call, printCalls } from "../../calls.ts";
import { startLoopWatchdog } from "../../../../src/daemon/server/loop-watchdog.ts";
import type { Logger } from "../../../../src/types/core.ts";

function makeLogger(): Logger {
  return {
    setLevel: () => undefined,
    error: () => undefined,
    warn: () => undefined,
    info: () => undefined,
    debug: () => undefined,
    trace: () => undefined,
    forCorrelation: makeLogger,
    forAgent: makeLogger,
  };
}
const logger = makeLogger();
printCalls([call("StartLoopWatchdog", (stallMs: number, intervalMs: number) => {
  const watchdog = startLoopWatchdog(logger, stallMs, intervalMs);
  watchdog.stop();
}, 1_000_000, 10_000)]);
