#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { deleteSpaceRow, findSpace, insertSpace, listSpaces, renameSpaceRow, spaceNameTaken, spaceOccupied } from "../../../src/store/space-rows.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) throw new Error("usage: space-rows.ts <orch-dir>");
const dir = orchDirAt(resolve(arg)); const calls: ParityCall[] = [];
const record = (fn: string, args: unknown[], run: () => unknown): void => { try { const result = run(); calls.push({ fn, args, result: result === undefined ? null : result }); } catch (error) { calls.push({ fn, args, result: { error: error instanceof Error ? error.message : String(error) } }); } };
if (!process.argv.includes("--read-only")) { insertSpace(dir, "space-a", "alpha", undefined, 11); insertSpace(dir, "space-b", "beta", "missing-agent", 12); renameSpaceRow(dir, "space-a", "renamed"); deleteSpaceRow(dir, "space-b"); }
record("listSpaces", [], () => listSpaces(dir)); record("findSpace", ["renamed"], () => findSpace(dir, "renamed")); record("findSpace", ["missing"], () => findSpace(dir, "missing")); record("spaceNameTaken", ["renamed"], () => spaceNameTaken(dir, "renamed")); record("spaceOccupied", ["space-a"], () => spaceOccupied(dir, "space-a")); closeAllStores(); printCalls(calls);
