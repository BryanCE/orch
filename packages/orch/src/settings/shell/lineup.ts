import type { EditingState } from "../../types/settings.ts";
import { CLEAR_SCREEN } from "../../tui/screen.ts";
import { announced, councilPickers, resolveCouncilModels, type HarnessOffers } from "../../setup/composition.ts";
import { prompterOn } from "../../setup/io.ts";
import { editTarget, type Session } from "./state.ts";
import { commitPick } from "./save.ts";
import type { Machine } from "../../machine.ts";

/** Pick the council's members harness by harness, from the models each one lists and may
 *  launch, so the row never takes a model `models.allowed` would refuse. The wizard asks, on
 *  this editor's terminal. */
export async function editLineup(session: Session, offers: HarnessOffers, editing: EditingState, getenv: Machine["getenv"]): Promise<void> {
  session.terminal.output.write(CLEAR_SCREEN);
  const current = editTarget(session).current();
  const ask = prompterOn(session.terminal);
  return commitPick(session, editing, await resolveCouncilModels(current, announced(offers, ask), current.enabled.adapters, councilPickers(ask)), getenv);
}
