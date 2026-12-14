import {
  agentListReplySchema, herdrNotificationAnswerSchema, layoutReplySchema, moveReplySchema,
  paneListReplySchema, paneOpenReplySchema, paneSchema, processInfoReplySchema,
  readNotificationAnswer, shownPanesReplySchema, tabListReplySchema, tabOpenReplySchema,
  tabSchema, workspaceListReplySchema, workspaceOpenReplySchema,
} from "../../../../src/backends/herdr/wire.ts";
import { call, printCalls } from "../../calls.ts";
import { z } from "zod";

function parsed<S extends z.ZodType>(schema: S, data: unknown) {
  const result = schema.safeParse(data);
  return result.success ? { success: true, data: result.data } : { success: false };
}
const pane = { pane_id: "%1", label: "π", rect: { width: 10, height: 5, x: 0, y: 1 } };
const tab = { tab_id: "@1", number: 1 };
const workspace = { workspace_id: "w1" };
const cases: [string, z.ZodType, unknown][] = [
  ["ParsePane", paneSchema, pane], ["ParsePane", paneSchema, { pane_id: 1 }],
  ["ParseTab", tabSchema, tab], ["ParseTab", tabSchema, {}],
  ["ParsePaneListReply", paneListReplySchema, { panes: [pane] }], ["ParsePaneListReply", paneListReplySchema, { panes: [null] }],
  ["ParseTabListReply", tabListReplySchema, { tabs: [tab] }], ["ParseTabListReply", tabListReplySchema, { tabs: "x" }],
  ["ParseAgentListReply", agentListReplySchema, { agents: [{ pane_id: "%1", name: "a" }] }], ["ParseAgentListReply", agentListReplySchema, { agents: [{}] }],
  ["ParseProcessInfoReply", processInfoReplySchema, { process_info: { shell_pid: 12, foreground_processes: [{ name: "sh" }] } }], ["ParseProcessInfoReply", processInfoReplySchema, { process_info: { shell_pid: "12" } }],
  ["ParseNotificationAnswer", herdrNotificationAnswerSchema, { result: { shown: true } }], ["ParseNotificationAnswer", herdrNotificationAnswerSchema, { shown: "yes" }],
  ["ParseTabOpenReply", tabOpenReplySchema, { tab, root_pane: pane }], ["ParseTabOpenReply", tabOpenReplySchema, {}],
  ["ParseMoveReply", moveReplySchema, { move_result: { changed: true, pane: { pane_id: "%2" } } }], ["ParseMoveReply", moveReplySchema, { move_result: { changed: 1 } }],
  ["ParsePaneOpenReply", paneOpenReplySchema, { pane, root_pane: pane }], ["ParsePaneOpenReply", paneOpenReplySchema, { pane: { pane_id: 1 } }],
  ["ParseLayoutReply", layoutReplySchema, { layout: { tab_id: "@1", panes: [{ pane_id: "%1", rect: { width: 1, height: 2, x: 0, y: 0 } }] } }], ["ParseLayoutReply", layoutReplySchema, { layout: {} }],
  ["ParseWorkspaceOpenReply", workspaceOpenReplySchema, { workspace, root_pane: pane }], ["ParseWorkspaceOpenReply", workspaceOpenReplySchema, { workspace: { workspace_id: 4 } }],
  ["ParseWorkspaceListReply", workspaceListReplySchema, { workspaces: [workspace] }], ["ParseWorkspaceListReply", workspaceListReplySchema, { workspaces: [{}] }],
  ["ParseShownPanesReply", shownPanesReplySchema, { snapshot: { workspaces: [{ workspace_id: "w1" }], layouts: [{ tab_id: "@1" }] } }], ["ParseShownPanesReply", shownPanesReplySchema, { snapshot: {} }],
];
printCalls([
  ...cases.map(([fn, schema, data]) => call(fn, (value: unknown) => parsed(schema, value), data)),
  ...[
    "{\"shown\":true}",
    "{\"result\":{\"shown\":false,\"reason\":\"no\"}}",
    "not json",
    "{\"shown\":1}",
    "",
    "{\"shown\":false,\"reason\":\"通知が届きません\"}",
    "{\"result\":null}",
  ].map((output) => call("readNotificationAnswer", readNotificationAnswer, output)),
]);
