import { call, printCalls } from "../../calls.ts";
import { sortEntities } from "../../../src/entities/inventory.ts";
import type { Entity } from "../../../src/protocol/shapes/fleet.ts";
import { hostIdFrom } from "../../../src/host.ts";

const host: Entity["host"] = { id: hostIdFrom("host-a"), name: "Host A", os: "linux" };
function entity(key: string, paneId: string | null, presenceOnly: boolean): Entity {
  return {
    key,
    paneId,
    managed: true,
    name: key,
    tabLabel: null,
    agent: null,
    focused: false,
    backendStatus: null,
    backend: null,
    presence: null,
    sessionPath: null,
    presenceOnly,
    ended: false,
    space: null,
    host,
  };
}

const calls = [
  call("sortEntities", sortEntities, []),
  call("sortEntities", sortEntities, [entity("b", "z:p10", false), entity("a", "z:p2", false)]),
  call("sortEntities", sortEntities, [entity("live", null, false), entity("pane", "a:3", false)]),
  call("sortEntities", sortEntities, [entity("z", null, true), entity("a", null, true)]),
  call("sortEntities", sortEntities, [entity("only", "q:p1", true), entity("live", "q:p2", false)]),
  call("sortEntities", sortEntities, [entity("two", "group:2", false), entity("ten", "group:10", false), entity("plain", "plain", false)]),
  call("sortEntities", sortEntities, [entity("é", "é:p1", false), entity("z", "z:p1", false)]),
];

printCalls(calls);
