import { dim } from "../tui/screen.ts";
import { ARROW } from "../util.ts";
import { displaySetting, displayValue, SOURCE_LABELS } from "./display.ts";
import { repairChoicesFor } from "./repair.ts";
import type { EditorSetting, RepairChoice, SettingsDefect } from "../types/settings.ts";

/** ASCII escape byte that starts terminal control sequences. */
const ASCII_ESC = 27;

/**
 * Pure frame builders for the full-screen settings editor.
 *
 * Everything here maps state to strings — no terminal I/O, no key handling, no
 * settings logic. The shell owns the screen and the reducer owns the edits; this
 * module only draws, which is what makes the whole screen testable as text.
 */

const ESC = `${String.fromCharCode(ASCII_ESC)}[`;
const bold = (text: string): string => `${ESC}1m${text}${ESC}22m`;
const inverse = (text: string): string => `${ESC}7m${text}${ESC}27m`;
const yellow = (text: string): string => `${ESC}33m${text}${ESC}39m`;
const cyan = (text: string): string => `${ESC}36m${text}${ESC}39m`;
const red = (text: string): string => `${ESC}31m${text}${ESC}39m`;

const SGR_PATTERN = new RegExp(`${String.fromCharCode(ASCII_ESC)}\\[[0-9;]*m`, "g");

/** Drop SGR styling so tests and width math can reason about the plain text. */
export function stripAnsi(text: string): string {
  return text.replace(SGR_PATTERN, "");
}

/** One editor screen: the full entry list plus everything transient the frame shows. */
export interface SettingsScreen {
  /** The files the rows read: the global file, and the local file over it, null where there is none. */
  readonly files: { readonly local: string | null; readonly global: string };
  /** Which file every edit writes: `local` in `orch settings --local`, else the global file. */
  readonly editing: "global" | "local";
  readonly entries: readonly EditorSetting[];
  readonly focusedIndex: number;
  readonly filter: string;
  /** Typed characters go to the filter, not to the list. */
  readonly searching: boolean;
  readonly status: string | undefined;
}

// ASCII only, here and in every glyph below: a terminal that is not decoding UTF-8 renders
// arrows and boxes as mojibake, and a settings editor nobody can read is not a fallback.
export const BROWSE_KEYBAR = "up/down move | enter edit | ctrl+d clear value | a agent may write | / search | esc quit";
export const SEARCH_KEYBAR = "type to narrow | up/down move | enter keep matches | esc clear";
export const SELECT_KEYBAR = "up/down choose | enter save | esc cancel";
export const MULTI_KEYBAR = "up/down move | space toggle | enter save | esc cancel";
export const SINKS_KEYBAR = "up/down move | space toggle | e edit value | w when it fires | enter save | esc cancel";
export const INPUT_KEYBAR = "enter save | ctrl+u clear | esc cancel";

function matchesFilter(entry: EditorSetting, filter: string): boolean {
  const needle = filter.toLowerCase();
  // Help and value too: nobody looking for a notification sound guesses the key is called
  // `notify`, and "which setting holds 3716" is a question about the value.
  return entry.spec.key.toLowerCase().includes(needle)
    || entry.spec.group.toLowerCase().includes(needle)
    || entry.spec.help.toLowerCase().includes(needle)
    || displaySetting(entry.value, entry.spec.type).toLowerCase().includes(needle);
}

/** Indices into `entries` that survive the filter, in display order. */
export function visibleEntryIndices(entries: readonly EditorSetting[], filter: string): number[] {
  const indices: number[] = [];
  for (const [index, entry] of entries.entries()) {
    if (filter === "" || matchesFilter(entry, filter)) indices.push(index);
  }
  return indices;
}

/** The window of `total` lines that keeps `focus` visible inside `budget` rows. */
export function windowBounds(total: number, focus: number, budget: number): { start: number; end: number } {
  if (total <= budget) return { start: 0, end: total };
  const half = Math.floor(budget / 2);
  const start = Math.min(Math.max(0, focus - half), total - budget);
  return { start, end: start + budget };
}

