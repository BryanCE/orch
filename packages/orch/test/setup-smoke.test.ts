import type { OrchDir } from "../src/types/core.ts";
import { tempOrchDir } from "./helpers/tempdir.ts";
import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { runSetupSmoke } from "../src/setup/smoke.ts";
import type { SmokeSteps } from "../src/types/command.ts";
import { testServices } from "./helpers/services.ts";

/** Capture stdout so the smoke's verdict lines are assertable without a live daemon,
 *  model, or real spawn. */
let stdout: string;
let restore: (() => void) | null = null;
/** Keys torn down by the default `cleanup` leg, so a test can assert teardown without overriding it. */
let cleanedKeys: string[] = [];

beforeEach(() => {
  stdout = "";
  cleanedKeys = [];
  // 0, not undefined: bun IGNORES `process.exitCode = undefined` once a code has been set,
  // so an earlier file's exit code leaked in and these passed alone but failed in a full run.
  process.exitCode = 0;
  const originalOut = process.stdout.write.bind(process.stdout);
  function capture(chunk: string | Uint8Array, _callback?: (error: Error | null | undefined) => void): boolean;
  function capture(chunk: string | Uint8Array, _encoding: BufferEncoding, _callback?: (error: Error | null | undefined) => void): boolean;
  function capture(chunk: string | Uint8Array): boolean {
    stdout += chunk.toString();
    return true;
  }
  Object.defineProperty(process.stdout, "write", { value: capture, configurable: true, writable: true });
  restore = () => {
    Object.defineProperty(process.stdout, "write", { value: originalOut, configurable: true, writable: true });
  };
});

afterEach(() => {
  restore?.();
  restore = null;
  process.exitCode = 0;
});

function fixture(): OrchDir { return tempOrchDir("orch-smoke-"); }

/** A fully-injected step set that always reaches a clean round-trip; each test overrides one leg. */
function steps(overrides: Partial<SmokeSteps>): Partial<SmokeSteps> {
  return {
    spawnHeadless: () => Promise.resolve("smokeagen1"),
    buildPrompt: () => "ready?",
    awaitResult: () => Promise.resolve(true),
    readResultText: () => Promise.resolve("ready"),
    cleanup: (key) => { cleanedKeys.push(key); return Promise.resolve(); },
    now: () => 0,
    timeoutMs: 1000,
    ...overrides,
  };
}

describe("runSetupSmoke (12.5)", () => {
  test("a clean round-trip returns true and reports orch can deliver work", async () => {
    const orchDir = fixture();
    const ok = await runSetupSmoke(testServices({ orchDir, settings: {} }), orchDir, steps({}));
    expect(ok).toBe(true);
    expect(process.exitCode ?? 0).toBe(0);
    expect(stdout).toContain("Smoke ok");
    expect(stdout).toContain("orch can deliver work");
    expect(cleanedKeys).toEqual(["smokeagen1"]);
  });

  test("the agent is launched on the prompt it built", async () => {
    const orchDir = fixture();
    let launchedOn = "";
    await runSetupSmoke(testServices({ orchDir, settings: {} }), orchDir, steps({
      buildPrompt: () => "Reply with the single word: ready",
      spawnHeadless: (_cwd, prompt) => { launchedOn = prompt; return Promise.resolve("smokeagen1"); },
    }));
    expect(launchedOn).toBe("Reply with the single word: ready");
  });

  test("an agent whose result is not stored by the deadline times out without reading a result", async () => {
    const orchDir = fixture();
    let reads = 0;
    let cleaned = "";
    const ok = await runSetupSmoke(testServices({ orchDir, settings: {} }), orchDir, steps({
      awaitResult: () => Promise.resolve(false),
      readResultText: () => { reads++; return Promise.resolve(undefined); },
      cleanup: (key) => { cleaned = key; return Promise.resolve(); },
      timeoutMs: 1000,
    }));
    expect(reads).toBe(0);
    expect(ok).toBe(false);
    // The smoke REPORTS; it never fails setup's exit code.
    expect(process.exitCode ?? 0).toBe(0);
    expect(stdout).toContain("no result came back");
    expect(stdout).toContain("did not complete a work round-trip");
    // A timed-out smoke still tears down the spawned agent.
    expect(cleaned).toBe("smokeagen1");
  });

  test("a stored result that the one read finds empty times out", async () => {
    const orchDir = fixture();
    const ok = await runSetupSmoke(testServices({ orchDir, settings: {} }), orchDir, steps({
      awaitResult: () => Promise.resolve(true),
      readResultText: () => Promise.resolve(undefined),
    }));
    expect(ok).toBe(false);
    expect(stdout).toContain("no result came back");
    expect(stdout).toContain("did not complete a work round-trip");
  });

  test("the wait is given the time left to the deadline, once", async () => {
    const orchDir = fixture();
    let clockReads = 0;
    const waits: number[] = [];
    await runSetupSmoke(testServices({ orchDir, settings: {} }), orchDir, steps({
      // deadline is read at 0; the wait starts at 400, so 600 of the 1000 ms are left.
      now: () => (clockReads++ === 0 ? 0 : 400),
      awaitResult: (_key, waitMs) => { waits.push(waitMs); return Promise.resolve(true); },
      timeoutMs: 1000,
    }));
    expect(waits).toEqual([600]);
  });

  test("a deadline already passed reports the timeout without waiting or reading", async () => {
    const orchDir = fixture();
    let clockReads = 0;
    let waited = 0;
    let reads = 0;
    const ok = await runSetupSmoke(testServices({ orchDir, settings: {} }), orchDir, steps({
      // deadline is read at 0; the clock reads 1000 when the wait would start, so nothing is left.
      now: () => (clockReads++ === 0 ? 0 : 1000),
      awaitResult: () => { waited++; return Promise.resolve(true); },
      readResultText: () => { reads++; return Promise.resolve("ready"); },
      timeoutMs: 1000,
    }));
    expect(ok).toBe(false);
    expect(waited).toBe(0);
    expect(reads).toBe(0);
    expect(stdout).toContain("no result came back");
  });

  test("a rejected spawn fails loudly and never waits for a result", async () => {
    const orchDir = fixture();
    let waited = 0;
    let reads = 0;
    const ok = await runSetupSmoke(testServices({ orchDir, settings: {} }), orchDir, steps({
      spawnHeadless: () => Promise.reject(new Error("headless spawn recorded no new agent")),
      awaitResult: () => { waited++; return Promise.resolve(true); },
      readResultText: () => { reads++; return Promise.resolve("ready"); },
    }));
    expect(ok).toBe(false);
    // The smoke REPORTS; it never fails setup's exit code.
    expect(process.exitCode ?? 0).toBe(0);
    expect(stdout).toContain("orch could not deliver work");
    expect(stdout).toContain("headless spawn recorded no new agent");
    expect(waited).toBe(0);
    expect(reads).toBe(0);
  });
});
