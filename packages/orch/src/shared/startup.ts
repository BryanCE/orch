// What says an agent came up, read from one row of orchd's status answer.
import type { ResultOf } from "../protocol/methods.ts";
import type { HarnessTraits } from "../protocol/shapes/spawn.ts";

/** One row of orchd's status answer. */
export type StatusWireRow = ResultOf<"status">["rows"][number];

/** The two fields of a status row a start-up signal reads. */
export type StartupRow = Pick<StatusWireRow, "bridgeAttached" | "stateFallback">;

/** The test a status row passes when its agent came up, by the harness's start-up signal: its link
 *  attached for `bridge`, or the status its hooks report on start for `start`. Null when the
 *  harness gives no start-up signal at all. */
export function startupSignal(startup: HarnessTraits["startup"]): ((row: StartupRow) => boolean) | null {
  if (startup === "bridge") return (row) => row.bridgeAttached === true;
  return startup === "start" ? (row) => !row.stateFallback : null;
}
