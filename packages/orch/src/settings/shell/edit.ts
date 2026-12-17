import type { Key } from "node:readline";
import { isCancel, Prompt, TextPrompt } from "@clack/core";
import { CLEAR_SCREEN, CTRL_C } from "../../tui/screen.ts";
import { parseSettingValue } from "../parse.ts";
import { displayValue } from "../display.ts";
import {
  BROWSE_KEYBAR,
  inputCursor,
  INPUT_KEYBAR,
  inputOverlay,
  SEARCH_KEYBAR,
  visibleEntryIndices,
} from "../view.ts";
import type { EditingState, SettingKind } from "../../types/settings.ts";
import { editorReducer } from "../editor.ts";
import { askChoice, askMulti, promptFrame, submittedText } from "./ask.ts";
import { editSinks } from "./sinks.ts";
import { editModels } from "./models.ts";
import { editCompaction } from "./compaction.ts";
import { editLineup } from "./lineup.ts";
import { editPrompt } from "./prompt.ts";
import { editSigner } from "./signer.ts";
import type { HarnessOffers } from "../../setup/composition.ts";
import { asBrowsing, cancelEdit, editTarget, localRefusal, refocusVisible, resetFocused, stepFocus, toggleAgentWritable, type Session } from "./state.ts";
import { commitAndFlush, commitPick } from "./save.ts";
import type { Machine } from "../../machine.ts";

type BrowseOutcome = "open" | "again" | "quit";

const SEARCH_KEY = "/";
const AGENT_KEY = "a";

function isPrintable(char: string | undefined, info: Key): char is string {
  return typeof char === "string" && char.length === 1 && char >= " " && info.ctrl !== true && info.meta !== true;
}

function moveFocus(session: Session, direction: "up" | "down"): void {
  session.state = stepFocus(session.state, session.filter, direction);
}

function clearFilter(session: Session): void {
  session.filter = "";
  session.searching = false;
  session.filterKeySpent = true;
  refocusVisible(session);
}

/** A key while searching: Enter keeps the matches, Escape clears them, everything else types. */
function searchKey(session: Session, char: string | undefined, info: Key): void {
  if (info.name === "return") {
    session.searching = false;
    session.filterKeySpent = true;
    return;
  }
  if (info.name === "escape") {
    clearFilter(session);
    return;
  }
  if (info.name === "up" || info.name === "down") {
    moveFocus(session, info.name);
    return;
  }
  if (info.name === "backspace") {
    session.filter = session.filter.slice(0, -1);
    refocusVisible(session);
    return;
  }
  if (isPrintable(char, info)) {
    session.filter += char;
    refocusVisible(session);
  }
}

/** A key while browsing: move, open search, reset, or leave. Enter falls through to the prompt submit. */
function browseKey(session: Session, char: string | undefined, info: Key): void {
  if (info.name === "return") return;
  if (info.name === "escape") {
    if (session.filter === "") session.quit = true;
    else clearFilter(session);
    return;
  }
  if (info.name === "up" || info.name === "down") {
    moveFocus(session, info.name);
    return;
  }
  if (info.ctrl === true && info.name === "d") {
    session.queued = "reset";
    return;
  }
  if (char === AGENT_KEY) {
    session.queued = "agent";
    return;
  }
  if (char === SEARCH_KEY) session.searching = true;
}

/** One browsing prompt: navigate, search, reset — until Enter opens or Escape/ctrl+c leaves. */
export async function browseOnce(session: Session, getenv: Machine["getenv"]): Promise<BrowseOutcome> {
  session.terminal.output.write(CLEAR_SCREEN);
  const prompt = new Prompt<undefined>({
    ...session.terminal,
    render: () => promptFrame(session, undefined, session.searching ? SEARCH_KEYBAR : BROWSE_KEYBAR),
  }, false);
  prompt.on("key", (char, info) => {
    if (info.name !== "return") session.status = undefined;
    if (char === CTRL_C) {
      session.quit = true;
      return;
    }
    if (session.searching) searchKey(session, char, info);
    else browseKey(session, char, info);
    if (session.queued !== null) prompt.state = "submit";
  });
  const answer = await prompt.prompt();
  if (session.quit) return "quit";
  if (session.queued !== null) {
    const queued = session.queued;
    session.queued = null;
    await (queued === "reset" ? resetFocused(session, getenv) : toggleAgentWritable(session, getenv));
    return "again";
  }
  if (session.filterKeySpent) {
    session.filterKeySpent = false;
    return "again";
  }
  if (isCancel(answer)) return "quit";
  if (visibleEntryIndices(session.state.settings, session.filter).includes(session.state.focusedIndex)) return "open";
  session.status = `no settings match ${JSON.stringify(session.filter)}`;
  return "again";
}

