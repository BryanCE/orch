#!/usr/bin/env bun
/** Records council lineup edits: the members picked per harness and each one's thinking level, a cancel at either question, and a harness with nothing to launch. */
import { callAsync, printCalls } from "../../calls.ts";
import type { HarnessOffer } from "../../../../src/setup/composition.ts";
import type { AdapterId } from "../../../../src/types/adapter.ts";
import { openFocused } from "../../../../src/settings/shell/edit.ts";
import { editLineup } from "../../../../src/settings/shell/lineup.ts";
import { driven, layersOver, type Driven } from "./driven.ts";

const EMPTY = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude","codex"],"backends":[]}}';
const SEATED = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude","codex"],"backends":[]},"council":{"models":{"claude":["opus:high"]}}}';
const ONE_HARNESS = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude"],"backends":[]}}';
const MODELS: Readonly<Record<AdapterId, HarnessOffer["models"]>> = {
  pi: [],
  omp: [],
  claude: [{ spec: "opus" }, { spec: "sonnet" }],
  codex: [],
  opencode: [],
};

const offers = (harnesses: readonly AdapterId[]): Promise<readonly HarnessOffer[]> => Promise.resolve(harnesses.map((id) => ({
  id,
  models: MODELS[id],
  suggested: null,
  compaction: true,
  signIn: null,
  error: null,
})));

const edit = (text: string, keys: readonly string[]): Promise<Driven> =>
  driven(layersOver(text), "council.models", keys, (session) => {
    const opened = openFocused(session);
    if (opened === undefined) throw new Error("the lineup row did not open");
    return editLineup(session, offers, opened);
  });

printCalls([
  await callAsync("EditLineup", edit, EMPTY, ["space", "return", "return"]),
  await callAsync("EditLineup", edit, EMPTY, ["space", "down", "space", "return", "return", "up", "return"]),
  await callAsync("EditLineup", edit, EMPTY, ["return"]),
  await callAsync("EditLineup", edit, SEATED, ["return", "return"]),
  await callAsync("EditLineup", edit, SEATED, ["space", "return"]),
  await callAsync("EditLineup", edit, SEATED, ["escape"]),
  await callAsync("EditLineup", edit, SEATED, ["return", "escape"]),
  await callAsync("EditLineup", edit, ONE_HARNESS, ["down", "space", "return", "down", "return"]),
]);
