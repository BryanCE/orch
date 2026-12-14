#!/usr/bin/env bun
import { headlessBackend } from "../../../../../src/backends/registry.ts";
import { findGroupInSpace } from "../../../../../src/daemon/server/spawn/placement.ts";
import { call, printCalls } from "../../../calls.ts";

printCalls([
  call("findGroupInSpace", (target: string) => findGroupInSpace(headlessBackend, undefined, target), "workers"),
]);
