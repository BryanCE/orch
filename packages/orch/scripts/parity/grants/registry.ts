#!/usr/bin/env bun
import { join, resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { settingsValues } from "../../../src/settings/read.ts";
import { guardFor, guardOf } from "../../../src/grants/registry.ts";
import { call, printCalls } from "../calls.ts";

const argument = process.argv[2];
if (argument === undefined) throw new Error("usage: bun scripts/parity/grants/registry.ts <empty directory>");
const orchDir = orchDirAt(resolve(argument));
process.env.ORCH_GARM_BINARY = join(orchDir, "parity-missing-garm");
const settings = settingsValues({}).grants;
const now = (): number => 100;
const local = guardOf(orchDir, settings, now);
const absentOrigin = guardFor(orchDir, settings, "agent-without-origin", now);

printCalls([
  call("guardOf.signing", () => local.signing()),
  call("guardOf.signer", () => local.signer()),
  call("guardOf.pending", () => local.pending()),
  call("guardOf.approve", () => local.approve("missing-request")),
  call("guardFor.signing", () => absentOrigin.signing()),
  call("guardFor.signer", () => absentOrigin.signer()),
  call("guardFor.pending", () => absentOrigin.pending()),
  call("guardFor.approve", () => absentOrigin.approve("missing-request")),
]);
