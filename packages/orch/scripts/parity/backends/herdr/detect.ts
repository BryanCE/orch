import { HERDR_PANE_ENV, herdrEnvironmentPresent, callerPaneHandle, insideHerdr } from "../../../../src/backends/herdr/detect.ts";
import { call, printCalls } from "../../calls.ts";
import type { PlexerEnv } from "../../../../src/shared/plexer-env.ts";

const empty: PlexerEnv = {};
const present: PlexerEnv = { HERDR_ENV: "1" };
const absent: PlexerEnv = { HERDR_ENV: "0" };
const pane: PlexerEnv = { [HERDR_PANE_ENV]: "pane-1" };
const emptyPane: PlexerEnv = { [HERDR_PANE_ENV]: "" };

printCalls([
  call("herdrEnvironmentPresent", herdrEnvironmentPresent, empty),
  call("herdrEnvironmentPresent", herdrEnvironmentPresent, present),
  call("herdrEnvironmentPresent", herdrEnvironmentPresent, absent),
  call("callerPaneHandle", callerPaneHandle, empty),
  call("callerPaneHandle", callerPaneHandle, pane),
  call("insideHerdr", insideHerdr, empty),
  call("insideHerdr", insideHerdr, emptyPane),
  call("insideHerdr", insideHerdr, present),
]);
