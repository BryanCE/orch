import type { EditingState } from "../../types/settings.ts";
import { CLEAR_SCREEN } from "../../tui/screen.ts";
import { recordHarnessModels, resolveHarnessModels, type HarnessOffers } from "../../setup/composition.ts";
import { prompterOn } from "../../setup/io.ts";
import { layerLabel } from "../display.ts";
import { applyWrite, cancelEdit, editTarget, type Session } from "./state.ts";

/** Pick each enabled harness's default and allowed models from what the harness lists, the
 *  same picker `orch settings models` runs, so a model row never takes a name no harness knows.
 *  The wizard asks, on this editor's terminal. */
export async function editModels(session: Session, offers: HarnessOffers, editing: EditingState): Promise<void> {
  session.terminal.output.write(CLEAR_SCREEN);
  const target = editTarget(session);
  const current = target.current();
  const chosen = await resolveHarnessModels(prompterOn(session.terminal), current, offers, undefined, current.enabled.adapters, true);
  if (chosen === null) return cancelEdit(session, editing);
  await applyWrite(session, editing.focused.spec.key, () => recordHarnessModels(target, current, chosen), `models saved to ${layerLabel(target)} ${target.file}`);
}
