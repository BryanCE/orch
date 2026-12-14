#!/usr/bin/env bun
/** Records model edits: each harness's default model and the list it may spawn, a cancel at either question, a recorded pick kept, and a harness that lists nothing. */
import { callAsync, printCalls } from "../../calls.ts";
import type { HarnessOffer } from "../../../../src/setup/composition.ts";
import type { AdapterId } from "../../../../src/types/adapter.ts";
import { openFocused } from "../../../../src/settings/shell/edit.ts";
import { editModels } from "../../../../src/settings/shell/models.ts";
import { driven, layersOver, type Driven } from "./driven.ts";

const ONE_HARNESS = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude"],"backends":[]}}';
const RECORDED = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude"],"backends":[]},"defaults":{"models":{"claude":"sonnet"}},"models":{"allowed":{"claude":["sonnet"]},"preferred":{"claude":["sonnet"]}}}';
const TWO_HARNESSES = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["claude","codex"],"backends":[]}}';
const SIGNED_OUT = '{"schemaVersion":1,"runtime":"node","enabled":{"adapters":["pi"],"backends":[]}}';
const MODELS: Readonly<Record<AdapterId, HarnessOffer["models"]>> = {
  pi: [],
  omp: [],
  claude: [{ spec: "opus" }, { spec: "sonnet" }],
  codex: [{ spec: "gpt" }],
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

const edit = (text: string, focus: string, keys: readonly string[]): Promise<Driven> =>
  driven(layersOver(text), focus, keys, (session) => {
    const opened = openFocused(session);
    if (opened === undefined) throw new Error(`${focus} did not open`);
    return editModels(session, offers, opened);
  });

printCalls([
  await callAsync("EditModels", edit, ONE_HARNESS, "defaults.models", ["return", "return"]),
  await callAsync("EditModels", edit, ONE_HARNESS, "defaults.models", ["down", "return", "space", "return"]),
  await callAsync("EditModels", edit, ONE_HARNESS, "models.allowed", ["return", "space", "down", "space", "return"]),
  await callAsync("EditModels", edit, ONE_HARNESS, "defaults.models", ["escape"]),
  await callAsync("EditModels", edit, ONE_HARNESS, "defaults.models", ["return", "escape"]),
  await callAsync("EditModels", edit, RECORDED, "defaults.models", ["return", "return"]),
  await callAsync("EditModels", edit, RECORDED, "models.preferred", ["up", "return", "down", "space", "return"]),
  await callAsync("EditModels", edit, TWO_HARNESSES, "defaults.models", ["return", "space", "return", "return", "return"]),
  await callAsync("EditModels", edit, TWO_HARNESSES, "defaults.models", ["return", "return", "escape"]),
  await callAsync("EditModels", edit, SIGNED_OUT, "defaults.models", []),
]);
