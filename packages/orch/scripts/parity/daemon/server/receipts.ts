#!/usr/bin/env bun
import { Receipts } from "../../../../src/daemon/server/receipts.ts";
import { callAsync, printCalls } from "../../calls.ts";

const receipts = new Receipts(() => 10, () => 1);
const calls = [
  await callAsync("once", (id: string, value: string) => receipts.once(id, () => Promise.resolve(value)), "request-1", "first"),
  await callAsync("once", (id: string, value: string) => receipts.once(id, () => Promise.resolve(value)), "request-1", "second"),
  await callAsync("once", (id: string, value: string) => receipts.once(id, () => Promise.resolve(value)), "request-2", "other"),
];
printCalls(calls);
