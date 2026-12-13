import { plexerEnvMarkers } from "../../../src/shared/plexer-env.ts";
import { call, printCalls } from "../calls.ts";
import { CALLER_PANE_ENV } from "../../../src/backends/tmux/detect.ts";
printCalls([
  call("plexerEnvMarkers", plexerEnvMarkers, {}),
  call("plexerEnvMarkers", plexerEnvMarkers, { TMUX: "", [CALLER_PANE_ENV]: "%1", tmux_pane: "%2", ORCA_SESSION: "s", HERDR_HOME: "/h", OTHER: "x" }),
]);
