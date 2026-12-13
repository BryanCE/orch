import { resolve } from "node:path";
import { entitySpace, scopeEntitiesToSpaceFor } from "../../../src/entities/space.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { CallerCredential } from "../../../src/protocol/shapes/caller.ts";
import type { Entity } from "../../../src/protocol/shapes/fleet.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { call, printCalls } from "../calls.ts";
import { testHost } from "../../../test/helpers/host.ts";

const dir = process.argv[2];
if (dir === undefined) throw new Error("expected a temporary directory");
const root = orchDirAt(resolve(dir));
const credential: CallerCredential = { launch: "missing", session: null, pid: 1 };
const entities: Entity[] = [
  { key: "a", paneId: null, managed: false, name: null, tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: "space-a", host: testHost("local") },
  { key: "b", paneId: null, managed: false, name: null, tabLabel: null, agent: null, focused: false, backendStatus: null, backend: null, presence: null, sessionPath: null, presenceOnly: false, ended: false, space: null, host: testHost("local") },
];
const first = entities[0];
const second = entities[1];
if (first === undefined || second === undefined) throw new Error("space parity entities are missing");
const calls = [
  call("entitySpace", (entity: Entity) => entitySpace(root, entity), first),
  call("entitySpace", (entity: Entity) => entitySpace(root, entity), second),
  call("scopeEntitiesToSpaceFor", (caller: CallerCredential, rows: Entity[], all: boolean) => scopeEntitiesToSpaceFor(root, caller, rows, { all }), credential, entities, false),
  call("scopeEntitiesToSpaceFor", (caller: CallerCredential, rows: Entity[], all: boolean) => scopeEntitiesToSpaceFor(root, caller, rows, { all }), credential, entities, true),
];
closeAllStores();
printCalls(calls);
