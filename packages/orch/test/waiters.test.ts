import { describe, expect, test } from "bun:test";
import { createWaiters } from "../src/daemon/server/waiters.ts";

describe("waiters", () => {
  test("a change resumes every waiter on its key", async () => {
    const waiters = createWaiters();
    let ready = false;
    const first = waiters.settledWithin(["a"], 1_000, () => ready);
    const second = waiters.settledWithin(["a"], 1_000, () => ready);
    ready = true;
    waiters.changed("a");
    expect(await Promise.all([first, second])).toEqual([true, true]);
  });

  test("a change resumes no waiter on another key", async () => {
    const waiters = createWaiters();
    let onB = false;
    const other = waiters.settledWithin(["b"], 30, () => false).then(() => {
      onB = true;
    });
    let ready = false;
    const onA = waiters.settledWithin(["a"], 1_000, () => ready);
    ready = true;
    waiters.changed("a");
    expect(await onA).toBe(true);
    expect(onB).toBe(false);
    await other;
  });

  test("a waiter on two keys resumes on a change of either", async () => {
    const waiters = createWaiters();
    let ready = false;
    const waiting = waiters.settledWithin(["a", "b"], 1_000, () => ready);
    ready = true;
    waiters.changed("b");
    expect(await waiting).toBe(true);
  });

  test("settledWithin resolves true at once when settled already holds", async () => {
    expect(await createWaiters().settledWithin(["a"], 0, () => true)).toBe(true);
  });

  test("settledWithin resolves false when settled never holds in time", async () => {
    expect(await createWaiters().settledWithin(["a"], 0, () => false)).toBe(false);
    expect(await createWaiters().settledWithin([], 5, () => false)).toBe(false);
  });

  test("settledWithin resolves true when a change on its key makes settled hold", async () => {
    const waiters = createWaiters();
    let ready = false;
    const waiting = waiters.settledWithin(["a"], 1_000, () => ready);
    ready = true;
    waiters.changed("a");
    expect(await waiting).toBe(true);
  });
});
