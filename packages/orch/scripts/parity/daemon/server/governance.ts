#!/usr/bin/env bun
/** Records governance stamping and refusal using a launch credential from the seeded store. */
import { stampGovernance } from "../../../../src/daemon/server/governance.ts";
import type { ParamsOf } from "../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../calls.ts";
import { launched, seededState } from "./parity-state.ts";

const { state } = seededState();

printCalls([
  call("stampGovernance", (params: ParamsOf<"dispatch">) => stampGovernance(state, params), {
    caller: launched("lead"), target: "worker-a", text: "hello", actor: "forged", actorSpace: "forged", actorIsOperator: true,
  }),
  call("stampGovernance", (params: ParamsOf<"dispatch">) => stampGovernance(state, params), {
    caller: launched("lead"), target: "worker-a", text: "hello", steal: true,
  }),
]);