async function editChoice(session: Session, editing: EditingState, choices: readonly string[], getenv: Machine["getenv"]): Promise<void> {
  return commitPick(session, editing, await askChoice(session, choices, typeof editing.draft === "string" ? editing.draft : undefined), getenv);
}

async function editMulti(session: Session, editing: EditingState, choices: readonly string[], getenv: Machine["getenv"]): Promise<void> {
  const current = Array.isArray(editing.draft)
    ? editing.draft.filter((value): value is string => typeof value === "string")
    : [];
  return commitPick(session, editing, await askMulti(session, choices, current), getenv);
}

async function editText(session: Session, editing: EditingState, getenv: Machine["getenv"]): Promise<void> {
  session.terminal.output.write(CLEAR_SCREEN);
  const spec = editing.focused.spec;
  const prompt = new TextPrompt({
    ...session.terminal,
    initialUserInput: editing.draft === undefined ? "" : displayValue(editing.draft),
    validate: (value) => {
      const parsed = parseSettingValue(spec, value ?? "");
      return parsed.ok ? undefined : parsed.reason;
    },
    render() {
      return promptFrame(session, inputOverlay(spec.key, inputCursor(this.userInput, this.cursor), this.state === "error" ? this.error : undefined), INPUT_KEYBAR);
    },
  });
  const answer = await prompt.prompt();
  if (isCancel(answer)) return cancelEdit(session, editing);
  const parsed = parseSettingValue(spec, submittedText(prompt, answer));
  if (!parsed.ok) return cancelEdit(session, editing, `${spec.key}: ${parsed.reason}`);
  return commitAndFlush(session, editing, parsed.value, getenv);
}

/** Open the focused row on the value this editor's file gives it, or say why it does not open. */
export function openFocused(session: Session): EditingState | undefined {
  const reduced = editorReducer(session.state, { type: "open" });
  if (reduced.mode === "browsing") {
    session.status = reduced.reason;
    session.state = asBrowsing(reduced);
    return undefined;
  }
  const refusal = localRefusal(session, reduced.focused.spec);
  if (refusal === undefined) return { ...reduced, draft: reduced.focused.spec.read(editTarget(session).current()) };
  cancelEdit(session, reduced, refusal);
  return undefined;
}

/** Run the picker a shaped kind calls for: each one asks for its value its own way. */
function editShaped(session: Session, offers: HarnessOffers, opened: EditingState, kind: Extract<SettingKind, { kind: "sinks" | "models" | "compaction" | "lineup" | "prompt" | "signer" }>, getenv: Machine["getenv"]): Promise<void> {
  switch (kind.kind) {
    case "sinks":
      return editSinks(session, opened, kind, getenv);
    case "models":
      return editModels(session, offers, opened);
    case "compaction":
      return editCompaction(session, offers, opened, getenv);
    case "lineup":
      return editLineup(session, offers, opened, getenv);
    case "prompt":
      return editPrompt(session);
    case "signer":
      return editSigner(session);
    default: {
      const exhaustive: never = kind;
      return exhaustive;
    }
  }
}

/** Open the focused setting and run the edit interaction its declared kind calls for. */
export async function editFocused(session: Session, offers: HarnessOffers, getenv: Machine["getenv"]): Promise<void> {
  const opened = openFocused(session);
  if (opened === undefined) return;
  const kind = opened.focused.spec.type;
  switch (kind.kind) {
    case "boolean":
      return commitAndFlush(session, opened, opened.draft !== true, getenv);
    case "choice":
      return editChoice(session, opened, kind.choices, getenv);
    case "multi":
      return editMulti(session, opened, kind.choices, getenv);
    case "number":
    case "text":
    case "list":
      return editText(session, opened, getenv);
    default:
      return editShaped(session, offers, opened, kind, getenv);
  }
}
