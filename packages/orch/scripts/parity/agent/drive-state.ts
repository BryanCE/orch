import { call, printCalls } from "../calls.ts";
import { fleetDriveStates } from "../../../src/agent/drive-state.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { AgentView } from "../../../src/protocol/shapes/fleet.ts";

const orchDir = orchDirAt("/unused");
const views: ReadonlyMap<string, AgentView> = new Map();

printCalls([
  call("fleetDriveStates", (agentId: string, currentOrchId: string | null | undefined) => fleetDriveStates(orchDir, views, currentOrchId)(agentId), "agent-1", "orch-1"),
  call("fleetDriveStates", (agentId: string, currentOrchId: string | null | undefined) => fleetDriveStates(orchDir, views, currentOrchId)(agentId), "agent-1", null),
  call("fleetDriveStates", (agentId: string, currentOrchId: string | null | undefined) => fleetDriveStates(orchDir, views, currentOrchId)(agentId), "", undefined),
]);
