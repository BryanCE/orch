import { call, printCalls } from "../calls.ts";
import { notDead } from "../../../src/types/presence.ts";
import type { PresenceEntry } from "../../../src/protocol/shapes/fleet.ts";

const presence: PresenceEntry = {
  key: "a",
  status: null,
  result: null,
  liveness: "alive",
};
const unknownPresence: PresenceEntry = { ...presence, liveness: "unknown" };
const deadPresence: PresenceEntry = { ...presence, liveness: "dead" };

printCalls([
  call("notDead", notDead, null),
  call("notDead", notDead, presence),
  call("notDead", notDead, unknownPresence),
  call("notDead", notDead, deadPresence),
]);
