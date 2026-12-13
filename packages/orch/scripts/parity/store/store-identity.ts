#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { storeId } from "../../../src/store/store-identity.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: store-identity.ts <orch-dir>"); const dir = orchDirAt(resolve(arg));
const identity = storeId(dir); const valid = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(identity);
const calls: ParityCall[] = [{ fn: "storeIdFormat", args: ["<minted-1>"], result: valid }, { fn: "storeId", args: [], result: "<minted-1>" }, { fn: "storeIdAgain", args: [], result: storeId(dir) === identity ? "<minted-1>" : "mismatch" }]; closeAllStores(); printCalls(calls);
