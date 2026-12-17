import { ENTER_ALT_SCREEN, EXIT_ALT_SCREEN, type Terminal } from "../../tui/screen.ts";
import type { HarnessOffers } from "../../setup/composition.ts";
import { browseOnce, editFocused } from "./edit.ts";
import { repairSettingsFile } from "./repair-screen.ts";
import { openSession, type SaveMode, type SettingsLayers } from "./state.ts";
import type { Machine } from "../../machine.ts";

/** Run the interactive settings editor on `terminal`: every row as it stands here, every edit to the
 *  file `save` names. It owns no settings logic: all edits go through the reducer. */
export async function runSettingsEditor(layers: SettingsLayers, save: SaveMode, offers: HarnessOffers, terminal: Terminal, getenv: Machine["getenv"]): Promise<void> {
  terminal.output.write(ENTER_ALT_SCREEN);
  try {
    if (!await repairSettingsFile(layers, terminal)) return;
    const session = openSession(layers, save, terminal);
    while (!session.quit) {
      const outcome = await browseOnce(session, getenv);
      if (outcome === "quit") return;
      if (outcome === "again") continue;
      await editFocused(session, offers, getenv);
    }
  } finally {
    terminal.output.write(EXIT_ALT_SCREEN);
  }
}
