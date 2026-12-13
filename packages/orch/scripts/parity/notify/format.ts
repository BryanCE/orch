import { call, printCalls } from "../calls.ts";
import { abstractAgentLabel, notifySinkLabel, notificationText, oneLine, payload, spaceColor, spaceLabelForKey, spaceTag } from "../../../src/notify/format.ts";
import type { NotifyEvent } from "../../../src/protocol/notify.ts";
import { hostIdFrom } from "../../../src/host.ts";

const event = {
  type: "transition", key: "worker:alpha", ts: "2026-01-01T00:00:00.000Z", seq: 2,
  agent: "agent-1", name: " Alpha ", space: "work", tab: "main", model: "m1",
  host: { id: hostIdFrom("host-1"), name: "local", os: "linux" }, oldState: "working", newState: "done",
  task: "finish this", lastText: "Q: done", cost: 1.25,
} satisfies NotifyEvent;

printCalls([
  call("oneLine", oneLine, "  a\n\t b  "),
  call("spaceColor", spaceColor, "work"),
  call("spaceColor", spaceColor, "🚀"),
  call("spaceLabelForKey", spaceLabelForKey, "agent:one"),
  call("abstractAgentLabel", abstractAgentLabel, "space", "worker:alpha"),
  call("spaceTag", spaceTag, "work", false),
  call("spaceTag", spaceTag, "work", true),
  call("notificationText", notificationText, event, { summaryChars: 20 }),
  call("notificationText", notificationText, event, { colorize: true, summaryChars: 3 }),
  call("payload", payload, event, 20),
  call("notifySinkLabel", notifySinkLabel, { id: "desktop" }),
  call("notifySinkLabel", notifySinkLabel, { id: "webhook", url: "https://example.test" }),
  call("notifySinkLabel", notifySinkLabel, { id: "command", command: ["echo", "3"] }),
]);