function fit(text: string, width: number): string {
  if (width <= 0) return "";
  return text.length <= width ? text : `${text.slice(0, Math.max(0, width - 3))}...`;
}

/** The row's tags: where its value came from, then who may write it. */
function sourceTag(entry: EditorSetting): string {
  const tags: string[] = [];
  if (entry.spec.write === undefined) tags.push("[read-only]");
  else if (entry.source.kind === "project") tags.push(`[${SOURCE_LABELS.project} over ${SOURCE_LABELS.install}]`);
  else if (entry.source.kind === "orchd") tags.push("[orchd]");
  else tags.push(`[${SOURCE_LABELS[entry.source.kind]}]`);
  if (entry.agentWritable) tags.push("[agent]");
  return tags.join(" ");
}

interface ListLines {
  readonly lines: readonly string[];
  /** Index into `lines` of the focused row, or 0 when nothing is visible. */
  readonly focusLine: number;
}

function listLines(screen: SettingsScreen, visible: readonly number[], columns: number): ListLines {
  const keyWidth = Math.max(0, ...visible.map((index) => screen.entries[index]?.spec.key.length ?? 0));
  const lines: string[] = [];
  let focusLine = 0;
  let group = "";
  for (const index of visible) {
    const entry = screen.entries[index];
    if (entry === undefined) continue;
    if (entry.spec.group !== group) {
      group = entry.spec.group;
      lines.push(cyan(bold(` ${group}`)));
    }
    const focused = index === screen.focusedIndex;
    const tag = sourceTag(entry);
    const valueWidth = columns - 3 - keyWidth - 2 - (tag === "" ? 0 : tag.length + 2);
    const value = fit(displaySetting(entry.value, entry.spec.type), valueWidth);
    const plain = `${focused ? " > " : "   "}${entry.spec.key.padEnd(keyWidth)}  ${value}${tag === "" ? "" : `  ${tag}`}`;
    if (focused) {
      focusLine = lines.length;
      lines.push(inverse(fit(plain, columns - 1)));
    } else {
      lines.push(`${fit(plain.slice(0, plain.length - tag.length), columns - 1 - tag.length)}${tag === "" ? "" : dim(tag)}`);
    }
  }
  return { lines, focusLine };
}

/** Overlay for a choice edit: the option list with the cursor row highlighted. */
/** Each choice with its note, the notes lined up in one column. */
function notedChoices(choices: readonly string[], notes: Readonly<Record<string, string>> | undefined): string[] {
  const width = Math.max(0, ...choices.map((choice) => choice.length));
  return choices.map((choice) => {
    const note = notes?.[choice] ?? "";
    return note === "" ? choice : `${choice.padEnd(width)}  ${note}`;
  });
}

export function selectOverlay(choices: readonly string[], cursor: number, notes?: Readonly<Record<string, string>>): string[] {
  return notedChoices(choices, notes).map((text, index) =>
    index === cursor ? inverse(` > (*) ${text}`) : `   ( ) ${text}`);
}

/** Overlay for a multi edit: checkboxes, the cursor row highlighted. `notes` is what a
 *  choice carries beyond being on or off - the command a sink runs, the URL it posts to. */
export function multiOverlay(
  choices: readonly string[],
  cursor: number,
  selected: readonly string[],
  notes?: Readonly<Record<string, string>>,
): string[] {
  const texts = notedChoices(choices, notes);
  return choices.map((choice, index) => {
    const box = selected.includes(choice) ? "[x]" : "[ ]";
    const text = texts[index] ?? choice;
    return index === cursor ? inverse(` > ${box} ${text}`) : `   ${box} ${text}`;
  });
}

/** The input line with its cursor drawn in inverse video. @clack's own
 *  `userInputWithCursor` draws U+2588, which is mojibake on a terminal not decoding UTF-8. */
