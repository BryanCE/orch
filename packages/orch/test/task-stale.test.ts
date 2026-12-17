import { describe, expect, test } from "bun:test";
import { STALE_TASK_AGE_MS, taskIsStale } from "../src/protocol/shapes/queue.ts";

describe("a stale task", () => {
  const createdAt = "2026-01-01T00:00:00.000Z";
  const created = Date.parse(createdAt);

  test("is one still queued a day after it was made", () => {
    expect(taskIsStale({ state: "queued", createdAt }, created + STALE_TASK_AGE_MS - 1)).toBe(false);
    expect(taskIsStale({ state: "queued", createdAt }, created + STALE_TASK_AGE_MS)).toBe(true);
  });

  test("is never a task in another state, whatever its age", () => {
    for (const state of ["claimed", "done", "failed", "cancelled", "unrunnable"] as const) {
      expect(taskIsStale({ state, createdAt }, created + 7 * STALE_TASK_AGE_MS)).toBe(false);
    }
  });

  test("is never a task whose time cannot be read", () => {
    expect(taskIsStale({ state: "queued", createdAt: "not a time" }, created + STALE_TASK_AGE_MS)).toBe(false);
  });
});
