#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { clearCatalogues, readCatalogues, writeCatalogue } from "../../../src/store/catalogue-rows.ts";
import type { StoredCatalogue } from "../../../src/types/store.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: catalogue-rows.ts <orch-dir>"); const dir = orchDirAt(resolve(arg));
if (!process.argv.includes("--read-only")) { clearCatalogues(dir); const entry: StoredCatalogue = { binary: null, at: 10, stdout: "catalogue" }; writeCatalogue(dir, "tool", entry); writeCatalogue(dir, "empty", { binary: "x", at: 11, stdout: "" }); }
const calls: ParityCall[] = [{ fn: "readCatalogues", args: [], result: readCatalogues(dir) }]; closeAllStores(); printCalls(calls);