export function inputCursor(text: string, cursor: number): string {
  const at = Math.max(0, Math.min(text.length, cursor));
  const under = text.slice(at, at + 1);
  return `${text.slice(0, at)}${inverse(under === "" ? " " : under)}${text.slice(at + 1)}`;
}

/** Overlay for a text/integer/list edit: the input line, an example of what goes on it,
 *  and any validation error. The example is shown, never typed into the line. */
export function inputOverlay(
  key: string,
  inputWithCursor: string,
  error: string | undefined,
  example?: string,
): string[] {
  const lines = [` ${key} = ${inputWithCursor}`];
  if (example !== undefined && example !== "") lines.push(dim(` for example: ${example}`));
  if (error !== undefined && error !== "") lines.push(yellow(` ${error}`));
  return lines;
}

/** One repair screen: every defect in the file, the choice standing against each, and
 *  anything transient the frame shows. */
export interface RepairScreen {
  /** settings.json path, shown in the header. */
  readonly file: string;
  readonly defects: readonly SettingsDefect[];
  /** Index-aligned with `defects`. */
  readonly choices: readonly RepairChoice[];
  readonly focusedIndex: number;
  readonly status: string | undefined;
}

const REPAIR_KEYBAR = "up/down move | r rename | s set | d drop | l leave | enter save | esc quit without saving";

/** What one standing choice will do to the file, in the words of the thing it does. */
export function repairActionLabel(defect: SettingsDefect, choice: RepairChoice): string {
  if (choice === "rename") return `rename ${ARROW} ${defect.suggestion ?? ""}`;
  if (choice === "set") return `set ${displayValue(defect.expected)}`;
  if (choice === "drop") return "drop";
  return "leave";
}

/** The keys this defect answers to, so the person is never guessing which ones apply. */
function offeredKeys(defect: SettingsDefect): string {
  const keys = repairChoicesFor(defect).map((choice) => choice.slice(0, 1));
  return `offers: ${keys.join(" ")}`;
}

/** One defect row, plain: cursor, key, the value the person wrote, and what is wrong. */
function repairRowText(defect: SettingsDefect, focused: boolean, pathWidth: number): string {
  const path = (defect.path === "" ? "(whole file)" : defect.path).padEnd(pathWidth);
  const value = defect.value === undefined ? "" : `= ${displayValue(defect.value)}`;
  return `${focused ? " > " : "   "}${path}  ${value}  ${defect.problem}`;
}

function repairLines(screen: RepairScreen, columns: number): ListLines {
  const pathWidth = Math.max(0, ...screen.defects.map((defect) => defect.path.length));
  const lines: string[] = [];
  let focusLine = 0;
  for (const [index, defect] of screen.defects.entries()) {
    const choice = screen.choices[index] ?? "leave";
    const focused = index === screen.focusedIndex;
    // Width is measured on the plain text and the tag is appended after fitting, so an
    // escape sequence can never be counted as a column the way it once was.
    const tag = `[${repairActionLabel(defect, choice)}]`;
    const text = fit(repairRowText(defect, focused, pathWidth), columns - 1 - tag.length - 2);
    if (focused) {
      focusLine = lines.length;
      lines.push(inverse(`${text}  ${tag}`));
      continue;
    }
    // A standing choice is the only thing on this screen that differs from the file on
    // disk, so it is the only thing that carries colour off the cursor.
    lines.push(`${text}  ${choice === "leave" ? dim(tag) : cyan(tag)}`);
  }
  return { lines, focusLine };
}

/**
 * The repair screen: every key in settings.json the schema will not accept, and the one
 * choice standing against each. Nothing here has touched the file — the frame is a
 * proposal until the person saves, which is why a value they typed can sit under a
 * "leave" forever without orch deciding it was junk.
 */
