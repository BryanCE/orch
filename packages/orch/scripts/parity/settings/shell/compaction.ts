#!/usr/bin/env bun
/** Records compaction edits with offered harness models, with and without recorded model values. */
import { callAsync, printCalls } from "../../calls.ts";
import type { HarnessOffer } from "../../../../src/setup/composition.ts";
import type { AdapterId } from "../../../../src/types/adapter.ts";
import { editCompaction } from "../../../../src/settings/shell/compaction.ts";
import { openFocused } from "../../../../src/settings/shell/edit.ts";
import { driven, layersOver, type Driven } from "./driven.ts";

const WITH_RECORDED = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude","codex"],"backends":[]},"workers":{"compact_at_tokens":{"claude":{"opus":120000,"retired-model":90000}}}}';
const WITHOUT_RECORDED = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude","codex"],"backends":[]}}';
const MODELS: Readonly<Record<AdapterId, HarnessOffer["models"]>> = {
  pi: [],
  omp: [],
  claude: [{ spec: "opus-latest", resolved: "opus" }, { spec: "sonnet" }],
  codex: [{ spec: "gpt-latest", resolved: "gpt" }],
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
  driven(layersOver(text), "workers.compact_at_tokens", keys, (session) => {
    const opened = openFocused(session);
    if (opened === undefined) throw new Error("the compaction row did not open");
    return editCompaction(session, offers, opened);
  });

printCalls([
  await callAsync("EditCompaction", edit, WITH_RECORDED, ["return", "return", "return"]),
  await callAsync("EditCompaction", edit, WITHOUT_RECORDED, ["down", "return", "return", "return"]),
  await callAsync("EditCompaction", edit, WITH_RECORDED, ["escape"]),
  await callAsync("EditCompaction", edit, WITHOUT_RECORDED, ["return", "escape"]),
  await callAsync("EditCompaction", edit, WITH_RECORDED, ["return", "return", "escape"]),
  await callAsync("EditCompaction", edit, WITHOUT_RECORDED, ["return", "return", "2", "0", "0", "0", "return"]),
  await callAsync("EditCompaction", edit, WITH_RECORDED, ["return", "down", "return", "1", "5", "0", "0", "0", "return"]),
  await callAsync("EditCompaction", edit, WITH_RECORDED, ["return", "down", "return", "ctrl+u", "return"]),
]);
