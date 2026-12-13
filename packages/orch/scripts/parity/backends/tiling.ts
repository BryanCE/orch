import { nextTilePlacement, readGroupLayout } from "../../../src/backends/tiling.ts";
import { call, printCalls } from "../calls.ts";
import type { BackendGroupLayout, GroupLayoutRole } from "../../../src/types/backend.ts";

const layout: BackendGroupLayout = { group: "g", placements: [{ handle: "h", rect: { width: 80, height: 20, x: 0, y: 0 } }] };
const role: GroupLayoutRole = { read: () => layout };
printCalls([
  call("readGroupLayout", readGroupLayout, role, "g"),
  call("nextTilePlacement", nextTilePlacement, role, "g", "longest-edge"),
  call("nextTilePlacement", nextTilePlacement, role, "g", "rows"),
]);
