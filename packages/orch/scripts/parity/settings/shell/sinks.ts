#!/usr/bin/env bun
/** Records sink picker toggles, value and firing-state edits, boundary movement, and cancellation. */
import { callAsync, printCalls } from "../../calls.ts";
import { openFocused } from "../../../../src/settings/shell/edit.ts";
import { editSinks } from "../../../../src/settings/shell/sinks.ts";
import { driven, layersOver, type Driven } from "./driven.ts";

const BASE = '{"schemaVersion":1,"runtime":"node","notify":[{"id":"desktop"},{"id":"webhook","url":"https://example.com"}]}';

const edit = (text: string, focus: string, keys: readonly string[]): Promise<Driven> =>
  driven(layersOver(text), focus, keys, (session) => {
    const opened = openFocused(session);
    const kind = opened?.focused.spec.type;
    if (opened === undefined || kind?.kind !== "sinks") throw new Error(`${focus} is not a row of sinks that opens`);
    return editSinks(session, opened, kind);
  });

printCalls([
  await callAsync("EditSinks", edit, BASE, "notify", ["space", "return"]),
  await callAsync("EditSinks", edit, BASE, "notify", ["down", "e", "ctrl+u", "h", "t", "t", "p", "s", ":", "/", "/", "n", "e", "w", ".", "e", "x", "a", "m", "p", "l", "e", ".", "c", "o", "m", "return", "return"]),
  await callAsync("EditSinks", edit, BASE, "notify", ["down", "e", "escape", "return"]),
  await callAsync("EditSinks", edit, BASE, "notify", ["w", "space", "return", "return"]),
  await callAsync("EditSinks", edit, BASE, "notify", ["up", "down", "down", "return"]),
  await callAsync("EditSinks", edit, BASE, "notify", ["escape"]),
]);
