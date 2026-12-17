import { describe, expect, test } from "bun:test";
import { createNotifierRegistry } from "../src/notify/router.ts";
import { createBuiltinNotifiers } from "../src/notify/sinks.ts";
import { testServices } from "./helpers/services.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import { orchDirAt } from "../src/orch-dir.ts";
import type { OrchDir } from "../src/types/core.ts";
import { TEST_HOST } from "./helpers/host.ts";

const orchDir = (): OrchDir => orchDirAt(".");
const settings = () => testServices({ orchDir: orchDir(), settings: {} }).settings.current();

const event: NotifyEvent = { host: TEST_HOST, key: "k", agent: null, tab: null, model: null, type: "transition", oldState: "working", newState: "done", ts: "2026-01-01T00:00:00.000Z" };

describe("notification entries", () => {
  test("desktop entries use the canonical notifier registry", async () => {
    const desktop = createBuiltinNotifiers((name) => process.env[name]).find((notifier) => notifier.id === "desktop");
    if (!desktop) throw new Error("desktop notifier missing");
    const registry = createNotifierRegistry(orchDir(), settings(), (name) => process.env[name], [{ ...desktop, available: () => true, deliver: () => Promise.resolve(true) }]);
    expect(await registry.deliver({ id: "desktop", on: ["done"] }, event)).toBe(true);
  });
});
