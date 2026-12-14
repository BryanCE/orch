import type { RequestHooks } from "../../src/types/daemon.ts";

/** Hooks for a handler called directly. `afterReply` collects the work; `run` runs it, as the
 *  dispatcher does once the reply is written. */
export interface CollectedHooks {
  readonly hooks: RequestHooks;
  /** How many pieces of work the handler has queued. */
  queued(): number;
  /** Runs the queued work in order, and empties the queue. */
  run(): void;
}

/** A fresh collector of a request's after-reply work. */
export function collectingHooks(): CollectedHooks {
  const queued: (() => void)[] = [];
  return {
    hooks: { afterReply: (work) => { queued.push(work); } },
    queued: () => queued.length,
    run: () => {
      for (const work of queued.splice(0)) work();
    },
  };
}
