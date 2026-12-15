import { renderLiveStatus } from "../../../../src/commands/status/live.ts";
import type { StatusTableOptions } from "../../../../src/commands/status/table.ts";
import type { FleetStatus } from "../../../../src/protocol/shapes/fleet.ts";
import { call, printCalls } from "../../calls.ts";

/** Year, zero-based month, day, hour, minute and second, in the local time zone. */
type Clock = [number, number, number, number, number, number];

function renderAt(fleet: FleetStatus, options: Omit<StatusTableOptions, "now">, clock: Clock, error: string | undefined): string {
  const [year, month, day, hour, minute, second] = clock;
  return renderLiveStatus(fleet, options, new Date(year, month, day, hour, minute, second), error);
}

const empty: FleetStatus = { names: { agents: {}, spaces: {} }, rows: [] };
const named: FleetStatus = { names: { agents: { a1: "worker" }, spaces: { s1: "main" } }, rows: [] };
const plain: Omit<StatusTableOptions, "now"> = { all: false, host: false, columns: new Set<string>() };
const wide: Omit<StatusTableOptions, "now"> = { all: true, host: true, human: true, columns: new Set<string>(["cwd", "owner"]) };

printCalls([
  call("renderLiveStatus", renderAt, empty, plain, [2026, 0, 5, 9, 7, 3], undefined),
  call("renderLiveStatus", renderAt, empty, plain, [2026, 5, 15, 23, 59, 59], "daemon unreachable - retrying on next event"),
  call("renderLiveStatus", renderAt, named, wide, [2026, 11, 31, 0, 0, 0], undefined),
  call("renderLiveStatus", renderAt, named, wide, [2026, 2, 1, 12, 30, 45], ""),
]);
