#!/usr/bin/env bun
import { cpSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { pendingGrantRequests } from "../../../src/store/grant-rows.ts";
import { storeGrants } from "../../../src/grants/store.ts";
import type { GrantAction } from "../../../src/types/store.ts";
import { printCalls, type ParityCall } from "../calls.ts";

const source = process.argv[2];
if (source === undefined) throw new Error("usage: store.ts <orch-dir>");
const scratch = mkdtempSync(join(tmpdir(), "orch-grants-parity-"));
cpSync(resolve(source), scratch, { recursive: true });
const dir = orchDirAt(scratch);
const action: GrantAction = { kind: "command.run", params: { command: "echo", cwd: "/work/project" } };
const guard = storeGrants(dir, () => 12);
const calls: ParityCall[] = [];
const normalized = (value: unknown): unknown => {
  if (Array.isArray(value)) return value.map(normalized);
  if (typeof value === "object" && value !== null) {
    const entries = Object.entries(value).map(([key, item]) => [key, key === "id" || key === "requestId" ? "<id>" : normalized(item)]);
    return Object.fromEntries(entries);
  }
  return value;
};
const record = (fn: string, args: unknown[], result: unknown): void => {
  calls.push({ fn, args, result: { value: normalized(result), rows: normalized(pendingGrantRequests(dir)) } });
};
const request = guard.request(action, "worker-a", false);
record("request", [action, "worker-a", false], request);
record("request", [action, "worker-a", true], guard.request(action, "worker-a", true));
record("gate", [action, "worker-a"], guard.gate(action, "worker-a"));
record("spend", [action, "worker-a"], guard.spend(action, "worker-a"));
closeAllStores();
printCalls(calls);
