#!/usr/bin/env bun
/** Records the empty local catalogue query.
 * SKIP: refreshCatalogues warms live adapter catalogues; syncHarnessFiles rewrites harness settings files.
 */
import { harnessCatalogues } from "../../../../../src/daemon/server/handlers/harness.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { localRequest, seededState } from "../parity-state.ts";

const { state } = seededState();
const calls = [
  await callAsync("harnessCatalogues", (params: ParamsOf<"harness-catalogues">) => harnessCatalogues(state, params, localRequest()), { harnesses: [], host: null }),
];
printCalls(calls);
