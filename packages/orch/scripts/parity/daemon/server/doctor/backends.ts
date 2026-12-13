import { call, printCalls } from "../../../calls.ts";
import { backendCapabilitiesVerdict, backendVersionsVerdict } from "../../../../../src/daemon/server/doctor/backends.ts";
import type { BackendVersionObservation, DoctorBackendReport } from "../../../../../src/types/doctor.ts";

const reports: DoctorBackendReport[] = [
  { id: "live", detected: true, enabled: true, active: false, insideSession: true, roles: ["placementInventory"], space: "workspace" },
  { id: "headless", detected: true, enabled: true, active: false, insideSession: true, roles: [], space: null },
  { id: "missing", detected: false, enabled: true, active: false, insideSession: false, roles: ["placementInventory"], space: null },
  { id: "disabled", detected: false, enabled: false, active: false, insideSession: false, roles: [], space: null },
];
const observations: BackendVersionObservation[] = [
  { plexerId: "absent", range: ">=1.0.0", detected: false, installed: null, server: null },
  { plexerId: "unreadable", range: ">=1.0.0", detected: true, installed: null, server: null },
  { plexerId: "good", range: ">=1.0.0", detected: true, installed: "1.2.3", server: { version: "1.2.0", compatible: true } },
  { plexerId: "old", range: ">=2.0.0", detected: true, installed: "1.2.3", server: { version: "9.0.0", compatible: false } },
];

printCalls([
  call("backendCapabilitiesVerdict", backendCapabilitiesVerdict, reports, null),
  call("backendCapabilitiesVerdict", backendCapabilitiesVerdict, [], null),
  call("backendCapabilitiesVerdict", backendCapabilitiesVerdict, reports, "missing"),
  call("backendVersionsVerdict", backendVersionsVerdict, observations),
  call("backendVersionsVerdict", backendVersionsVerdict, []),
]);
