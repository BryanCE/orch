import type { EditingState } from "../../types/settings.ts";
import { editorReducer } from "../editor.ts";
import { cancelEdit, writeCommitted, type Session } from "./state.ts";
import type { Machine } from "../../machine.ts";

/** Validate an edited value through the reducer, then write it to this editor's file. */
export async function commitAndFlush(session: Session, editing: EditingState, value: unknown, getenv: Machine["getenv"]): Promise<void> {
  const key = editing.focused.spec.key;
  const committed = editorReducer(editing, { type: "commit", value });
  if (committed.mode === "editing") {
    cancelEdit(session, committed, committed.reason ?? `${key}: invalid value`);
    return;
  }
  await writeCommitted(session, committed, key, getenv);
}

/** Save a picked value, or close the edit when the pick was cancelled. */
export async function commitPick(session: Session, editing: EditingState, picked: unknown, getenv: Machine["getenv"]): Promise<void> {
  if (picked === null) {
    cancelEdit(session, editing);
    return;
  }
  await commitAndFlush(session, editing, picked, getenv);
}
