import { oneLine } from "../../notify/format.ts";
import { APPEND_SYSTEM_KEY, promptEntry } from "../append-system.ts";
import { askChoice, askValue } from "./ask.ts";
import { applyPrompts, reloadRows, type Session } from "./state.ts";

const ADD = "add an entry";
const NAME_FILE = "use another file";
const REMOVE = "remove ";

/** The menu over this level's file: add, name another file, or remove one of the listed entries. */
async function promptMenu(session: Session): Promise<{ choices: string[]; notes: Record<string, string> }> {
  const { file, entries } = await session.layers.prompts({ kind: "list" });
  const removals = entries.map((entry, index): [string, string] => [`${REMOVE}${index + 1}`, oneLine(entry)]);
  const count = `${entries.length} ${entries.length === 1 ? "entry" : "entries"}`;
  return {
    choices: [ADD, NAME_FILE, ...removals.map(([choice]) => choice)],
    notes: Object.fromEntries([[ADD, `to ${file.path}`], [NAME_FILE, `${count} in ${file.path} now`], ...removals]),
  };
}

/** Run the picked action. A cancelled input writes nothing. */
async function runPick(session: Session, picked: string): Promise<void> {
  if (picked === ADD) {
    const entry = promptEntry(await askValue(session, "entry text", "", "Never pass --model.") ?? "");
    if (entry !== null) await applyPrompts(session, { kind: "add", entry }, (listed) => `entry added to ${listed.file.path}`);
    return;
  }
  if (picked === NAME_FILE) {
    const typed = await askValue(session, "file path (made if missing)", "", "~/notes/agent-rules.md");
    if (typed === null) return;
    await applyPrompts(session, { kind: "set", value: typed, base: process.cwd() }, (listed) => `${APPEND_SYSTEM_KEY} reads ${listed.file.path}`);
    return;
  }
  const position = Number(picked.slice(REMOVE.length));
  await applyPrompts(session, { kind: "remove", position }, () => `entry ${position} removed`);
}

/** Add and remove prompt entries, or name another file, until Escape leaves the menu. Each
 *  action writes at once, so leaving re-reads the rows instead of restoring the opened ones. */
export async function editPrompt(session: Session): Promise<void> {
  for (;;) {
    const { choices, notes } = await promptMenu(session);
    const picked = await askChoice(session, choices, undefined, notes);
    if (picked === null) return reloadRows(session, APPEND_SYSTEM_KEY);
    await runPick(session, picked);
  }
}