export function repairFrame(screen: RepairScreen, columns: number, rows: number): string {
  const { lines, focusLine } = repairLines(screen, columns);
  const focused = screen.defects[screen.focusedIndex];
  const count = screen.defects.length;
  const headline = `${count} ${count === 1 ? "key" : "keys"} in this file cannot be read. Nothing changes until you save.`;

  const chrome = 1 + 1 + 1 + 1 + 1 + 1 + 1;
  const budget = Math.max(3, rows - chrome);
  const windowed = visibleWindow(lines, focusLine, budget);

  // Every chrome line is fitted too: a headline or keybar longer than the terminal
  // wraps, and a wrapped line pushes the whole frame down a row on every render.
  return [
    `${bold(" orch settings")} ${red("repair")}  ${dim(fit(screen.file, Math.max(0, columns - 24)))}`,
    dim(fit(` ${headline}`, columns - 1)),
    "",
    ...windowed,
    "",
    dim(fit(` ${focused === undefined ? "" : offeredKeys(focused)}`, columns - 1)),
    dim(fit(` ${REPAIR_KEYBAR}`, columns - 1)),
    screen.status === undefined ? "" : yellow(fit(` ${screen.status}`, columns - 1)),
  ].join("\n");
}

/** The search line while typing, the kept filter after Enter, nothing when there is neither. */
function markWindow(windowed: string[], start: number, end: number, length: number): void {
  if (start > 0 && windowed.length > 0) windowed[0] = dim(` ^ ${start} more`);
  if (end < length && windowed.length > 0) windowed[windowed.length - 1] = dim(` v ${length - end} more`);
}

function visibleWindow(lines: readonly string[], focusLine: number, budget: number): string[] {
  const { start, end } = windowBounds(lines.length, focusLine, budget);
  const windowed = lines.slice(start, end);
  markWindow(windowed, start, end, lines.length);
  return windowed;
}

/** The header: the file every edit writes, then the other file the rows read. */
function filesLine(screen: SettingsScreen): string {
  const global = `${SOURCE_LABELS.install} ${screen.files.global}`;
  if (screen.files.local === null) return `editing ${global}`;
  const local = `${SOURCE_LABELS.project} ${screen.files.local}`;
  return screen.editing === "local" ? `editing ${local}  (keys not set here show ${global})` : `editing ${global}  (${local} overrides it here)`;
}

function filterLineOf(screen: SettingsScreen): string[] {
  if (screen.searching) return [cyan(` search: ${screen.filter}_`)];
  if (screen.filter === "") return [];
  return [cyan(` filter: ${screen.filter}`) + dim("  / edit | esc clear")];
}

/**
 * Assemble the complete frame: header, filter line, windowed list, focused help,
 * optional edit overlay, keybar, status. Always the same line structure so the
 * screen never jumps between renders.
 */
export function settingsFrame(
  screen: SettingsScreen,
  columns: number,
  rows: number,
  overlay: readonly string[] | undefined,
  keybar: string,
): string {
  const visible = visibleEntryIndices(screen.entries, screen.filter);
  const { lines, focusLine } = listLines(screen, visible, columns);
  const focused = screen.entries[screen.focusedIndex];

  const filterLine = filterLineOf(screen);
  const overlayLines = overlay ?? [];
  const chrome = 1 + filterLine.length + 1 + 1 + 1 + 1 + overlayLines.length + 1 + 1;
  const budget = Math.max(3, rows - chrome);

  const windowed = visibleWindow(lines, focusLine, budget);
  if (windowed.length === 0) windowed.push(dim(` no settings match ${JSON.stringify(screen.filter)}`));

  const frame = [
    `${bold(" orch settings")}  ${dim(fit(filesLine(screen), Math.max(0, columns - 17)))}`,
    ...filterLine,
    "",
    ...windowed,
    "",
    dim(` ${focused?.spec.help ?? ""}`),
    focused?.source.kind === "project" ? dim(fit(` ${SOURCE_LABELS.install} value, which the ${SOURCE_LABELS.project} value replaces here: ${displaySetting(focused.source.overrides, focused.spec.type)}`, columns - 1)) : "",
    ...overlayLines,
    dim(` ${keybar}`),
    screen.status === undefined ? "" : yellow(` ${screen.status}`),
  ];
  return frame.join("\n");
}
