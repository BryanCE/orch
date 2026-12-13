import { retryingAsync, retryingSync } from "../../src/retry.ts";
import { call, printCalls } from "./calls.ts";
import type { RetryPolicy } from "../../src/types/core.ts";

const policy: RetryPolicy = { attempts: 3, delayMs: 2, backoff: 2 };
const delays: number[] = [];
const calls = [
  call("retryingSync", (label: string, value: number, attempts: number) => retryingSync(label, () => value, { ...policy, attempts }, { sleepSync: (ms) => { delays.push(ms); } }), "sync", 7, 3),
  call("retryingSync", (label: string, attempts: number) => retryingSync(label, () => { throw new Error("failed"); }, { ...policy, attempts }, { sleepSync: (ms) => { delays.push(ms); } }), "sync", 2),
];

const asyncCalls = await Promise.all([
  (async () => ({ fn: "retryingAsync", args: ["async", 9], result: await retryingAsync("async", () => 9, policy, { sleepAsync: async (ms) => { delays.push(ms); await Promise.resolve(); } }) }))(),
  (async () => {
    try { await retryingAsync("async", () => { throw new Error("failed"); }, { ...policy, attempts: 2 }, { sleepAsync: async (ms) => { delays.push(ms); await Promise.resolve(); } }); return { fn: "retryingAsync", args: ["async", 2], result: null }; }
    catch (error) { return { fn: "retryingAsync", args: ["async", 2], result: { error: error instanceof Error ? error.message : String(error) } }; }
  })(),
]);

printCalls([...calls, ...asyncCalls]);
