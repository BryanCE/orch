#!/usr/bin/env bun
/** Records resolveTabFor against fixed group-home data and the seeded store. */
import { resolveTabFor } from "../../../../src/daemon/server/tabs.ts";
import type { GroupHomeRole } from "../../../../src/types/backend.ts";
import type { BackendGroup } from "../../../../src/protocol/shapes/spawn.ts";
import { FakePanedBackend } from "../../../../test/helpers/backend.ts";
import { call, printCalls } from "../../calls.ts";
import { launched, seededState } from "./parity-state.ts";

const { state } = seededState();
const backend = new FakePanedBackend();
const groups: BackendGroup[] = [
  { id: "tab-id", label: "First", workspace: null, focused: false, number: null, placementCount: null, status: null },
  { id: "first-shared", label: "Shared", workspace: null, focused: false, number: null, placementCount: null, status: null },
  { id: "second-shared", label: "Shared", workspace: null, focused: false, number: null, placementCount: null, status: null },
];
const home: GroupHomeRole = {
  list: () => groups,
  create: () => { throw new Error("unexpected group create"); },
  rename: () => { throw new Error("unexpected group rename"); },
  close: () => { throw new Error("unexpected group close"); },
  focus: () => { throw new Error("unexpected group focus"); },
  move: () => { throw new Error("unexpected group move"); },
};
const caller = launched("lead");
const resolve = (target: string) => resolveTabFor(state, backend, home, caller, target);

printCalls([
  call("resolveTabFor", resolve, "tab-id"),
  call("resolveTabFor", resolve, "First"),
  call("resolveTabFor", resolve, "missing-target"),
  call("resolveTabFor", resolve, "Shared"),
]);
