import { call, printCalls } from "../calls.ts";
import { openingPlacement, planTilePlacement } from "../../../src/shared/tiling.ts";
import type { BackendGroupLayout } from "../../../src/types/backend.ts";

const layout = (placements: BackendGroupLayout["placements"]): BackendGroupLayout => ({ group: "group-a", placements });
const place = (handle: string, width: number, height: number, x: number, y: number): BackendGroupLayout["placements"][number] => ({ handle, rect: { width, height, x, y } });

printCalls([
  call("planTilePlacement", planTilePlacement, layout([]), "rows"),
  call("planTilePlacement", planTilePlacement, layout([]), "longest-edge"),
  call("planTilePlacement", planTilePlacement, layout([place("one", 10, 2, 0, 0)]), "columns"),
  call("planTilePlacement", planTilePlacement, layout([place("one", 2, 10, 0, 0)]), "longest-edge"),
  call("planTilePlacement", planTilePlacement, layout([place("small", 2, 2, 0, 0), place("large", 10, 2, 3, 0)]), "rows"),
  call("planTilePlacement", planTilePlacement, layout([place("b", 4, 4, 0, 0), place("a", 4, 4, 0, 0)]), "columns"),
  call("openingPlacement", openingPlacement, "rows"),
  call("openingPlacement", openingPlacement, "columns"),
  call("openingPlacement", openingPlacement, "longest-edge"),
]);
