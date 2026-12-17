import { describe, expect, test } from "bun:test";
import { createNotifierRegistry } from "../src/notify/router.ts";
import { testServices } from "./helpers/services.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import type { Notifier } from "../src/types/notify.ts";
import type { NotifyEntry } from "../src/settings/schema.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HOST } from "./helpers/host.ts";

const orchDir = (): OrchDir => orchDirAt(".");
const settings = () => testServices({ orchDir: orchDir(), settings: {} }).settings.current();

const event: NotifyEvent = { host: TEST_HOST, key: "k", agent: null, tab: null, model: null, type: "transition", oldState: "working", newState: "done", ts: "2026-01-01T00:00:00.000Z" };

function notifier(id: Notifier["id"], seen: (config: Record<string, unknown>) => void, result = true): Notifier {
  return {
    id,
    label: id,
    metadata: { requiredConfig: [] },
    available: () => true,
    deliver: (_event, config) => { seen(config); return Promise.resolve(result); },
  };
}

describe("notify router", () => {
  test("delivers only when on includes the event state", async () => {
    let count = 0;
    const registry = createNotifierRegistry(orchDir(), settings(), (name) => process.env[name], [notifier("webhook", () => { count += 1; })]);
    const excluded: NotifyEntry = { id: "webhook", on: ["error"], url: "https://example.test" };
    const included: NotifyEntry = { id: "webhook", on: ["done"], url: "https://example.test" };
    await registry.deliver(excluded, event);
    await registry.deliver(included, event);
    expect(count).toBe(1);
  });

  test("passes typed webhook and command configuration", async () => {
    const seen: Record<string, unknown>[] = [];
    const registry = createNotifierRegistry(orchDir(), settings(), (name) => process.env[name], [
      notifier("webhook", (config) => seen.push(config)),
      notifier("command", (config) => seen.push(config)),
    ]);
    // An absolute path is the only argv[0] both OSes agree exists: "echo" is a
    // cmd builtin on Windows, never a program commandAvailable can find on PATH.
    const runnable: [string, ...string[]] = [process.execPath, "-e", ""];
    await registry.deliver({ id: "webhook", on: ["done"], url: "https://example.test" }, event);
    await registry.deliver({ id: "command", on: ["done"], command: runnable }, event);
    expect(seen).toEqual([{ url: "https://example.test" }, { command: runnable }]);
  });

  test("surfaces notifier errors", async () => {
    const failure = new Error("delivery failed");
    const registry = createNotifierRegistry(orchDir(), settings(), (name) => process.env[name], [{ ...notifier("webhook", () => { /* config unused here */ }), deliver: () => Promise.reject(failure) }]);
    const thrown: unknown = await registry.deliver({ id: "webhook", on: ["done"], url: "https://example.test" }, event).then(() => null, (error: unknown) => error);
    expect(thrown).toBe(failure);
  });
});
