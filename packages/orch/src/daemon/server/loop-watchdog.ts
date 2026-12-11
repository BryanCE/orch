import { monitorEventLoopDelay } from "node:perf_hooks";
import type { Logger } from "../../types/core.ts";
import { NS_PER_MS } from "../../units.ts";

export interface LoopWatchdog {
  stop(): void;
}

/** Sample the loop delay; once per `intervalMs`, log `loop.stalled` when the interval max exceeds `stallMs`, then reset the histogram. */
export function startLoopWatchdog(logger: Logger, stallMs: number, intervalMs: number): LoopWatchdog {
  // Histogram resolution is a sampling detail of this module, not a user setting.
  const histogram = monitorEventLoopDelay({ resolution: 20 });
  histogram.enable();
  let nextSampleAt = Date.now() + intervalMs;

  const sample = (): void => {
    const histogramMaxDelayMs = Math.round(histogram.max / NS_PER_MS);
    const now = Date.now();
    const timerDelayMs = Math.max(0, now - nextSampleAt);
    // Re-anchor on the actual tick. Advancing by `intervalMs` alone leaves the
    // schedule permanently behind after one long pause (a host suspend), so
    // every later tick would read that pause again and log a stall.
    nextSampleAt = now + intervalMs;
    const maxDelayMs = Math.max(histogramMaxDelayMs, timerDelayMs);
    if (maxDelayMs >= stallMs) {
      logger.warn("loop.stalled", {
        maxDelayMs,
        meanDelayMs: Math.round(histogram.mean / NS_PER_MS),
        p99DelayMs: Math.round(histogram.percentile(99) / NS_PER_MS),
      });
    }
    histogram.reset();
  };

  const timer = setInterval(sample, intervalMs);
  timer.unref();

  return {
    stop(): void {
      clearInterval(timer);
      histogram.disable();
    },
  };
}
