#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { admissibleGrant, chooseGrantLayer, decideGrantRequest, grantRequestState, pendingGrantFor, pendingGrantRequests, recordGrantRequest, selectGrantLayer, spendGrant } from "../../../src/store/grant-rows.ts";
import type { GrantAction, GrantLayer } from "../../../src/types/store.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: grant-rows.ts <orch-dir>"); const dir = orchDirAt(resolve(arg)); const action: GrantAction = { kind: "command.run", params: { command: "echo", cwd: "/tmp" } }; const calls: ParityCall[] = [];
const record = (fn: string, args: unknown[], result: unknown): void => { calls.push({ fn, args, result }); };
if (!process.argv.includes("--read-only")) { const layer: GrantLayer = "orch"; chooseGrantLayer(dir, layer, 10); const request = recordGrantRequest(dir, action, null, 11); const id = request.id; record("write:recordGrantRequest", [action, null, 11], { ...request, id: "<minted-1>" }); decideGrantRequest(dir, id, "approve", 12, 50); spendGrant(dir, id, null, 21); }
record("selectGrantLayer", [], selectGrantLayer(dir)); record("grantRequestState", ["<minted-1>"], grantRequestState(dir, "<minted-1>")); record("pendingGrantRequests", [], pendingGrantRequests(dir).map((entry) => ({ ...entry, id: "<minted-1>" }))); record("pendingGrantFor", [action], pendingGrantFor(dir, action) === null ? null : { ...pendingGrantFor(dir, action), id: "<minted-1>" }); record("admissibleGrant", [action, 20], admissibleGrant(dir, action, 20) === null ? null : "<minted-1>"); record("admissibleGrant", [action, 22], admissibleGrant(dir, action, 22));
closeAllStores(); printCalls(calls);
