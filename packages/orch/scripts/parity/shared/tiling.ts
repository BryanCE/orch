import { planTilePlacement,openingPlacement } from "../../../src/shared/tiling.ts";
import type { BackendGroupLayout } from "../../../src/types/backend.ts";
import { call,printCalls } from "../calls.ts";
const first:BackendGroupLayout["placements"][number]={handle:"b",rect:{width:80,height:20,x:0,y:0}};
const layout:BackendGroupLayout={group:"g",placements:[first,{handle:"a",rect:{width:20,height:20,x:0,y:20}}]};
printCalls([call("planTilePlacement",planTilePlacement,{group:"g",placements:[]},"longest-edge"),call("planTilePlacement",planTilePlacement,layout,"rows"),call("planTilePlacement",planTilePlacement,{group:"g",placements:[first]},"columns"),call("openingPlacement",openingPlacement,"longest-edge"),call("openingPlacement",openingPlacement,"rows")]);
