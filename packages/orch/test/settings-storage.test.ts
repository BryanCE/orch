import { describe, expect, test } from "bun:test";
import { inMemorySettingsStorage } from "../src/settings/storage.ts";
import { projectSettingsPath } from "../src/settings/schema.ts";

describe("in-memory settings storage", () => {
  test("tracks changes and settles to the owner's text", () => {
    const storage = inMemorySettingsStorage("one", projectSettingsPath("settings.json"));
    expect(storage.change()).toBeNull();

    storage.withLock({ retries: 1, interval_ms: 0, stale_ms: 0 }, (current) => {
      expect(current).toBe("one");
      return "two";
    });

    expect(storage.change()).toEqual({ base: "one", next: "two" });
    storage.settle("one");
    expect(storage.change()).toBeNull();
    expect(storage.read()).toBe("one");
  });

  test("a missing held value does not report a change", () => {
    const storage = inMemorySettingsStorage(null, projectSettingsPath("settings.json"));
    expect(storage.change()).toBeNull();
    storage.settle(null);
    expect(storage.change()).toBeNull();
  });
});
