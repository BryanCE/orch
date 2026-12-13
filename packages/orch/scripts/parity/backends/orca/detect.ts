import { callerOrcaPaneKey } from "../../../../src/backends/orca/detect.ts";
import { call, printCalls } from "../../calls.ts";
import type { PlexerEnv } from "../../../../src/shared/plexer-env.ts";

const empty: PlexerEnv = {};
const emptyKey: PlexerEnv = { ORCA_PANE_KEY: "" };
const key: PlexerEnv = { ORCA_PANE_KEY: "tab:leaf" };

printCalls([
  call("callerOrcaPaneKey", callerOrcaPaneKey, empty),
  call("callerOrcaPaneKey", callerOrcaPaneKey, emptyKey),
  call("callerOrcaPaneKey", callerOrcaPaneKey, key),
]);
