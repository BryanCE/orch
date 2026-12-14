import { call, printCalls } from "../calls.ts";
import { collectRequiredConfig, renderNotifyEntry, buildSelectedNotifyEntries } from "../../../src/setup/notifiers.ts";
const fields = [{ name: "url", label: "URL" }, { name: "token", label: "Token" }, { name: "command", label: "Command" }];
printCalls([
  call("CollectRequiredConfig", collectRequiredConfig, fields, { url: "https://example.com", extra: "ignored" }),
  call("CollectRequiredConfig", collectRequiredConfig, fields, { url: "bad" }),
  call("CollectRequiredConfig", collectRequiredConfig, [{ name: "token", label: "Token" }], { token: "  " }),
  call("CollectRequiredConfig", collectRequiredConfig, [{ name: "command", label: "Command" }], { command: ["echo", "hello"] }),
  call("CollectRequiredConfig", collectRequiredConfig, [{ name: "url", label: "URL" }], { url: "https://example.com", extra: 5, other: { a: 1 } }),
  call("CollectRequiredConfig", collectRequiredConfig, [{ name: "token", label: "Token" }], { token: 5 }),
  call("RenderNotifyEntry", renderNotifyEntry, "webhook", { url: "https://example.com", on: ["done"] }),
  call("RenderNotifyEntry", renderNotifyEntry, "desktop", { on: ["done"] }),
  call("RenderNotifyEntry", renderNotifyEntry, "sound", {}),
  call("RenderNotifyEntry", renderNotifyEntry, "command", { command: ["echo", "x"] }),
  call("RenderNotifyEntry", renderNotifyEntry, "command", { command: "" }),
  call("RenderNotifyEntry", renderNotifyEntry, "webhook", { url: "ftp://example.com" }),
  call("RenderNotifyEntry", renderNotifyEntry, "desktop", { on: ["invalid"] }),
  call("RenderNotifyEntry", renderNotifyEntry, "bogus", {}),
  call("BuildSelectedNotifyEntries", buildSelectedNotifyEntries, [{ id: "desktop", requiredFields: [], config: {} }]),
  call("BuildSelectedNotifyEntries", buildSelectedNotifyEntries, [
    { id: "webhook", requiredFields: [{ name: "url", label: "URL" }], config: { url: "bad" } },
    { id: "command", requiredFields: [{ name: "command", label: "Command" }], config: { command: "echo", on: ["done"] } },
  ]),
]);
