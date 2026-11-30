// What Claude's Stop says of the run. The mod and the hook shim read it the same way.

/** The two lists a Stop carries of work that wakes the session later. */
export interface InFlightWork {
  readonly background_tasks?: unknown;
  readonly session_crons?: unknown;
}

function listLength(value: unknown): number {
  return Array.isArray(value) ? value.length : 0;
}

/** The main loop stopped with work in flight that wakes it later, so the turn that ends does not end the run. */
export function stopWakesLater(stop: InFlightWork): boolean {
  return listLength(stop.background_tasks) + listLength(stop.session_crons) > 0;
}
