#!/usr/bin/env bun
/** Records the settings browser and the edit of the focused row, each driven by a script of keys:
 *  moving, searching, quitting, and an edit of each plain kind of row. */
import { callAsync, printCalls } from "../../calls.ts";
import { browseOnce, editFocused } from "../../../../src/settings/shell/edit.ts";
import { driven, layersOver, type Driven } from "./driven.ts";

const BASE = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}';

const browse = (focus: string | null, keys: readonly string[]): Promise<Driven> =>
  driven(layersOver(BASE), focus, keys, (session) => browseOnce(session));

const edit = (focus: string, keys: readonly string[]): Promise<Driven> =>
  driven(layersOver(BASE), focus, keys, (session) => editFocused(session, () => Promise.resolve([])));

printCalls([
  await callAsync("BrowseOnce", browse, null, ["return"]),
  await callAsync("BrowseOnce", browse, null, ["down", "down", "up", "return"]),
  await callAsync("BrowseOnce", browse, null, ["escape"]),
  await callAsync("BrowseOnce", browse, null, ["ctrl+c"]),
  await callAsync("BrowseOnce", browse, null, ["/", "f", "l", "e", "e", "t", "down", "up", "return"]),
  await callAsync("BrowseOnce", browse, null, ["/", "z", "z", "z", "return"]),
  await callAsync("BrowseOnce", browse, null, ["/", "f", "l", "escape", "escape"]),
  await callAsync("BrowseOnce", browse, "fleet.cross_space", ["ctrl+d"]),
  await callAsync("BrowseOnce", browse, "fleet.cross_space", ["a"]),
  await callAsync("EditFocused", edit, "fleet.cross_space", []),
  await callAsync("EditFocused", edit, "notification.position", ["return"]),
  await callAsync("EditFocused", edit, "notification.position", ["escape"]),
  await callAsync("EditFocused", edit, "monitor.on", ["space", "return"]),
  await callAsync("EditFocused", edit, "monitor.on", ["escape"]),
  await callAsync("EditFocused", edit, "fleet.max_depth", ["ctrl+u", "2", "return"]),
  await callAsync("EditFocused", edit, "fleet.max_depth", ["ctrl+u", "x", "return", "ctrl+u", "2", "return"]),
  await callAsync("EditFocused", edit, "fleet.max_depth", ["escape"]),
  await callAsync("EditFocused", edit, "links.ssh_command", ["ctrl+u", "s", "s", "h", "-", "t", "e", "s", "t", "return"]),
  await callAsync("EditFocused", edit, "workers.allow_tools", ["ctrl+u", "[", "]", "return"]),
]);
