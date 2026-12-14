import { call, printCalls } from "../calls.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { sameSpace, spaceOfIn, withinSpaceCeiling } from "../../../src/shared/space.ts";
import type { AgentView } from "../../../src/protocol/shapes/fleet.ts";

const view: AgentView = {
  id: "agent-a",
  name: "agent-a",
  label: null,
  harnessId: "pi",
  createdAt: 0,
  kind: "agent",
  spawnedBy: null,
  spawnedByName: null,
  rootAgentId: "agent-a",
  heldBy: null,
  environment: {
    plexer: null,
    handle: null,
    space: "space-a",
    worktree: null,
    branch: null,
    worktreeBase: null,
    worktreeProvider: null,
    host: { id: hostIdFrom("host-a"), name: "host-a", os: "linux" },
    cwd: "/",
  },
  tuning: { model: null, thinking: null },
  form: null,
  endedAt: null,
};
const views = new Map<string, AgentView>([["agent-a", view]]);
const lookup = (input: ReadonlyMap<string, AgentView>, id: string | null | undefined) => spaceOfIn(input)(id);

printCalls([
  call("spaceOfIn", lookup, views, "agent-a"),
  call("spaceOfIn", lookup, views, "missing"),
  call("spaceOfIn", lookup, views, null),
  call("sameSpace", sameSpace, "space-a", "space-a"),
  call("sameSpace", sameSpace, "space-a", "space-b"),
  call("sameSpace", sameSpace, null, "space-a"),
  call("sameSpace", sameSpace, "", ""),
  call("withinSpaceCeiling", withinSpaceCeiling, "space-a", null),
  call("withinSpaceCeiling", withinSpaceCeiling, "space-a", "space-a"),
  call("withinSpaceCeiling", withinSpaceCeiling, "space-a", "space-b"),
  call("withinSpaceCeiling", withinSpaceCeiling, null, "space-a"),
]);
