import type { FleetStatus } from "@orch/protocol/shapes/fleet.ts";
import { FLEET_STATUS } from "@orch/protocol/shapes/fleet.ts";

const EMPTY_FLEET: FleetStatus = { names: { agents: {}, spaces: {} }, rows: [] };

/** orchd's `status` reply as the web reads it; a malformed reply is an empty fleet, never repaired. */
export function fleetStatusOf(value: unknown): FleetStatus {
  const parsed = FLEET_STATUS.safeParse(value);
  return parsed.success ? parsed.data : EMPTY_FLEET;
}
