import { plexerEnvMarkers } from "../../../src/shared/plexer-env.ts";
import { call, printCalls } from "../calls.ts";
printCalls([
  call("plexerEnvMarkers", plexerEnvMarkers, {}),
  call("plexerEnvMarkers", plexerEnvMarkers, { TMUX: "", TMUX_PANE: "%1", tmux_pane: "%2", ORCA_SESSION: "s", HERDR_HOME: "/h", OTHER: "x" }),
]);
