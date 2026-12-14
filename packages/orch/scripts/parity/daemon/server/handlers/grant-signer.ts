#!/usr/bin/env bun
/** Records non-operator refusals from signer controls. */
import { readSigner, setSigner, testSigner } from "../../../../../src/daemon/server/handlers/grant-signer.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir, state } = seededState();
const settings = state.services.settings.current().grants;
printCalls([
  call("readSigner", () => readSigner(orchDir, settings)),
  call("setSigner", (params: ParamsOf<"grant-signer-set">) => setSigner(orchDir, settings, params), { actorIsOperator: false, to: "orch", key: null }),
  call("testSigner", (params: ParamsOf<"grant-test">) => testSigner(orchDir, settings, params), { actorIsOperator: false, test: null }),
]);
