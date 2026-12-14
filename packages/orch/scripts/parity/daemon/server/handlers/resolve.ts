#!/usr/bin/env bun
/** Seeds a store in a directory, then prints what the resolve handlers return from it. The Go test in
 *  packages/orch-go/internal/daemon/server/handlers compares its own answers with this output; it starts
 *  no process. Run with `bun scripts/parity/daemon/server/handlers/resolve.ts <empty directory>`.
 *  Unknown and fixture-backed worker-a targets are recorded. The worker-a process is live in both
 *  this script and the Go test; its lifecycle place needs no live plexer call. */
import { resolveLifecycleEntity, resolveTargetEntity } from "../../../../../src/daemon/server/handlers/resolve.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  call("resolveTargetEntity", (params: ParamsOf<"resolve-target">) => resolveTargetEntity(state, params), { caller: launched("lead"), target: "nobody" }),
  call("resolveLifecycleEntity", (params: ParamsOf<"resolve-lifecycle">) => resolveLifecycleEntity(state, params), { caller: launched("lead"), target: "nobody" }),
  call("resolveTargetEntity", (params: ParamsOf<"resolve-target">) => resolveTargetEntity(state, params), { caller: launched("lead"), target: "worker-a" }),
  call("resolveLifecycleEntity", (params: ParamsOf<"resolve-lifecycle">) => resolveLifecycleEntity(state, params), { caller: launched("lead"), target: "worker-a" }),
]);
