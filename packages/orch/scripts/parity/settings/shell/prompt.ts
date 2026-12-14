#!/usr/bin/env bun
/** Records prompt-entry menu choices and input prompts driven by a script of keys. */
import type { PromptChange } from "../../../../src/protocol/shapes/reports.ts";
import { APPEND_SYSTEM_KEY } from "../../../../src/settings/append-system.ts";
import { editPrompt } from "../../../../src/settings/shell/prompt.ts";
import type { ResultOf } from "../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../calls.ts";
import { driven, layersOver, type Driven } from "./driven.ts";

const BASE = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}';
const ENTRIES = ["Never pass --model.", "Keep tests focused."];

const edit = (focus: string, keys: readonly string[]): Promise<Driven & { changes: PromptChange[] }> => {
  const changes: PromptChange[] = [];
  const prompts = (change: PromptChange): Promise<ResultOf<"prompt-entries">> => {
    changes.push(change.kind === "set" ? { ...change, base: "<cwd>" } : change);
    return Promise.resolve({ host: null, file: { kind: "default", path: "/orch/settings.json" }, entries: ENTRIES });
  };
  return driven(layersOver(BASE, { prompts }), focus, keys, (session) => editPrompt(session))
    .then((result) => ({ ...result, changes }));
};

printCalls([
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["return", "N", "e", "v", "e", "r", " ", "p", "a", "s", "s", " ", "-", "-", "m", "o", "d", "e", "l", ".", "return", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["return", "escape", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["return", "ctrl+c", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["down", "return", "p", "r", "o", "m", "p", "t", ".", "m", "d", "return", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["down", "return", "escape", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["down", "return", "ctrl+c", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["down", "down", "return", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["down", "right", "left", "return", "x", "return", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["down", "down", "down", "up", "return", "escape"]),
  await callAsync("EditPrompt", edit, APPEND_SYSTEM_KEY, ["ctrl+c"]),
]);
